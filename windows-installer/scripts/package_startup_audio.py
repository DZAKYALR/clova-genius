#!/usr/bin/env python3
"""Build the Startup Audio RC ZIP from the known Windows v1.0 distribution."""

import argparse
import gzip
import hashlib
import io
from pathlib import Path
import shutil
import tarfile
from tempfile import TemporaryDirectory
import zipfile


PACKAGE_NAME = "Clova-Xiaozhi-v1.1-Startup-Audio-RC-r2-Windows-x64"
ROOTFS_NAME = "clova-xiaozhi-v1.0-rootfs.tar.gz"
CLIENT_PATH = "usr/local/bin/clova-xiaozhi-v2"
BASE_FIRMWARE = {
    "clova-128m-final.dtb": "2aaa1af524657165ed3e42602476d94526abfc8d1672699ca28d7b86724e35b9",
    "vmlinuz-6.12.32-current-meson64": "7f1447e678b2a2f117e1da25e1307157a7ff4d43b934582fed6b6febb116e59c",
    "initrd-clova-installer.cpio.gz": "d67b99789b8ce67c53a49ba7005c5ad081550aa89645b9f76510ebe7222f3713",
    ROOTFS_NAME: "222779bc9fd2c0737afb4185b0cb6b12cb432b172ccbd8b02560fc7fe506b9fa",
}


def sha256(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def replace_client(base_rootfs, target, client):
    replaced = False
    with tarfile.open(base_rootfs, "r:gz") as source, target.open("wb") as out:
        with gzip.GzipFile(filename="", fileobj=out, mode="wb", mtime=0) as compressed:
            with tarfile.open(fileobj=compressed, mode="w|") as result:
                for entry in source:
                    if entry.name.removeprefix("./") == CLIENT_PATH:
                        if replaced or not entry.isfile() or not entry.mode & 0o111:
                            raise ValueError("Invalid client entry in reference rootfs")
                        entry.size = len(client)
                        result.addfile(entry, io.BytesIO(client))
                        replaced = True
                    elif entry.isfile():
                        with source.extractfile(entry) as stream:
                            result.addfile(entry, stream)
                    else:
                        result.addfile(entry)
    if not replaced:
        raise ValueError("Client entry missing in reference rootfs")


def package(args):
    source_firmware = args.base_dir / "firmware"
    for name, expected in BASE_FIRMWARE.items():
        if sha256(source_firmware / name) != expected:
            raise ValueError(f"Reference firmware checksum mismatch: {name}")

    client = args.client_bin.read_bytes()
    if client[:6] != b"\x7fELF\x02\x01" or client[18:20] != b"\xb7\x00":
        raise ValueError("Expected a Linux ARM64 client executable")
    with args.installer_exe.open("rb") as stream:
        if stream.read(2) != b"MZ":
            raise ValueError("Expected a Windows installer executable")

    args.out_dir.mkdir(parents=True, exist_ok=True)
    archive_name = f"{PACKAGE_NAME}.zip"
    checksum_name = f"{archive_name}.sha256"
    for name in (archive_name, checksum_name):
        if (args.out_dir / name).exists():
            raise FileExistsError(args.out_dir / name)

    with TemporaryDirectory(dir=args.out_dir) as temp_dir:
        staging = Path(temp_dir)
        distribution = staging / PACKAGE_NAME
        firmware = distribution / "firmware"
        firmware.mkdir(parents=True)
        for name in BASE_FIRMWARE:
            if name == ROOTFS_NAME:
                replace_client(source_firmware / name, firmware / name, client)
            else:
                shutil.copyfile(source_firmware / name, firmware / name)
        checksums = "".join(f"{sha256(firmware / name)}  {name}\n" for name in BASE_FIRMWARE)
        (firmware / "SHA256SUMS.txt").write_text(checksums, encoding="utf-8")
        shutil.copyfile(args.installer_exe, distribution / "ClovaXiaozhiInstaller.exe")
        shutil.copyfile(args.base_dir / "LICENSES.txt", distribution / "LICENSES.txt")
        drivers = distribution / "drivers"
        drivers.mkdir()
        shutil.copyfile(args.base_dir / "drivers" / "zadig-2.9.exe", drivers / "zadig-2.9.exe")
        shutil.copyfile(Path(__file__).with_name("README-STARTUP-AUDIO.txt"), distribution / "README-WINDOWS.txt")
        archive = staging / archive_name
        with zipfile.ZipFile(archive, mode="w", compression=zipfile.ZIP_DEFLATED) as zipped:
            for file in sorted(distribution.rglob("*")):
                if file.is_file():
                    zipped.write(file, file.relative_to(staging).as_posix())
        checksum = staging / checksum_name
        checksum.write_text(f"{sha256(archive)}  {archive_name}\n", encoding="utf-8")
        archive.rename(args.out_dir / archive_name)
        checksum.rename(args.out_dir / checksum_name)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base-dir", type=Path, required=True, help="Extracted Windows v1.0 package")
    parser.add_argument("--client-bin", type=Path, required=True, help="Built Linux ARM64 Xiaozhi client")
    parser.add_argument("--installer-exe", type=Path, required=True, help="Built Windows x64 installer")
    parser.add_argument("--out-dir", type=Path, required=True, help="Output directory for ZIP and SHA-256")
    package(parser.parse_args())
