"""Repackage the verified base package with a freshly built client and installer.

The base package (boot chain, drivers, rootfs) is pinned by digest. Only the
ARM64 client and etc/clova-release version are replaced inside the rootfs, and
the installer .exe is swapped in, so the release stays reproducible.

The release version comes from internal/edition/edition.go, so a version bump
never leaves a stale literal behind in this file:

    python3 scripts/package_release.py BASE.zip CLIENT_ARM64 INSTALLER.exe DEST_DIR

Set CLOVA_RELEASE_DATE=YYYYMMDD to pin the zip timestamp (default below).
"""
import gzip
import hashlib
import io
import os
import re
import sys
import tarfile
import zipfile
from pathlib import Path

from audit_release_package import EXPECTED_CLIENT, EXPECTED_INSTALLER, VENDOR_SECRETS

# The verified base package: hardware-tested boot chain, drivers and rootfs.
BASE_SHA = "a28edf966ebc0bf86975dee1b72d54792f7c6c0034f39932fde55ccf21d38392"
# The edition line the base ships; packaging rewrites it to the new version.
BASE_VERSION = "1.1.0"
# Fixed zip timestamp keeps the archive byte-for-byte reproducible per release.
ZIP_DATE = (2026, 12, 15, 0, 0, 0)

WIN = Path(__file__).resolve().parents[1]
ROOT = WIN.parent


def release_version():
    text = (WIN / "internal" / "edition" / "edition.go").read_text(encoding="utf-8")
    match = re.search(r'^const Version = "([^"]+)"', text, re.MULTILINE)
    if not match:
        raise SystemExit("ERROR: could not read Version from internal/edition/edition.go")
    return match.group(1)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def zip_date():
    raw = os.environ.get("CLOVA_RELEASE_DATE")
    if not raw:
        return ZIP_DATE
    return (int(raw[:4]), int(raw[4:6]), int(raw[6:8]), 0, 0, 0)


def firmware(data, client, version):
    out = io.BytesIO()
    changed = set()
    dropped = set()
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:gz") as src, \
            tarfile.open(fileobj=out, mode="w", format=tarfile.GNU_FORMAT) as dst:
        for member in src:
            name = member.name.removeprefix("./")
            # Vendor secret material is dropped, never republished: the keys in
            # every release up to v1.2 are compromised. See docs/SANITIZATION-AUDIT.md.
            if name in VENDOR_SECRETS:
                dropped.add(name)
                continue
            content = src.extractfile(member) if member.isfile() else None
            if name == "usr/local/bin/clova-xiaozhi-v2":
                content = io.BytesIO(client)
                member.size = len(client)
                changed.add(name)
            if name == "etc/clova-release":
                text = content.read()
                old = f'CLOVA_VERSION="{BASE_VERSION}"'.encode()
                if text.count(old) != 1:
                    raise ValueError("unexpected base edition in etc/clova-release")
                content = io.BytesIO(text.replace(old, f'CLOVA_VERSION="{version}"'.encode()))
                changed.add(name)
            dst.addfile(member, content)
    if len(changed) != 2:
        raise ValueError("missing client or edition in the base rootfs")
    if dropped != set(VENDOR_SECRETS):
        raise ValueError(f"base rootfs did not carry the expected vendor secrets: {sorted(set(VENDOR_SECRETS) - dropped)}")
    return gzip.compress(out.getvalue(), compresslevel=6, mtime=0)


def main(base, client, exe, destination):
    version = release_version()
    name = f"Clova-Xiaozhi-v{version}-Windows-x64"
    # This builds the full-rootfs package, so it takes the Tier 1 installer;
    # Tier 4 derives from the result and is pinned to the same build.
    if (digest(base.read_bytes()), digest(client.read_bytes()), digest(exe.read_bytes())) != (
            BASE_SHA, EXPECTED_CLIENT, EXPECTED_INSTALLER["1"]):
        raise ValueError("unverified package input")

    files = {}
    with zipfile.ZipFile(base) as z:
        for entry in z.namelist():
            if entry.endswith("/"):
                continue
            rel = entry.split("/", 1)[1]
            if rel.endswith("-rootfs.tar.gz"):
                files[f"firmware/clova-xiaozhi-v{version}-rootfs.tar.gz"] = firmware(
                    z.read(entry), client.read_bytes(), version)
            elif rel.startswith(("firmware/", "drivers/")) and not rel.endswith("SHA256SUMS.txt"):
                files[rel] = z.read(entry)

    files["firmware/SHA256SUMS.txt"] = "".join(
        f"{digest(files[n])}  {Path(n).name}\n" for n in sorted(files) if n.startswith("firmware/")
    ).encode()
    files["ClovaXiaozhiInstaller.exe"] = exe.read_bytes()
    # LICENSES ships from the repo so third-party attribution cannot go stale.
    files["LICENSES.txt"] = (ROOT / "LICENSES.md").read_text(encoding="utf-8").replace("\n", "\r\n").encode()
    for notes in ("README-WINDOWS.txt", f"RELEASE-NOTES-v{version}.md"):
        files[notes] = (WIN / notes).read_text(encoding="utf-8").replace("\n", "\r\n").encode()

    output = destination / (name + ".zip")
    with zipfile.ZipFile(output, "w") as z:
        for entry, data in sorted(files.items()):
            info = zipfile.ZipInfo(name + "/" + entry, zip_date())
            info.external_attr = 0o100644 << 16
            z.writestr(info, data, compress_type=zipfile.ZIP_DEFLATED, compresslevel=6)
    output.with_suffix(".zip.sha256").write_text(f"{digest(output.read_bytes())}  {output.name}\n")
    print(f"Wrote {output} ({output.stat().st_size} bytes) for v{version}")


if __name__ == "__main__":
    if len(sys.argv) != 5:
        print(__doc__)
        sys.exit(2)
    main(*map(Path, sys.argv[1:]))
