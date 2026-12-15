#!/usr/bin/env python3
"""
Build secret-free public firmware rootfs for Clova Xiaozhi Edition.
Produces clova-xiaozhi-<version>-rootfs.tar.gz ready for flashing to NAND mtd1 (ubi0_0).
Strictly excludes all personal Wi-Fi configs, Xiaozhi activations, SSH keys, and BT pairings.

`--self-test` exercises the output guards without building anything.
"""
import argparse
import gzip
import hashlib
import io
import json
import os
import stat
import sys
import tarfile
import tempfile

# The vendor-secret policy lives with the release gate so a from-source build
# and a repackage of the base cannot drift apart.
sys.path.insert(
    0,
    os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))),
                 "windows-installer", "scripts"),
)
from audit_release_package import VENDOR_SECRETS  # noqa: E402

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

# The offline prompts the manager verifies in `clova-wifi check`. Keep this in
# sync with that list: shipping a file the binary never plays, or missing one it
# does, are both release bugs.
WIFI_VOICE_PROMPTS = ("start", "retry", "testing", "saved", "timeout", "cancel") + tuple(
    map(str, range(10))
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
    "opt/mww/model/alexa.json",
    "opt/mww/model/alexa.tflite",
    "opt/mww/model/jarvis.json",
    "opt/mww/model/jarvis.tflite",
    "opt/xiaozhi/bin/pcm2opus",
    "opt/xiaozhi/bin/opus2pcm",
    "opt/ssh/sbin/dropbear",
    "etc/clova-release",
)

# The wake word models and their manifests are shipped explicitly when
# --mww-model-dir is given, so the image always carries the calibrated cutoff
# instead of whatever happened to sit in the base rootfs. These names are then
# dropped from the base to avoid two tar members with the same path.
MWW_MODEL_ENTRIES = (
    "opt/mww/model/alexa.json",
    "opt/mww/model/alexa.tflite",
    "opt/mww/model/jarvis.json",
    "opt/mww/model/jarvis.tflite",
)

# Directory entry too, so the output does not end up with two tar members for
# opt/mww/model.
MWW_MODEL_SKIP = MWW_MODEL_ENTRIES + ("opt/mww/model",)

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
    if n in VENDOR_SECRETS:
        return True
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


def wav_format_ok(path: str, rate: int = 48000, channels: int = 2, bits: int = 16) -> bool:
    """True when the file is PCM WAV at the exact format plughw:0,0 can play.

    The device does not resample, so a prompt at the wrong rate plays at the
    wrong speed. Checking here fails the release build instead of the device.
    """
    try:
        with open(path, "rb") as f:
            header = f.read(12)
            if len(header) < 12 or header[0:4] != b"RIFF" or header[8:12] != b"WAVE":
                return False
            while True:
                chunk = f.read(8)
                if len(chunk) < 8:
                    return False
                size = int.from_bytes(chunk[4:8], "little")
                if chunk[0:4] == b"fmt ":
                    body = f.read(size)
                    if len(body) < 16:
                        return False
                    return (
                        int.from_bytes(body[0:2], "little") == 1
                        and int.from_bytes(body[2:4], "little") == channels
                        and int.from_bytes(body[4:8], "little") == rate
                        and int.from_bytes(body[14:16], "little") == bits
                    )
                f.seek(size, 1)
    except OSError:
        return False


def sha256_file(path: str) -> str:
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b""):
            h.update(chunk)
    return h.hexdigest()


def _synthetic_rootfs(path: str, jarvis_cutoff=0.9, jarvis_raw=None, omit=(), extra=(), alsa_raw=None) -> None:
    """Write a minimal tar.gz holding every required entry, for guard testing."""
    entries = dict.fromkeys(REQUIRED_ENTRIES)
    if extra:
        entries.update(dict.fromkeys(extra))
    for name in omit:
        entries.pop(name, None)
    with tarfile.open(path, "w:gz") as tar:
        for entry in entries:
            data = b"x"
            if entry == "opt/bt/etc/alsa-bt.conf":
                data = alsa_raw if alsa_raw is not None else b"controls [ 9.5 3.8 1.8 3.0 ]"
            elif entry == "opt/mww/model/jarvis.json":
                data = jarvis_raw if jarvis_raw is not None else (
                    b'{"micro": {"probability_cutoff": %s}}' % str(jarvis_cutoff).encode()
                )
            info = tarfile.TarInfo(entry)
            info.size = len(data)
            tar.addfile(info, io.BytesIO(data))


def self_test() -> None:
    """Prove the output guards actually fire.

    A guard that silently stopped working is worse than no guard: the build
    would report success while shipping the regression it was meant to block.
    """
    failures = []

    def expect(label: str, ok: bool) -> None:
        print(f"  {'PASS' if ok else 'FAIL'}  {label}")
        if not ok:
            failures.append(label)

    def refuses(label: str, **kwargs) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            out = os.path.join(tmp, "rootfs.tar.gz")
            _synthetic_rootfs(out, **kwargs)
            try:
                verify_output(out)
            except SystemExit:
                expect(label, True)
            else:
                expect(label, False)

    def accepts(label: str, **kwargs) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            out = os.path.join(tmp, "rootfs.tar.gz")
            _synthetic_rootfs(out, **kwargs)
            try:
                verify_output(out)
            except SystemExit as exc:
                print(f"        unexpected refusal: {exc}")
                expect(label, False)
            else:
                expect(label, True)

    print("[SELF-TEST] verify_output guards")
    accepts("calibrated Jarvis cutoff 0.9 is accepted")
    refuses("upstream cutoff 0.97 is refused", jarvis_cutoff=0.97)
    refuses("cutoff 0.95 is refused", jarvis_cutoff=0.95)
    refuses("cutoff 0.85 is refused", jarvis_cutoff=0.85)
    refuses("unparseable Jarvis manifest is refused", jarvis_raw=b"not json")
    refuses("missing required entry is refused", omit=("opt/mww/model/jarvis.tflite",))
    refuses(
        "unlocked Bluetooth EQ preset is refused",
        alsa_raw=b"controls [ 0.0 0.0 0.0 0.0 ]",
    )
    refuses(
        "vendor secret material is refused",
        extra=("system/workdir/misc/stunnel.pem", "system/workdir/ble_local_keys"),
    )

    print("[SELF-TEST] wav_format_ok")
    with tempfile.TemporaryDirectory() as tmp:
        good = os.path.join(tmp, "good.wav")
        with open(good, "wb") as f:
            f.write(b"RIFF" + (36).to_bytes(4, "little") + b"WAVE")
            f.write(b"fmt " + (16).to_bytes(4, "little"))
            f.write((1).to_bytes(2, "little") + (2).to_bytes(2, "little"))
            f.write((48000).to_bytes(4, "little") + (192000).to_bytes(4, "little"))
            f.write((4).to_bytes(2, "little") + (16).to_bytes(2, "little"))
            f.write(b"data" + (0).to_bytes(4, "little"))
        expect("48 kHz stereo 16-bit WAV accepted", wav_format_ok(good))

        mono16k = os.path.join(tmp, "mono16k.wav")
        with open(mono16k, "wb") as f:
            f.write(b"RIFF" + (36).to_bytes(4, "little") + b"WAVE")
            f.write(b"fmt " + (16).to_bytes(4, "little"))
            f.write((1).to_bytes(2, "little") + (1).to_bytes(2, "little"))
            f.write((16000).to_bytes(4, "little") + (32000).to_bytes(4, "little"))
            f.write((2).to_bytes(2, "little") + (16).to_bytes(2, "little"))
            f.write(b"data" + (0).to_bytes(4, "little"))
        expect("16 kHz mono WAV refused", not wav_format_ok(mono16k))
        expect("non-WAV bytes refused", not wav_format_ok(os.path.join(tmp, "missing.wav")))

    print("[SELF-TEST] Wi-Fi prompt list matches what clova-wifi check requires")
    expect("16 prompts, no stale 'code'", len(WIFI_VOICE_PROMPTS) == 16 and "code" not in WIFI_VOICE_PROMPTS)
    expect("digits 0-9 present", all(str(d) in WIFI_VOICE_PROMPTS for d in range(10)))
    expect(
        "named prompts present",
        set(WIFI_VOICE_PROMPTS) >= {"start", "retry", "testing", "saved", "timeout", "cancel"},
    )

    print("[SELF-TEST] base-rootfs model entries are dropped when shipping models explicitly")
    expect(
        "all four model paths skipped",
        all(n in MWW_MODEL_SKIP for n in MWW_MODEL_ENTRIES) and "opt/mww/model" in MWW_MODEL_SKIP,
    )
    expect(
        "FORBIDDEN prefixes still skip personal data",
        should_skip("etc/xiaozhi/wakeword.json") and should_skip("etc/xiaozhi/config.json"),
    )

    if failures:
        raise SystemExit(f"[SELF-TEST] FAILED: {len(failures)} check(s): {failures}")
    print("[SELF-TEST] all guards behave as intended")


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
            "opt/clova-wifi/bin/xtables-legacy-multi",
            *tuple(f"opt/clova-wifi/voice/{p}.wav" for p in WIFI_VOICE_PROMPTS),
        )
        if "etc/init.d/S42wifi" in present:
            raise SystemExit("ERROR: Vendor S42wifi conflicts with managed provisioning")
    missing = [e for e in required if e not in present]
    if missing:
        raise SystemExit(f"ERROR: Missing required files in output rootfs: {missing}")
    leaked = sorted(set(VENDOR_SECRETS) & present)
    if leaked:
        raise SystemExit(f"ERROR: vendor secret material must not ship: {leaked}")
    if dlp_hits:
        raise SystemExit(f"ERROR: DLP verification failed: {dlp_hits}")
    print(f"[VERIFY] PASS: {len(present)} entries, all {len(required)} required components present, 0 DLP violations, locked EQ verified.")


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--base-rootfs")
    ap.add_argument("--client-bin")
    ap.add_argument("--repo-core")
    ap.add_argument("--stage-bt")
    ap.add_argument("--stage-ssh")
    ap.add_argument("--sounds-dir")
    ap.add_argument(
        "--mww-model-dir",
        help="Directory holding alexa.json/tflite and jarvis.json/tflite; these are shipped "
        "explicitly so the image always carries the calibrated wake word manifests",
    )
    ap.add_argument("--startup-chime", help="Original vendor startup chime WAV")
    ap.add_argument("--wifi-bin", help="Experimental ARM64 clova-wifi binary")
    ap.add_argument("--wifi-firewall-bin", help="Experimental ARM64 xtables-legacy-multi binary")
    ap.add_argument("--wifi-voice-dir", help="Indonesian WAV prompts generated by build_wifi_voice.py")
    ap.add_argument("--output")
    ap.add_argument("--version", help="Value written to CLOVA_VERSION in etc/clova-release")
    ap.add_argument("--forbid", action="append", default=[], help="Extra forbidden strings for DLP scan")
    ap.add_argument(
        "--self-test",
        action="store_true",
        help="Exercise the output guards (calibrated Jarvis cutoff, Wi-Fi prompt format) and exit",
    )
    args = ap.parse_args()
    if args.self_test:
        self_test()
        return
    missing_args = [
        name
        for name, value in (
            ("--base-rootfs", args.base_rootfs),
            ("--client-bin", args.client_bin),
            ("--repo-core", args.repo_core),
            ("--stage-bt", args.stage_bt),
            ("--stage-ssh", args.stage_ssh),
            ("--sounds-dir", args.sounds_dir),
            ("--output", args.output),
        )
        if not value
    ]
    if missing_args:
        ap.error("the following arguments are required: " + ", ".join(missing_args))
    wifi_inputs = (args.wifi_bin, args.wifi_firewall_bin, args.wifi_voice_dir)
    if any(wifi_inputs) and not all(wifi_inputs):
        ap.error("supply both experimental Wi-Fi binaries and the voice directory")

    os.makedirs(os.path.dirname(os.path.abspath(args.output)), exist_ok=True)
    copied = 0
    skipped = 0
    # mtime=0 and an empty gzip filename keep the image byte-identical across
    # builds of the same inputs. Without them the container carries the build
    # time and the output path, so the hash published with the release could not
    # be reproduced by rebuilding from the same source.
    with open(args.output, "wb") as raw, gzip.GzipFile(
        filename="", mode="wb", fileobj=raw, compresslevel=6, mtime=0
    ) as gz, tarfile.open(args.base_rootfs, "r:gz") as src, tarfile.open(fileobj=gz, mode="w") as dst:
        for m in src.getmembers():
            if should_skip(m.name) or (args.wifi_bin and norm(m.name) == "etc/init.d/S42wifi"):
                skipped += 1
                continue
            if args.mww_model_dir and norm(m.name).rstrip("/") in MWW_MODEL_SKIP:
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
            for prompt in WIFI_VOICE_PROMPTS:
                src = os.path.join(args.wifi_voice_dir, prompt + ".wav")
                if not wav_format_ok(src):
                    raise SystemExit(
                        f"ERROR: {prompt}.wav must be 48 kHz stereo 16-bit PCM WAV "
                        "(plughw:0,0 does not resample)"
                    )
                add_file(dst, src, "opt/clova-wifi/voice/" + prompt + ".wav", 0o644)

        # Native Tenclass greet & goodbye PCM
        add_file(dst, os.path.join(args.sounds_dir, "greet.raw"), "opt/xiaozhi/sounds/greet.raw", 0o644)
        add_file(dst, os.path.join(args.sounds_dir, "goodbye.raw"), "opt/xiaozhi/sounds/goodbye.raw", 0o644)
        if args.startup_chime:
            add_file(dst, args.startup_chime, "opt/xiaozhi/sounds/startup.wav", 0o644)

        # microWakeWord models. Shipped from the caller so a rebuilt image cannot
        # silently inherit a stale cutoff from the base rootfs.
        if args.mww_model_dir:
            add_dir(dst, "opt/mww/model", 0o755)
            for entry in MWW_MODEL_ENTRIES:
                add_file(dst, os.path.join(args.mww_model_dir, os.path.basename(entry)), entry, 0o644)

        # Bluetooth A2DP stack + locked LADSPA EQ preset
        add_tree(dst, args.stage_bt, "opt/bt", skip_rel=("bin/clova-bt-ctl",))
        add_file(dst, os.path.join(args.repo_core, "bluetooth/scripts/clova-bt-ctl"), "opt/bt/bin/clova-bt-ctl", 0o755)

        # Optional maintenance Dropbear SSH stack (disabled by default via S55dropbear)
        add_tree(dst, args.stage_ssh, "opt/ssh")

        # Release metadata
        version = args.version or ("1.0.0-wifi-provisioning-lab" if args.wifi_bin else "1.0.0")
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
