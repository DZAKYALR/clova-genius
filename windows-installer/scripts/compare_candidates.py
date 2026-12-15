#!/usr/bin/env python3
"""Compare two Clova Xiaozhi release candidates before hardware testing.

Reports what can be measured without a device — package size, rootfs size,
member counts, per-tree breakdown and the exact set of paths that differ.
RAM, boot time and stability are measured on the device with device_metrics.sh.

    python3 scripts/compare_candidates.py A.zip B.zip
"""
import gzip
import io
import sys
import tarfile
import zipfile
from pathlib import Path


def load(zp):
    z = zipfile.ZipFile(zp)
    root = {n.split("/")[0] for n in z.namelist()}.pop() + "/"
    files = {n[len(root):]: z.read(n) for n in z.namelist() if not n.endswith("/")}
    tar_name = [n for n in files if n.endswith("-rootfs.tar.gz")][0]
    raw = files[tar_name]
    with tarfile.open(fileobj=io.BytesIO(raw), mode="r:gz") as t:
        members = {m.name.lstrip("./"): m for m in t.getmembers()}
    return {
        "path": Path(zp),
        "zip_bytes": Path(zp).stat().st_size,
        "tar_name": tar_name,
        "tar_bytes": len(raw),
        "members": members,
        "raw": raw,
    }


def tree_bytes(raw, prefix):
    """Gzipped size of the members under one top-level tree."""
    buf = io.BytesIO()
    with tarfile.open(fileobj=io.BytesIO(raw), mode="r:gz") as src, \
            tarfile.open(fileobj=buf, mode="w") as out:
        for m in src.getmembers():
            if m.name.lstrip("./").startswith(prefix):
                out.addfile(m, src.extractfile(m) if m.isfile() else None)
    return len(gzip.compress(buf.getvalue(), compresslevel=6, mtime=0))


def main(pa, pb):
    a, b = load(pa), load(pb)
    print(f"A = {a['path'].name}")
    print(f"B = {b['path'].name}\n")

    print(f"{'metric':28} {'A':>16} {'B':>16} {'delta':>12}")
    for label, ka, kb in (
        ("ZIP size", a["zip_bytes"], b["zip_bytes"]),
        ("rootfs tar.gz", a["tar_bytes"], b["tar_bytes"]),
        ("rootfs members", len(a["members"]), len(b["members"])),
    ):
        d = kb - ka
        pct = (d / ka * 100) if ka else 0
        print(f"{label:28} {ka:>16,} {kb:>16,} {d:>+11,} ({pct:+.0f}%)")

    print("\nper-tree gzipped size")
    for prefix in ("system/", "opt/", "usr/", "etc/", "lib/", "var/", "bin/", "sbin/"):
        sa, sb = tree_bytes(a["raw"], prefix), tree_bytes(b["raw"], prefix)
        if sa or sb:
            print(f"  {prefix:8} {sa:>12,} -> {sb:>12,}  ({sb - sa:+,})")

    only_a = sorted(set(a["members"]) - set(b["members"]))
    only_b = sorted(set(b["members"]) - set(a["members"]))
    print(f"\nonly in A: {len(only_a)}   only in B: {len(only_b)}")
    groups = {}
    for n in only_a:
        key = "/".join(n.split("/")[:3]) if n.startswith("system/") else n.split("/")[0]
        groups[key] = groups.get(key, 0) + 1
    print("  removed (grouped):")
    for k in sorted(groups, key=lambda k: -groups[k]):
        print(f"    {groups[k]:>5}  {k}")
    if only_b:
        print("  added:", only_b[:20])

    print("\nnext: measure RAM / boot time / stability on the device")
    print("  scripts/device_metrics.sh <label>   (run once per candidate)")


if __name__ == "__main__":
    if len(sys.argv) != 3:
        print(__doc__)
        sys.exit(2)
    main(sys.argv[1], sys.argv[2])
