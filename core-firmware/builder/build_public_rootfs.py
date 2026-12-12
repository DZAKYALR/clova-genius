#!/usr/bin/env python3
"""
Build secret-free public firmware rootfs for Clova Xiaozhi Edition v1.0.
Produces clova-xiaozhi-v1.0-rootfs.tar.gz ready for flashing to NAND mtd1 (ubi0_0).
Strictly excludes all personal Wi-Fi configs, Xiaozhi activations, SSH keys, and BT pairings.
"""
import argparse
import hashlib
import io
import json
import os
import stat
import sys
import tarfile

FORBIDDEN_PREFIXES = (
    "etc/xiaozhi/",
    "etc/xiaozhi-client-id",
    "etc/dropbear/",
    "root/.ssh/",
    "var/lib/bluetooth/",
)

REPLACE_PREFIXES = (
    "etc/init.d/S99xiaozhi",
    "etc/init.d/S55dropbear",
    "usr/local/bin/clova-led",
    "usr/local/bin/clova-xiaozhi-v2",
    "opt/bt/",
    "opt/ssh/",
    "opt/clova-wifi/",
    "opt/xiaozhi/sounds/",
    "etc/clova-release",
)

REQUIRED_ENTRIES = (
    "usr/local/bin/clova-xiaozhi-v2",
    "usr/local/bin/clova-led",
    "etc/init.d/S99xiaozhi",
    "etc/init.d/S55dropbear",
    "opt/xiaozhi/sounds/greet.raw",
    "opt/xiaozhi/sounds/goodbye.raw",
    "opt/bt/bin/clova-bt-ctl",
    "opt/bt/etc/alsa-bt.conf",
    "opt/bt/lib/ladspa/clova_bt_eq.so",
    "opt/mww/bin/kws_stdin",
    "opt/mww/model/alexa.tflite",
    "opt/mww/model/jarvis.tflite",
    "opt/mww/model/jarvis.json",
    "opt/xiaozhi/bin/pcm2opus",
    "opt/xiaozhi/bin/opus2pcm",
    "opt/ssh/sbin/dropbear",
    "etc/clova-release",
)

DEFAULT_FORBIDDEN_STRINGS = (
    b"BEGIN OPENSSH PRIVATE KEY",
    b"BEGIN RSA PRIVATE KEY",
    b"psk=",
)


def norm(name: str) -> str:
    n = name.lstrip("/")
    while n.startswith("./"):
        n = n[2:]
    return n


def should_skip(name: str) -> bool:
    n = norm(name)
    if not n or n == ".":
        return False
    for p in FORBIDDEN_PREFIXES:
        if n == p.rstrip("/") or n.startswith(p):
            return True
    for p in REPLACE_PREFIXES:
        if n == p.rstrip("/") or n.startswith(p):
            return True
    return False


def add_dir(tar: tarfile.TarFile, arcname: str, mode: int = 0o755) -> None:
    ti = tarfile.TarInfo(name="./" + norm(arcname).rstrip("/"))
    ti.type = tarfile.DIRTYPE
    ti.mode = mode
    ti.uid = 0
    ti.gid = 0
    ti.uname = "root"
    ti.gname = "root"
    tar.addfile(ti)


def add_bytes(tar: tarfile.TarFile, arcname: str, data: bytes, mode: int = 0o644) -> None:
    ti = tarfile.TarInfo(name="./" + norm(arcname))
    ti.type = tarfile.REGTYPE
    ti.size = len(data)
    ti.mode = mode
    ti.uid = 0
    ti.gid = 0
    ti.uname = "root"
    ti.gname = "root"
    tar.addfile(ti, io.BytesIO(data))


def add_link(tar: tarfile.TarFile, arcname: str, target: str) -> None:
    ti = tarfile.TarInfo(name="./" + norm(arcname))
    ti.type = tarfile.SYMTYPE
    ti.linkname = target
    ti.mode = 0o777
    tar.addfile(ti)


def add_file(tar: tarfile.TarFile, src: str, arcname: str, mode: int | None = None) -> None:
    with open(src, "rb") as f:
        data = f.read()
    st = os.stat(src)
    m = mode if mode is not None else stat.S_IMODE(st.st_mode)
    add_bytes(tar, arcname, data, m)


def add_tree(tar: tarfile.TarFile, src_dir: str, dest_prefix: str, skip_rel=()) -> None:
    dest_prefix = norm(dest_prefix).rstrip("/")
    add_dir(tar, dest_prefix, 0o755)
    for root, dirs, files in os.walk(src_dir):
        dirs.sort()
        files.sort()
        rel_root = os.path.relpath(root, src_dir)
        for d in dirs:
            rel = d if rel_root == "." else os.path.join(rel_root, d)
            if rel in skip_rel:
                continue
            full = os.path.join(root, d)
            arc = f"{dest_prefix}/{rel}"
            if os.path.islink(full):
                ti = tarfile.TarInfo(name="./" + arc)
                ti.type = tarfile.SYMTYPE
                ti.linkname = os.readlink(full)
                ti.mode = 0o777
                ti.uid = 0
                ti.gid = 0
                tar.addfile(ti)
            else:
                add_dir(tar, arc, stat.S_IMODE(os.lstat(full).st_mode) or 0o755)
        for fn in files:
            rel = fn if rel_root == "." else os.path.join(rel_root, fn)
            if rel in skip_rel:
                continue
            full = os.path.join(root, fn)
            arc = f"{dest_prefix}/{rel}"
            if os.path.islink(full):
                ti = tarfile.TarInfo(name="./" + arc)
                ti.type = tarfile.SYMTYPE
                ti.linkname = os.readlink(full)
                ti.mode = 0o777
                ti.uid = 0
                ti.gid = 0
                tar.addfile(ti)
            else:
                add_file(tar, full, arc)


def sha256_file(path: str) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b""):
            h.update(chunk)
    return h.hexdigest()


def verify_output(out_path: str, extra_forbidden=(), experimental_wifi: bool = False) -> None:
    present = set()
    dlp_hits = []
    forbidden = list(DEFAULT_FORBIDDEN_STRINGS) + [s.encode("utf-8") for s in extra_forbidden if s]
    with tarfile.open(out_path, "r:gz") as tar:
        for m in tar.getmembers():
            n = norm(m.name)
            if not n or n == ".":
                continue
            present.add(n)
            # No files allowed inside forbidden secret dirs (empty dirs OK)
            for p in FORBIDDEN_PREFIXES:
                if n.startswith(p) and m.isfile():
                    dlp_hits.append(f"secret-file:{n}")
            if m.isfile() and m.size <= 8 * 1024 * 1024 and (
                n.startswith(("etc/", "usr/local/", "opt/bt/bin/", "opt/bt/etc/"))
            ):
                data = tar.extractfile(m).read()
                for bad in forbidden:
                    if bad in data:
                        dlp_hits.append(f"forbidden-string({bad.decode('utf-8','replace')}):{n}")
                if n == "opt/bt/etc/alsa-bt.conf" and b"controls [ 9.5 3.8 1.8 3.0 ]" not in data:
                    raise SystemExit("ERROR: Locked EQ preset [ 9.5 3.8 1.8 3.0 ] missing in alsa-bt.conf!")
            # The Jarvis preset is calibrated. At the upstream cutoff of 0.97 the
            # measured positive margin on the real engine was only 0.016, which
            # made the preset barely trigger; the shipped manifest must carry the
            # calibrated 0.90 or a freshly flashed device regresses.
            if n == "opt/mww/model/jarvis.json" and m.isfile():
                try:
                    cutoff = float(json.loads(tar.extractfile(m).read())["micro"]["probability_cutoff"])
                except Exception as exc:  # noqa: BLE001 - any parse failure is fatal
                    raise SystemExit(f"ERROR: opt/mww/model/jarvis.json is not readable: {exc}")
                if cutoff != 0.9:
                    raise SystemExit(
                        "ERROR: opt/mww/model/jarvis.json must carry the calibrated "
                        f"probability_cutoff 0.9, not {cutoff}!"
                    )

    required = REQUIRED_ENTRIES
    if experimental_wifi:
        required += (
            "opt/clova-wifi/bin/clova-wifi",
            "opt/clova-wifi/bin/iptables",
            "opt/clova-wifi/bin/ip6tables",
            "opt/clova-wifi/voice/start.wav",
        )
        if "etc/init.d/S42wifi" in present:
            raise SystemExit("ERROR: Vendor S42wifi conflicts with managed provisioning")
    missing = [e for e in required if e not in present]
    if missing:
        raise SystemExit(f"ERROR: Missing required files in output rootfs: {missing}")
    if dlp_hits:
        raise SystemExit(f"ERROR: DLP verification failed: {dlp_hits}")
    print(f"[VERIFY] PASS: {len(present)} entries, all {len(required)} required components present, 0 DLP violations, locked EQ verified.")


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--base-rootfs", required=True)
    ap.add_argument("--client-bin", required=True)
    ap.add_argument("--repo-core", required=True)
    ap.add_argument("--stage-bt", required=True)
    ap.add_argument("--stage-ssh", required=True)
    ap.add_argument("--sounds-dir", required=True)
    ap.add_argument("--startup-chime", help="Original vendor startup chime WAV")
    ap.add_argument("--wifi-bin", help="Experimental ARM64 clova-wifi binary")
    ap.add_argument("--wifi-firewall-bin", help="Experimental ARM64 xtables-legacy-multi binary")
    ap.add_argument("--wifi-voice-dir", help="Indonesian WAV prompts generated by build_wifi_voice.py")
    ap.add_argument("--output", required=True)
    ap.add_argument("--forbid", action="append", default=[], help="Extra forbidden strings for DLP scan")
    args = ap.parse_args()
    wifi_inputs = (args.wifi_bin, args.wifi_firewall_bin, args.wifi_voice_dir)
    if any(wifi_inputs) and not all(wifi_inputs):
        ap.error("supply both experimental Wi-Fi binaries and the voice directory")

    os.makedirs(os.path.dirname(os.path.abspath(args.output)), exist_ok=True)
    copied = 0
    skipped = 0
    with tarfile.open(args.base_rootfs, "r:gz") as src, tarfile.open(args.output, "w:gz", compresslevel=6) as dst:
        for m in src.getmembers():
            if should_skip(m.name) or (args.wifi_bin and norm(m.name) == "etc/init.d/S42wifi"):
                skipped += 1
                continue
            if m.isfile():
                dst.addfile(m, src.extractfile(m))
            else:
                dst.addfile(m)
            copied += 1

        # Empty clean directories
        add_dir(dst, "etc/xiaozhi", 0o755)
        add_dir(dst, "etc/dropbear", 0o700)
        add_dir(dst, "root/.ssh", 0o700)
        add_dir(dst, "var/lib/bluetooth", 0o755)
        add_dir(dst, "opt/xiaozhi/sounds", 0o755)

        # Core firmware binaries & scripts
        add_file(dst, args.client_bin, "usr/local/bin/clova-xiaozhi-v2", 0o755)
        add_file(dst, os.path.join(args.repo_core, "system/bin/clova-led"), "usr/local/bin/clova-led", 0o755)
        add_file(dst, os.path.join(args.repo_core, "system/init.d/S99xiaozhi"), "etc/init.d/S99xiaozhi", 0o755)
        add_file(dst, os.path.join(args.repo_core, "system/init.d/S55dropbear"), "etc/init.d/S55dropbear", 0o755)

        if args.wifi_bin:
            add_file(dst, args.wifi_bin, "opt/clova-wifi/bin/clova-wifi", 0o755)
            add_file(dst, args.wifi_firewall_bin, "opt/clova-wifi/bin/xtables-legacy-multi", 0o755)
            add_link(dst, "opt/clova-wifi/bin/iptables", "xtables-legacy-multi")
            add_link(dst, "opt/clova-wifi/bin/ip6tables", "xtables-legacy-multi")
            for prompt in ("start", "code", "retry", "testing", "saved", "timeout", "cancel", *map(str, range(10))):
                add_file(dst, os.path.join(args.wifi_voice_dir, prompt + ".wav"), "opt/clova-wifi/voice/" + prompt + ".wav", 0o644)

        # Native Tenclass greet & goodbye PCM
        add_file(dst, os.path.join(args.sounds_dir, "greet.raw"), "opt/xiaozhi/sounds/greet.raw", 0o644)
        add_file(dst, os.path.join(args.sounds_dir, "goodbye.raw"), "opt/xiaozhi/sounds/goodbye.raw", 0o644)
        if args.startup_chime:
            add_file(dst, args.startup_chime, "opt/xiaozhi/sounds/startup.wav", 0o644)

        # Bluetooth A2DP stack + locked LADSPA EQ preset
        add_tree(dst, args.stage_bt, "opt/bt", skip_rel=("bin/clova-bt-ctl",))
        add_file(dst, os.path.join(args.repo_core, "bluetooth/scripts/clova-bt-ctl"), "opt/bt/bin/clova-bt-ctl", 0o755)

        # Optional maintenance Dropbear SSH stack (disabled by default via S55dropbear)
        add_tree(dst, args.stage_ssh, "opt/ssh")

        # Release metadata
        version = "1.0.0-wifi-provisioning-lab" if args.wifi_bin else "1.0.0"
        rel_info = (
            'CLOVA_EDITION="Clova Xiaozhi Edition"\n'
            f'CLOVA_VERSION="{version}"\n'
            'CLOVA_DEFAULT_BACKEND="https://api.tenclass.net/xiaozhi/ota/"\n'
            'CLOVA_WAKE_WORDS="alexa,jarvis"\n'
            'CLOVA_WAKE_WORD_DEFAULT="alexa"\n'
            'CLOVA_EQ_PRESET="125Hz:+9.5dB,80Hz:+3.8dB,7.5kHz:+1.8dB,Makeup:+3.0dB"\n'
            'CLOVA_SSH_DEFAULT="disabled"\n'
        ).encode("utf-8")
        add_bytes(dst, "etc/clova-release", rel_info, 0o644)

    size_mb = os.path.getsize(args.output) / (1024 * 1024)
    digest = sha256_file(args.output)
    print(f"[BUILD] Created {args.output} ({size_mb:.2f} MiB, copied={copied}, skipped={skipped})")
    print(f"[SHA256] {digest}  {os.path.basename(args.output)}")
    verify_output(args.output, args.forbid, bool(args.wifi_bin))


if __name__ == "__main__":
    main()
