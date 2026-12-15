#!/usr/bin/env python3
"""Produce a Tier 4 (vendor-from-device) package from a Tier 1 release zip.

Tier 4 settles the redistribution problem Tier 2 only measured. The vendor tree
`system/workdir/**` is the part of the rootfs this project does not own, so the
package ships none of it: the installer keeps the tree already on the device and
carries it across the write. Nothing has to be extracted by hand, and no vendor
material is published.

What the package carries instead is `firmware/vendor-from-device.json`, which
tells the installer to take that path and which files the boot chain needs the
device to supply. The gate reads it too, so the claim is auditable in the bytes.

Tier 4 is update-only: a device whose tree is gone has nothing to preserve, and
the installer refuses Fresh Install rather than flash a rootfs with no vendor
firmware. That is the documented limit of this tier.

    python3 scripts/tier4_from_device.py TIER1.zip DEST_DIR
    python3 scripts/tier4_from_device.py --self-test

Exit code is non-zero if the result still carries vendor material or a key.
"""
import gzip
import hashlib
import io
import json
import os
import sys
import tarfile
import zipfile
from pathlib import Path

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from audit_release_package import PEM_KEY_BLOCK, release_version  # noqa: E402

VENDOR_ROOT = "system/workdir/"

# What the boot chain reads, and therefore what the device must still have before
# the installer is allowed to wipe the partition. Kept in step with
# sshflash.VendorTreeRequired; the release gate asserts the two agree.
VENDOR_REQUIRED = [
    "system/workdir/evn_amlogic.sh",
    "system/workdir/misc/config",
    "system/workdir/lib/alsa/alsa.conf",
]

MANIFEST_NAME = "vendor-from-device.json"


def strip_vendor_tree(raw):
    """Return the rootfs with every system/workdir entry removed."""
    out = io.BytesIO()
    dropped = []
    with tarfile.open(fileobj=io.BytesIO(raw), mode="r:gz") as src, \
            tarfile.open(fileobj=out, mode="w", format=tarfile.GNU_FORMAT) as dst:
        for member in src:
            if member.name.lstrip("./").startswith(VENDOR_ROOT):
                dropped.append(member.name)
                continue
            dst.addfile(member, src.extractfile(member) if member.isfile() else None)
    if not dropped:
        raise ValueError("Tier 1 package carries no system/workdir to strip")
    return gzip.compress(out.getvalue(), compresslevel=6, mtime=0), dropped


def manifest(version):
    return json.dumps({
        "version": version,
        "base": "device",
        "vendor_tree": "system/workdir",
        "require": VENDOR_REQUIRED,
    }, indent=2).encode() + b"\n"


def main(src_zip, dest_dir):
    src_zip, dest_dir = Path(src_zip), Path(dest_dir)
    version = release_version(src_zip.name)
    zf = zipfile.ZipFile(src_zip)
    root = {n.split("/")[0] for n in zf.namelist()}.pop() + "/"
    files = {n[len(root):]: zf.read(n) for n in zf.namelist() if not n.endswith("/")}
    old = [n for n in files if n.endswith("-rootfs.tar.gz")][0]

    stripped, dropped = strip_vendor_tree(files[old])

    # The stripped image must still be secret-free, and must no longer carry any
    # of the tree: a stray entry would mean the package still redistributes it.
    with tarfile.open(fileobj=io.BytesIO(stripped), mode="r:gz") as t:
        for m in t.getmembers():
            if m.name.lstrip("./").startswith(VENDOR_ROOT):
                raise SystemExit(f"ERROR: {m.name} still ships in the Tier 4 rootfs")
            if m.isfile() and PEM_KEY_BLOCK.search(t.extractfile(m).read()):
                raise SystemExit(f"ERROR: {m.name} still carries a private key block")

    files.pop(old)
    files[f"firmware/clova-xiaozhi-v{version}-rootfs.tar.gz"] = stripped
    files[f"firmware/{MANIFEST_NAME}"] = manifest(version)
    # Drop the inherited manifest before regenerating it, or it would list itself.
    files.pop("firmware/SHA256SUMS.txt", None)
    files["firmware/SHA256SUMS.txt"] = "".join(
        f"{hashlib.sha256(files[n]).hexdigest()}  {Path(n).name}\n"
        for n in sorted(files) if n.startswith("firmware/")
    ).encode()

    out_name = f"Clova-Xiaozhi-v{version}-Windows-x64-tier4"
    dest_dir.mkdir(parents=True, exist_ok=True)
    out = dest_dir / (out_name + ".zip")
    with zipfile.ZipFile(out, "w") as z:
        for entry, data in sorted(files.items()):
            z.writestr(out_name + "/" + entry, data, compress_type=zipfile.ZIP_DEFLATED, compresslevel=6)
    digest = hashlib.sha256(out.read_bytes()).hexdigest()
    out.with_suffix(".zip.sha256").write_text(f"{digest}  {out.name}\n")

    print(f"rootfs tar.gz : {len(stripped):,} B")
    print(f"vendor entries removed: {len(dropped)}")
    print(f"wrote {out} ({out.stat().st_size:,} bytes)")


if __name__ == "__main__":
    if len(sys.argv) == 2 and sys.argv[1] == "--self-test":
        src = io.BytesIO()
        with tarfile.open(fileobj=src, mode="w:gz") as t:
            for name, data in (
                ("usr/local/bin/clova-xiaozhi-v2", b"client"),
                ("system/workdir/evn_amlogic.sh", b"vendor"),
                ("system/workdir/bin/rootApp", b"vendor binary"),
                ("etc/clova-release", b'release'),
            ):
                info = tarfile.TarInfo(name)
                info.size = len(data)
                t.addfile(info, io.BytesIO(data))
        out, dropped = strip_vendor_tree(src.getvalue())
        with tarfile.open(fileobj=io.BytesIO(out), mode="r:gz") as t:
            names = [m.name for m in t.getmembers()]
        assert not any(n.startswith(VENDOR_ROOT) for n in names), names
        assert "usr/local/bin/clova-xiaozhi-v2" in names and "etc/clova-release" in names
        assert len(dropped) == 2, dropped
        m = json.loads(manifest("1.2.1"))
        assert m["base"] == "device" and m["vendor_tree"] == "system/workdir"
        assert m["require"] == VENDOR_REQUIRED
        print("[SELF-TEST] Tier 4 strip keeps the project rootfs and drops the vendor tree")
        sys.exit(0)
    if len(sys.argv) != 3:
        print(__doc__)
        sys.exit(2)
    main(sys.argv[1], sys.argv[2])
