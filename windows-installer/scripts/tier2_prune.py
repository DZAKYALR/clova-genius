#!/usr/bin/env python3
"""Produce a Tier 2 candidate from a Tier 1 (sanitized) release zip.

Tier 2 removes the vendor binaries this project never runs. Only the vendor
files the boot chain actually reaches are kept:

    system/workdir/evn_amlogic.sh            sourced by /etc/init.d/S05linkplay.sh
    system/workdir/lib/alsa/**               copied to /tmp by S05linkplay.sh
    system/workdir/misc/config               copied to /tmp by evn_amlogic.sh
    plus small provenance/utility files

Everything else under system/workdir — the 41 vendor binaries, their libraries,
the Korean voice prompts, factory images and MCU blobs — is dropped.

The candidate is an experiment, not a release: it still redistributes the kept
vendor files, so it does not by itself settle the licensing question (Tier 4
does). It exists to measure size, RAM, boot time and stability against Tier 1.

    python3 scripts/tier2_prune.py TIER1.zip DEST_DIR
    python3 scripts/tier2_prune.py --self-test

Exit code is non-zero if a kept file is missing or the result carries a key.
"""
import gzip
import hashlib
import io
import os
import sys
import tarfile
import zipfile
from pathlib import Path

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from audit_release_package import PEM_KEY_BLOCK, release_version  # noqa: E402

VENDOR_ROOT = "system/workdir/"

# Kept because the boot chain reads them. A trailing slash means the directory.
TIER2_KEEP = (
    VENDOR_ROOT + "evn_amlogic.sh",
    VENDOR_ROOT + "lib/alsa/",
    VENDOR_ROOT + "misc/config",
    VENDOR_ROOT + "S05linkplay.sh",
    VENDOR_ROOT + "release.txt",
    VENDOR_ROOT + "ReleaseVersion",
    VENDOR_ROOT + "MVver",
    VENDOR_ROOT + "default.script",
    VENDOR_ROOT + "delay_reboot.sh",
    VENDOR_ROOT + "ubinize.cfg",
)

# Directory entries kept so the tree stays navigable.
TIER2_KEEP_DIRS = (
    VENDOR_ROOT,
    VENDOR_ROOT + "lib",
    VENDOR_ROOT + "lib/alsa",
    VENDOR_ROOT + "misc",
    VENDOR_ROOT + "driver",
    VENDOR_ROOT + "wifi",
)


def keep(name):
    if name in TIER2_KEEP_DIRS:
        return True
    for entry in TIER2_KEEP:
        if name.startswith(entry) if entry.endswith("/") else name == entry:
            return True
    return False


def prune_rootfs(raw):
    out = io.BytesIO()
    kept, dropped = [], []
    with tarfile.open(fileobj=io.BytesIO(raw), mode="r:gz") as src, \
            tarfile.open(fileobj=out, mode="w", format=tarfile.GNU_FORMAT) as dst:
        for member in src:
            name = member.name.lstrip("./")
            if name.startswith(VENDOR_ROOT) and not keep(name):
                dropped.append(name)
                continue
            kept.append(name)
            dst.addfile(member, src.extractfile(member) if member.isfile() else None)

    missing = [e for e in TIER2_KEEP if not e.endswith("/") and e not in kept]
    if missing:
        raise ValueError(f"Tier 1 package is missing kept vendor files: {missing}")
    if not any(n.startswith(VENDOR_ROOT + "lib/alsa/") for n in kept):
        raise ValueError("Tier 1 package is missing system/workdir/lib/alsa/")
    return gzip.compress(out.getvalue(), compresslevel=6, mtime=0), dropped, kept


def main(src_zip, dest_dir):
    src_zip, dest_dir = Path(src_zip), Path(dest_dir)
    version = release_version(src_zip.name)
    zf = zipfile.ZipFile(src_zip)
    root = {n.split("/")[0] for n in zf.namelist()}.pop() + "/"
    files = {n[len(root):]: zf.read(n) for n in zf.namelist() if not n.endswith("/")}
    old = [n for n in files if n.endswith("-rootfs.tar.gz")][0]

    pruned, dropped, kept = prune_rootfs(files[old])

    # The pruned image must still be secret-free before it is written out.
    with tarfile.open(fileobj=io.BytesIO(pruned), mode="r:gz") as t:
        for m in t.getmembers():
            if m.isfile() and PEM_KEY_BLOCK.search(t.extractfile(m).read()):
                raise SystemExit(f"ERROR: {m.name} still carries a private key block")

    def digest(data):
        return hashlib.sha256(data).hexdigest()

    with tarfile.open(fileobj=io.BytesIO(files[old]), mode="r:gz") as t:
        before = len(t.getmembers())
    files.pop(old)
    files[f"firmware/clova-xiaozhi-v{version}-rootfs.tar.gz"] = pruned
    # Drop the inherited manifest before regenerating it, or it would list itself.
    files.pop("firmware/SHA256SUMS.txt", None)
    files["firmware/SHA256SUMS.txt"] = "".join(
        f"{digest(files[n])}  {Path(n).name}\n" for n in sorted(files) if n.startswith("firmware/")
    ).encode()

    out_name = f"Clova-Xiaozhi-v{version}-Windows-x64-tier2"
    dest_dir.mkdir(parents=True, exist_ok=True)
    out = dest_dir / (out_name + ".zip")
    with zipfile.ZipFile(out, "w") as z:
        for entry, data in sorted(files.items()):
            z.writestr(out_name + "/" + entry, data, compress_type=zipfile.ZIP_DEFLATED, compresslevel=6)
    out.with_suffix(".zip.sha256").write_text(f"{digest(out.read_bytes())}  {out.name}\n")

    print(f"rootfs tar.gz : {len(files[f'firmware/clova-xiaozhi-v{version}-rootfs.tar.gz']):,} B")
    print(f"kept members  : {len(kept)} (was {before})")
    print(f"dropped       : {len(dropped)}")
    print(f"wrote {out} ({out.stat().st_size:,} bytes)")


if __name__ == "__main__":
    if len(sys.argv) == 2 and sys.argv[1] == "--self-test":
        assert keep("system/workdir/evn_amlogic.sh")
        assert keep("system/workdir/lib/alsa/alsa.conf")
        assert keep("system/workdir/misc/config")
        assert not keep("system/workdir/bin/rootApp")
        assert not keep("system/workdir/misc/mcu.bin")
        assert not keep("system/workdir/lib/libhrsc.so")
        print("[SELF-TEST] Tier 2 keep-list behaves as intended")
        sys.exit(0)
    if len(sys.argv) != 3:
        print(__doc__)
        sys.exit(2)
    main(sys.argv[1], sys.argv[2])
