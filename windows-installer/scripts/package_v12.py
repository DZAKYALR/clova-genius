"""Repackage verified v1.1.0-rc2 assets with the accepted v1.2 client and installer."""
import gzip
import hashlib
import io
import sys
import tarfile
import zipfile
from pathlib import Path

from audit_release_package import EXPECTED_CLIENT, EXPECTED_INSTALLER

BASE_SHA = "a28edf966ebc0bf86975dee1b72d54792f7c6c0034f39932fde55ccf21d38392"
NAME = "Clova-Xiaozhi-v1.2-Windows-x64"
WIN = Path(__file__).resolve().parents[1]


def digest(data):
    return hashlib.sha256(data).hexdigest()


def firmware(data, client):
    out = io.BytesIO()
    changed = set()
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:gz") as src, \
            tarfile.open(fileobj=out, mode="w", format=tarfile.GNU_FORMAT) as dst:
        for member in src:
            name = member.name.removeprefix("./")
            content = src.extractfile(member) if member.isfile() else None
            if name == "usr/local/bin/clova-xiaozhi-v2":
                content = io.BytesIO(client)
                member.size = len(client)
                changed.add(name)
            if name == "etc/clova-release":
                text = content.read()
                if text.count(b'CLOVA_VERSION="1.1.0"') != 1:
                    raise ValueError("unexpected edition")
                content = io.BytesIO(text.replace(b'CLOVA_VERSION="1.1.0"', b'CLOVA_VERSION="1.2.0"'))
                changed.add(name)
            dst.addfile(member, content)
    if len(changed) != 2:
        raise ValueError("missing client or edition")
    return gzip.compress(out.getvalue(), compresslevel=6, mtime=0)


def main(base, client, exe, destination):
    if (digest(base.read_bytes()), digest(client.read_bytes()), digest(exe.read_bytes())) != (
            BASE_SHA, EXPECTED_CLIENT, EXPECTED_INSTALLER):
        raise ValueError("unverified package input")
    files = {}
    with zipfile.ZipFile(base) as z:
        for entry in z.namelist():
            rel = entry.split("/", 1)[1]
            if rel.endswith("-rootfs.tar.gz"):
                files["firmware/clova-xiaozhi-v1.2-rootfs.tar.gz"] = firmware(z.read(entry), client.read_bytes())
            elif rel.startswith(("firmware/", "drivers/")) or rel == "LICENSES.txt":
                if not entry.endswith("/") and not rel.endswith("SHA256SUMS.txt"):
                    files[rel] = z.read(entry)
    files["firmware/SHA256SUMS.txt"] = "".join(
        f"{digest(files[n])}  {Path(n).name}\n" for n in sorted(files) if n.startswith("firmware/")
    ).encode()
    files["ClovaXiaozhiInstaller.exe"] = exe.read_bytes()
    for name in ("README-WINDOWS.txt", "RELEASE-NOTES-v1.2.md"):
        files[name] = (WIN / name).read_text(encoding="utf-8").replace("\n", "\r\n").encode()
    output = destination / (NAME + ".zip")
    with zipfile.ZipFile(output, "w") as z:
        for name, data in sorted(files.items()):
            info = zipfile.ZipInfo(NAME + "/" + name, (2026, 12, 14, 0, 0, 0))
            info.external_attr = 0o100644 << 16
            z.writestr(info, data, compress_type=zipfile.ZIP_DEFLATED, compresslevel=6)
    output.with_suffix(".zip.sha256").write_text(f"{digest(output.read_bytes())}  {output.name}\n")


if __name__ == "__main__":
    main(*map(Path, sys.argv[1:]))
