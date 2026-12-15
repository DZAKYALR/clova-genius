#!/usr/bin/env python3
"""
Audit a built Clova Xiaozhi Edition Windows release package.

Run this against the zip (or the folder) before publishing. It re-derives every
claim the release notes make from the bytes that are actually in the package,
so a stale rootfs, a checksum that no longer matches, an installer that still
says v1.0, or a model that regressed to the upstream cutoff is caught here
rather than on a user's device.

    python3 scripts/audit_release_package.py /path/to/Clova-Xiaozhi-v1.2.1-Windows-x64.zip

The release version is read from the package name, so a version bump never
leaves a stale literal behind in this file.

Exit code is non-zero if any check fails.
"""
import hashlib
import io
import json
import os
import re
import sys
import tarfile
import zipfile

# The models proven working on Clova #1. A change here must be a deliberate
# decision backed by a fresh calibration, never an accident of the build inputs.
EXPECTED_MODELS = {
    "opt/mww/model/alexa.tflite": "9011a8155b04de858c48038529235cbc0e42e9fca05a55bf588cb80a653a723b",
    "opt/mww/model/alexa.json": "1d999798b35b1fe2606465b75ab840be51c1811d2909d5e620cefb6e96f8abd0",
    "opt/mww/model/jarvis.tflite": "21a7976add39ee24ec96c63d96b7aaa18e24d1d9824b963e451da8feb4b78b77",
    "opt/mww/model/jarvis.json": "66c2cf2aa62e8d53384b04017258bebad2b6b3bedc4d7b3fce7f9e0b4b0f4245",
}
EXPECTED_CUTOFF = 0.9
# The release must ship the plain engine, not the calibration build with its
# opt-in telemetry. Prefix match: the full digest is recorded in the docs.
RELEASE_KWS_STDIN_PREFIX = "859a969b"
# The Wi-Fi manager is the only file that changed between the first v1.1 image
# and this one: the earlier build rejected saving the default wake word, so a
# device flashed from it could not switch back to Alexa. Pin the fixed build
# (the binary that runs on Clova #1) so a stale copy cannot ship again.
EXPECTED_CLOVA_WIFI = "621996736161df6762690ece1b92fdfe3fd6ace93b482709df0c2edfa40660a9"
# Exact client accepted on Clova ON+ (v1.2 follow-up tuning) with the v1.2.1
# Dewi activation-code announcement and the O-button replay.
EXPECTED_CLIENT = "a94e89e67ee33a4df721510459b15927c3cfa40b1ebb30f83ba24822b3b07bba"
# The installer is fixed in place, so its digest is the only thing that
# distinguishes the v1.2.1 build — the one that shows the activation code with
# copy/xiaozhi.me buttons, picks the LAN host without a hardcoded address, names
# the USB boot-mode condition, and runs SSH natively — from the earlier builds
# that reported "RAM Boot Only gagal", blocked every write, or called a verified
# backup of this very unit a backup of another device.
EXPECTED_INSTALLER = "ebf76312fcb9817113cf54d99a025a55491483ea7e28f3103166b51884635ba2"
# Nothing personal may survive the DLP filter.
MUST_BE_ABSENT = (
    "etc/xiaozhi/wakeword.json",
    "etc/xiaozhi/server.json",
    "etc/xiaozhi/config.json",
    "etc/xiaozhi/kws-report",
    "etc/xiaozhi/wifi-profiles.json",
    "etc/init.d/S42wifi",
)
# The boot chain is hardware-proven and must not change without a new test pass.
BOOT_CHAIN = (
    "clova-128m-final.dtb",
    "vmlinuz-6.12.32-current-meson64",
    "initrd-clova-installer.cpio.gz",
)
# Vendor secret material inherited from the stock Clova firmware. Each file is
# read only by a vendor binary this project never starts — stunnel (never
# launched), bsa_server (BLE stack, never launched) and dhcpcd (this image uses
# udhcpc) — so a sanitized release ships without them and the device is
# unaffected. They were published in every release up to v1.2 and are therefore
# compromised: never reuse them, only drop them. See
# docs/SANITIZATION-AUDIT.md.
VENDOR_SECRETS = (
    "system/workdir/misc/stunnel.pem",
    "system/workdir/ble_local_keys",
    "etc/dhcpcd.secret",
)
# PEM private-key headers. Only small non-ELF files are scanned: vendor
# libraries link OpenSSL, whose PEM header constants would otherwise match
# inside libhrsc.so and look like a leaked key.
SECRET_MARKERS = (
    b"-----BEGIN OPENSSH PRIVATE KEY-----",
    b"-----BEGIN RSA PRIVATE KEY-----",
    b"-----BEGIN EC PRIVATE KEY-----",
    b"-----BEGIN DSA PRIVATE KEY-----",
    b"-----BEGIN PRIVATE KEY-----",
)
# The release is the stock vendor image with our files swapped in. Pinning the
# vendor tree's size catches a silent swap or edit of a vendor binary here
# rather than on a device.
VENDOR_TREE_PREFIX = "system/workdir/"
EXPECTED_VENDOR_TREE_ENTRIES = 1054

failures = []


def release_version(target):
    """Read the release version from the package name (the single source)."""
    match = re.search(r"Clova-Xiaozhi-v([0-9]+(?:\.[0-9]+)*)-Windows-x64", os.path.basename(target.rstrip("/")))
    if not match:
        print(f"cannot read a release version from {os.path.basename(target)}")
        sys.exit(2)
    return match.group(1)


def check(label, ok, detail=""):
    print(f"  {'PASS' if ok else 'FAIL'}  {label}{(' — ' + detail) if detail else ''}")
    if not ok:
        failures.append(label)


def wav_is_48k_stereo_s16(data):
    if data[:4] != b"RIFF" or data[8:12] != b"WAVE":
        return False
    i = 12
    while i < len(data) - 8:
        cid = data[i:i + 4]
        size = int.from_bytes(data[i + 4:i + 8], "little")
        if cid == b"fmt ":
            return (
                int.from_bytes(data[i + 8:i + 10], "little") == 1      # PCM
                and int.from_bytes(data[i + 10:i + 12], "little") == 2  # stereo
                and int.from_bytes(data[i + 12:i + 16], "little") == 48000
                and int.from_bytes(data[i + 22:i + 24], "little") == 16
            )
        i += 8 + size + (size & 1)
    return False


def main(target):
    ver = release_version(target)
    is_zip = target.endswith(".zip")
    if is_zip:
        zf = zipfile.ZipFile(target)
        roots = {n.split("/")[0] for n in zf.namelist()}
        if len(roots) != 1:
            check("zip holds exactly one top-level folder", False, str(sorted(roots)))
            return
        root = roots.pop() + "/"

        def read(rel):
            return zf.read(root + rel)
    else:
        root = target.rstrip("/") + "/"
        if not os.path.isdir(target):
            print(f"not found: {target}")
            sys.exit(2)

        def read(rel):
            with open(root + rel, "rb") as f:
                return f.read()

    print(f"[AUDIT] {target}")

    print("[AUDIT] package layout")
    expected_files = {
        "ClovaXiaozhiInstaller.exe", "README-WINDOWS.txt", f"RELEASE-NOTES-v{ver}.md",
        "LICENSES.txt", "drivers/zadig-2.9.exe", "firmware/SHA256SUMS.txt",
        f"firmware/clova-xiaozhi-v{ver}-rootfs.tar.gz",
    } | {"firmware/" + b for b in BOOT_CHAIN}
    if is_zip:
        present = {n[len(root):] for n in zf.namelist() if not n.endswith("/")}
        check("no duplicate zip entries", len(zf.namelist()) == len(set(zf.namelist())))
        check("only the expected files are present", present == expected_files,
              f"missing={sorted(expected_files - present)} extra={sorted(present - expected_files)}")
    else:
        present = set()
        for dirpath, _, filenames in os.walk(target):
            for fn in filenames:
                present.add(os.path.relpath(os.path.join(dirpath, fn), target))
        check("no duplicate zip entries", len(zf.namelist()) == len(set(zf.namelist())))
        check("only the expected files are present", present == expected_files,
              f"missing={sorted(expected_files - present)} extra={sorted(present - expected_files)}")

    print("[AUDIT] installer binary")
    exe = read("ClovaXiaozhiInstaller.exe")
    check("is a Windows PE64 executable", exe[:2] == b"MZ" and b"PE\x00\x00" in exe[:1024])
    check(f"embeds v{ver} and never v1.0",
          exe.count(f"Clova Xiaozhi Edition v{ver}".encode()) >= 1
          and exe.count(b"Clova Xiaozhi Edition v1.0") == 0)
    check("finds the rootfs by pattern, not a pinned filename",
          b"clova-xiaozhi-*-rootfs.tar.gz" in exe
          and b"clova-xiaozhi-v1.0-rootfs" not in exe)
    check("is the build that separates a healthy RAM session from a NAND finding",
          hashlib.sha256(exe).hexdigest() == EXPECTED_INSTALLER)
    # Independent of the digest: the strings below only exist in the fixed
    # build, which reported the RAM session as ready instead of failing it.
    check("reports a ready RAM session separately from the NAND audit",
          b"RAM/USB siap" in exe and b"Temuan ECC ini berasal dari isi NAND" in exe
          and b"RAM Boot Only gagal" not in exe)
    check("tells the operator how to supply an ECC baseline instead of dead-ending",
          b"Folder Backup / Restore" in exe and b"Backup Only" in exe
          and b"nand-audit.txt" in exe)
    check("compares only damage evidence, so a configuration write cannot invalidate a backup",
          b"Yang dibandingkan hanya bukti kerusakan blok" in exe)
    # The device tie must use the identity partition (mtd2/nv_ro), whose dump is
    # reproducible, and never the bootloader dump (mtd0), whose U-Boot environment
    # area reads marginally: pinning mtd0 made a verified backup of the same unit
    # look like a backup of another device.
    check("ties a backup to this unit by the identity partition, not the bootloader",
          b"partisi identitas perangkat (mtd2/nv_ro" in exe
          and b"perangkat ini; terbaca" in exe
          and b"dump mtd0 di manifest tidak cocok dengan bootloader perangkat ini" not in exe)
    # v1.2.1 user-experience and compatibility claims, all verifiable in the bytes.
    # NUL-terminated needles: a real "ssh.exe" string literal ends in NUL, while
    # the x/crypto/ssh symbol "ssh.execMsg" does not.
    check("runs SSH natively, with no external ssh/scp/plink dependency",
          all((tool + b"\x00") not in exe for tool in (b"ssh.exe", b"scp.exe", b"plink", b"pscp", b"winscp", b"sshpass"))
          and b"x/crypto/ssh" in exe and b"ssh.ClientConfig" in exe)
    check("shows the activation code with copy and xiaozhi.me shortcut",
          b"Salin Kode" in exe and b"Buka xiaozhi.me" in exe
          and b"Cek Status && Aktivasi" in exe)
    check("explains the USB boot-mode condition instead of only a raw device state",
          b"Install Driver WinUSB" in exe and b"USB Boot Mode" in exe)
    check("never hardcodes one device address",
          b"192.168.1.30" not in exe)

    print("[AUDIT] firmware checksums")
    listed = {}
    for line in read("firmware/SHA256SUMS.txt").decode().splitlines():
        if line.strip():
            digest, _, name = line.partition("  ")
            listed[name.strip()] = digest.strip()
    want = set(BOOT_CHAIN) | {f"clova-xiaozhi-v{ver}-rootfs.tar.gz"}
    check("SHA256SUMS covers every firmware file", set(listed) == want, str(sorted(listed)))
    for name, digest in listed.items():
        check(f"SHA256SUMS correct for {name}",
              hashlib.sha256(read("firmware/" + name)).hexdigest() == digest)

    print("[AUDIT] boot chain unchanged from the hardware-tested v1.0")
    ref_dir = os.path.join(os.path.dirname(os.path.abspath(target)),
                           "Clova-Xiaozhi-v1.0-Windows-x64", "firmware")
    if os.path.isdir(ref_dir):
        for name in BOOT_CHAIN:
            with open(os.path.join(ref_dir, name), "rb") as f:
                ref = hashlib.sha256(f.read()).hexdigest()
            check(f"identical to v1.0: {name}",
                  hashlib.sha256(read("firmware/" + name)).hexdigest() == ref)
    else:
        print(f"  SKIP  v1.0 reference folder not present ({ref_dir})")

    print("[AUDIT] rootfs contents")
    rootfs = read(f"firmware/clova-xiaozhi-v{ver}-rootfs.tar.gz")
    with tarfile.open(fileobj=io.BytesIO(rootfs), mode="r:gz") as tar:
        members = {m.name.lstrip("./"): m for m in tar.getmembers()}
        names = [m.name for m in tar.getmembers()]

        def blob(name):
            return tar.extractfile(members[name]).read()

        check("no duplicate tar members", len(names) == len(set(names)),
              f"{len(names)} members, {len(set(names))} unique")

        for name, digest in EXPECTED_MODELS.items():
            check(f"{os.path.basename(name)} is the model proven on device",
                  hashlib.sha256(blob(name)).hexdigest() == digest)

        for name in ("opt/mww/model/alexa.json", "opt/mww/model/jarvis.json"):
            cutoff = json.loads(blob(name))["micro"]["probability_cutoff"]
            check(f"{os.path.basename(name)} cutoff is {EXPECTED_CUTOFF}", cutoff == EXPECTED_CUTOFF,
                  f"got {cutoff}")

        check("ships the plain engine, not the calibration build",
              hashlib.sha256(blob("opt/mww/bin/kws_stdin")).hexdigest()
              .startswith(RELEASE_KWS_STDIN_PREFIX))

        check("ships the Wi-Fi manager that can save the default wake word",
              hashlib.sha256(blob("opt/clova-wifi/bin/clova-wifi")).hexdigest()
              == EXPECTED_CLOVA_WIFI)

        check(f"ships the accepted v{ver} client",
              hashlib.sha256(blob("usr/local/bin/clova-xiaozhi-v2")).hexdigest()
              == EXPECTED_CLIENT)

        check("client announces the activation code locally, in the Dewi voice",
              b"Membacakan kode aktivasi" in blob("usr/local/bin/clova-xiaozhi-v2"))

        check("one verified Xiaozhi startup supervisor",
              [n for n in members if n.startswith("etc/init.d/S99xiaozhi")] == ["etc/init.d/S99xiaozhi"]
              and hashlib.sha256(blob("etc/init.d/S99xiaozhi")).hexdigest()
              == "2b59c285df6ca817a71afbf90e0bb67c7fd295bd0ce9ae44e53b909839ac6c61")

        for name in MUST_BE_ABSENT:
            check(f"absent: {name}", name not in members)

        print("[AUDIT] secret and provenance gate")
        for name in VENDOR_SECRETS:
            check(f"vendor secret dropped: {name}", name not in members)
        leaks = []
        for name, member in members.items():
            if not member.isfile() or member.size > 256 * 1024:
                continue
            data = blob(name)
            if data[:4] == b"\x7fELF":
                continue
            for marker in SECRET_MARKERS:
                if marker in data:
                    leaks.append(f"{name}: {marker.decode()}")
        check("no private key material in any shipped text file", not leaks, str(leaks))
        vendor = [n for n in members if n.startswith(VENDOR_TREE_PREFIX)]
        check("carries the stock vendor firmware tree it patches",
              len(vendor) == EXPECTED_VENDOR_TREE_ENTRIES,
              f"{len(vendor)} entries, expected {EXPECTED_VENDOR_TREE_ENTRIES}")

        release = blob("etc/clova-release")
        # The client banner prints whatever CLOVA_VERSION says, so this file is
        # the single source of truth for the version a device reports at boot.
        check(f"CLOVA_VERSION is {ver} (the boot banner reads this file)",
              f'CLOVA_VERSION="{ver}"'.encode() in release)
        check("both wake words are advertised",
              b'CLOVA_WAKE_WORDS="alexa,jarvis"' in release)
        check("default wake word is alexa",
              b'CLOVA_WAKE_WORD_DEFAULT="alexa"' in release)
        check("Bluetooth EQ preset is locked", b"9.5" in blob("opt/bt/etc/alsa-bt.conf"))

        prompts = sorted(n for n in members if n.startswith("opt/clova-wifi/voice/"))
        check("16 Wi-Fi prompts shipped", len(prompts) == 16, str(len(prompts)))
        bad = [n for n in prompts if not wav_is_48k_stereo_s16(blob(n))]
        check("every Wi-Fi prompt is 48 kHz stereo 16-bit PCM", not bad, str(bad))

    print()
    if failures:
        print(f"[AUDIT] FAILED: {len(failures)} check(s)")
        for name in failures:
            print("  -", name)
        sys.exit(1)
    print("[AUDIT] PASSED: every release claim is backed by the package contents")


if __name__ == "__main__":
    if len(sys.argv) != 2:
        print(__doc__)
        sys.exit(2)
    main(sys.argv[1])
