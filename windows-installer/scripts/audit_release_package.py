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
#
# It adds the USB capture UX (a modeless instruction window while the installer
# waits for 1B8E:C003, owned by and centred on the installer, with a cancel
# button gated on the job phase rather than the progress percentage and a driver
# install serialised against the capture loop) and, for Tier 4, the
# vendor-from-device update path.
#
# Pinned per tier because the tiers were not all built at the same time: the
# Tier 2 package is frozen at the installer that passed three cold boots, and
# rebuilding it would silently swap the artifact the hardware test certified.
EXPECTED_INSTALLER = {
    "1": "ccec44c8e6b4726040015d2dfeba5482541ad350e5814a02cb3284c5eeeac02b",
    "2": "bcfdfdcce68459ebe57b13e819c83236aac7edbf848acabca52a1abb2c139aee",
    "4": "ccec44c8e6b4726040015d2dfeba5482541ad350e5814a02cb3284c5eeeac02b",
}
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
# A real PEM private key is a header, a base64 body and a matching footer. The
# OpenSSL PEM header constants linked into vendor libraries (libhrsc.so and
# friends) are NUL-separated bare strings with no body and no matching footer,
# so requiring the whole block distinguishes a leaked key from a library
# constant instead of skipping every ELF file.
PEM_KEY_BLOCK = re.compile(
    rb"-----BEGIN ([A-Z0-9 ]*PRIVATE KEY)-----\r?\n"
    rb"(?:[A-Za-z0-9+/=]{1,76}\r?\n)+"
    rb"-----END \1-----"
)
# Scan every shipped file up to this size, ELF included.
KEY_SCAN_MAX_BYTES = 16 * 1024 * 1024
# The vendor tree a package carries, pinned per firmware tier so a silent swap
# or edit of a vendor binary is caught here rather than on a device. Tier 1
# ships the whole stock tree; Tier 2 prunes the vendor files the boot chain
# never reaches; Tier 4 ships none of it and takes the device's own tree
# instead, which is what settles the redistribution question. See
# docs/SANITIZATION-AUDIT.md and docs/DESIGN-TIER4-VENDOR-FROM-DEVICE.md.
VENDOR_TREE_PREFIX = "system/workdir/"
EXPECTED_VENDOR_TREE_ENTRIES = {"1": 1054, "2": 94, "4": 0}
# The Tier 4 marker: it names the files the device must still supply before the
# installer may wipe the partition. A package that ships no vendor tree without
# declaring what it needs is not a Tier 4 package, it is a package that would
# brick a device, so the list is pinned here and mirrored in the Go updater.
TIER4_MANIFEST = "vendor-from-device.json"
TIER4_REQUIRED = [
    "system/workdir/evn_amlogic.sh",
    "system/workdir/misc/config",
    "system/workdir/lib/alsa/alsa.conf",
]

failures = []


def release_version(target):
    """Read the release version from the package name (the single source)."""
    match = re.search(r"Clova-Xiaozhi-v([0-9]+(?:\.[0-9]+)*)-Windows-x64", os.path.basename(target.rstrip("/")))
    if not match:
        print(f"cannot read a release version from {os.path.basename(target)}")
        sys.exit(2)
    return match.group(1)


def release_tier(target):
    """Firmware tier, read from the package name like the version.

    Tier 1 is the sanitized full image; Tier 2 is the experimental prune of the
    dead vendor files; Tier 4 ships no vendor tree at all and takes the device's
    own. Each is pinned separately so the gate knows which vendor tree to expect.
    """
    name = os.path.basename(target.rstrip("/"))
    for tier in ("4", "2"):
        if f"-tier{tier}" in name:
            return tier
    return "1"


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
    tier = release_tier(target)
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
    if tier == "4":
        # Without the marker the installer would take the full-rootfs path and
        # write a rootfs that has no vendor tree at all.
        expected_files.add(f"firmware/{TIER4_MANIFEST}")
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
          hashlib.sha256(exe).hexdigest() == EXPECTED_INSTALLER[tier])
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
    if tier == "4":
        want.add(TIER4_MANIFEST)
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
        scanned = 0
        for name, member in members.items():
            if not member.isfile() or member.size > KEY_SCAN_MAX_BYTES:
                continue
            scanned += 1
            match = PEM_KEY_BLOCK.search(blob(name))
            if match:
                leaks.append(f"{name}: {match.group(1).decode()}")
        check(f"no real private key block in any shipped file ({scanned} scanned)",
              not leaks, str(leaks))
        vendor = [n for n in members if n.startswith(VENDOR_TREE_PREFIX)]
        want_vendor = EXPECTED_VENDOR_TREE_ENTRIES[tier]
        check(f"carries the Tier {tier} vendor tree it declares",
              len(vendor) == want_vendor,
              f"{len(vendor)} entries, expected {want_vendor}")

        if tier == "4":
            # Tier 4 ships no vendor tree, so the installer takes the device's.
            # The marker is what makes that safe: it names the files the device
            # must still have before the partition may be wiped. A require entry
            # the package ships anyway would be dead weight; one outside the
            # vendor tree would mean the package is requiring something it is
            # supposed to provide.
            m = json.loads(read(f"firmware/{TIER4_MANIFEST}"))
            check("Tier 4 names the device as its vendor-tree source",
                  m.get("base") == "device" and m.get("vendor_tree") == VENDOR_TREE_PREFIX.rstrip("/"),
                  json.dumps(m, sort_keys=True))
            check("Tier 4 requires exactly the files the boot chain reads",
                  m.get("require") == TIER4_REQUIRED, str(m.get("require")))
            check("Tier 4 requires only files it does not ship",
                  all(p.startswith(VENDOR_TREE_PREFIX) for p in m.get("require", [])),
                  str(m.get("require")))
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


def self_test():
    """Prove the PEM discriminator separates a real key from library constants.

    The gate must scan binaries, not skip them, so it needs to tell an embedded
    key from the bare OpenSSL header strings that every TLS-linked vendor
    library carries. A guard that silently stops distinguishing the two would
    either miss a real leak or fail every release, so it is tested here.
    """
    real = (
        b"-----BEGIN PRIVATE KEY-----\n"
        b"MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQC7VJTUt9Us8cKj\n"
        b"MzEfYyjiWA4R4/M2bS1GB4t7NXp98C3SC6dVMvDuictGeurT8jNbvJZHtCSuYEvu\n"
        b"NMoSfRZaYGa1nidRGVJmZQRoV1JPGEHTKY8k7GZRpQnM4vNWYfJ4bSTKrhPTBQl7\n"
        b"-----END PRIVATE KEY-----\n"
    )
    openssl_constants = (
        b"\x00-----END PRIVATE KEY-----\x00-----BEGIN PRIVATE KEY-----\x00"
        b"-----END RSA PRIVATE KEY-----\x00-----BEGIN RSA PRIVATE KEY-----\x00-----END X509"
    )
    header_only = b"-----BEGIN PRIVATE KEY-----\nnot base64 at all\n-----END PRIVATE KEY-----\n"
    cases = [
        ("a real PEM private key is detected", real, True),
        ("OpenSSL PEM header constants are not a key", openssl_constants, False),
        ("a header without a base64 body is not a key", header_only, False),
        ("an ELF-wrapped real key is still detected",
         b"\x7fELF\x02\x01\x01\x00" + b"\x00" * 64 + real + b"\x00" * 64, True),
        ("an ELF-wrapped constants blob is not a key",
         b"\x7fELF\x02\x01\x01\x00" + b"\x00" * 64 + openssl_constants, False),
    ]
    failures = []
    for label, data, want in cases:
        got = PEM_KEY_BLOCK.search(data) is not None
        print(f"  {'PASS' if got == want else 'FAIL'}  {label}")
        if got != want:
            failures.append(label)
    if failures:
        raise SystemExit(f"[SELF-TEST] FAILED: {failures}")
    print("[SELF-TEST] PEM discriminator behaves as intended")


if __name__ == "__main__":
    if len(sys.argv) == 2 and sys.argv[1] == "--self-test":
        self_test()
        sys.exit(0)
    if len(sys.argv) != 2:
        print(__doc__)
        sys.exit(2)
    main(sys.argv[1])
