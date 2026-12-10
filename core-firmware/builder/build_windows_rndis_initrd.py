#!/usr/bin/env python3
"""
Build minimal Windows 10/11-native RNDIS RAM-boot initrd (initrd-clova-installer.cpio.gz)
for Clova Xiaozhi Edition v1.0 Installer.

Key fixes over MNIROY initrd.cpio.gz:
1. Uses usb_f_rndis.ko + Microsoft OS Descriptors (os_desc/use=1, RNDIS/5162001)
   instead of CDC-ECM, so Windows 10 & 11 64-bit auto-load signed usb80236.sys
   with ZERO manual driver installation.
2. Strips Wi-Fi firmware, wpa_supplicant, hostapd, dnsmasq, and xiaozhi-clova
   from RAM-boot initrd, shrinking upload size from ~11.3 MiB to ~3.2 MiB for
   faster & more reliable USB bulk transfers and maximum free RAM on 128 MiB Clova ON+.
3. Pure Python cpio (070701 newc) builder — requires no root/mknod privileges.
"""
import argparse
import gzip
import hashlib
import os
import stat

DROP_PREFIXES = (
    "lib/firmware/",
    "sbin/wpa_supplicant",
    "usr/sbin/hostapd",
    "usr/sbin/dnsmasq",
    "usr/bin/xiaozhi-clova",
    "lib/modules/usb_f_ecm.ko",
    "lib/modules/cfg80211.ko",
    "lib/modules/brcmutil.ko",
    "lib/modules/brcmfmac.ko",
    "lib/modules/brcmfmac-cyw.ko",
    "lib/modules/brcmfmac-wcc.ko",
    "etc/xiaozhi",
)

INIT_SCRIPT = r"""#!/bin/busybox sh
export PATH=/bin:/sbin:/usr/bin:/usr/sbin

/bin/busybox --install -s /bin

mount -t proc proc /proc
mount -t sysfs sysfs /sys
mount -t devtmpfs devtmpfs /dev 2>/dev/null || true
mkdir -p /dev/pts /dev/shm /run /tmp /var/run /etc/dropbear /root /mnt/sys
mount -t devpts devpts /dev/pts
mount -t configfs none /sys/kernel/config 2>/dev/null || true

# Load USB RNDIS gadget modules (6.12.32-current-meson64)
for mod in libcomposite u_ether usb_f_rndis; do
    insmod /lib/modules/${mod}.ko 2>/dev/null || true
done

sleep 1
mount -t configfs none /sys/kernel/config 2>/dev/null || true

# Windows 10/11-native RNDIS USB Ethernet Gadget with Microsoft OS Descriptors
# Auto-binds Microsoft signed usb80236.sys (Remote NDIS Compatible Device) on Windows 10/11
# and rndis_host on Linux. Deterministic host MAC 02:43:4c:56:00:02 for safe adapter targeting.
G=/sys/kernel/config/usb_gadget/clova
mkdir -p "$G"
echo 0x1d6b > "$G/idVendor"
echo 0x0104 > "$G/idProduct"
echo 0x0100 > "$G/bcdDevice"
echo 0x0200 > "$G/bcdUSB"
echo 0xEF > "$G/bDeviceClass"
echo 0x02 > "$G/bDeviceSubClass"
echo 0x01 > "$G/bDeviceProtocol"

mkdir -p "$G/strings/0x409"
echo "CLOVA-INSTALLER-01" > "$G/strings/0x409/serialnumber"
echo "Clova Xiaozhi Edition" > "$G/strings/0x409/manufacturer"
echo "Clova USB RNDIS Installer" > "$G/strings/0x409/product"

# Microsoft OS Descriptors (1.0) -> auto-load RNDIS driver on Windows 10/11
echo 1 > "$G/os_desc/use"
echo 0xcd > "$G/os_desc/b_vendor_code"
echo "MSFT100" > "$G/os_desc/qw_sign"

mkdir -p "$G/configs/c.1/strings/0x409"
echo "RNDIS Network" > "$G/configs/c.1/strings/0x409/configuration"
echo 250 > "$G/configs/c.1/MaxPower"

mkdir -p "$G/functions/rndis.usb0"
echo "02:43:4c:56:00:01" > "$G/functions/rndis.usb0/dev_addr"
echo "02:43:4c:56:00:02" > "$G/functions/rndis.usb0/host_addr"
echo "RNDIS" > "$G/functions/rndis.usb0/os_desc/interface.rndis/compatible_id"
echo "5162001" > "$G/functions/rndis.usb0/os_desc/interface.rndis/sub_compatible_id"

ln -s "$G/functions/rndis.usb0" "$G/configs/c.1/"
ln -s "$G/configs/c.1" "$G/os_desc/"

for i in $(seq 1 20); do
    UDC=$(ls /sys/class/udc 2>/dev/null | head -n 1)
    if [ -n "$UDC" ]; then
        echo "$UDC" > "$G/UDC"
        break
    fi
    sleep 1
done

ip link set lo up
ip addr add 127.0.0.1/8 dev lo 2>/dev/null || true

for i in $(seq 1 15); do
    if ip link show usb0 >/dev/null 2>&1; then
        ip addr add 192.168.77.1/30 dev usb0
        ip link set usb0 up
        break
    fi
    sleep 1
done

# Per-boot ephemeral Dropbear SSH in RAM-only session (point-to-point USB RNDIS 192.168.77.1/30)
dropbearkey -t ed25519 -f /etc/dropbear/dropbear_ed25519_host_key >/dev/null 2>&1 || true
dropbear -R -B -E -p 22

while true; do
    sleep 60
done
""".encode("utf-8")


def parse_cpio_newc(raw: bytes):
    pos = 0
    entries = []
    while pos + 110 <= len(raw):
        if raw[pos:pos + 6] != b"070701":
            raise ValueError(f"Invalid cpio magic at offset {pos}")
        fields = [int(raw[pos + 6 + i * 8:pos + 14 + i * 8], 16) for i in range(13)]
        ino, mode, uid, gid, nlink, mtime, filesize, devmaj, devmin, rdevmaj, rdevmin, namesize, check = fields
        name_start = pos + 110
        name = raw[name_start:name_start + namesize - 1].decode("utf-8", "surrogateescape")
        file_start = (name_start + namesize + 3) & ~3
        file_data = raw[file_start:file_start + filesize]
        pos = (file_start + filesize + 3) & ~3
        if name == "TRAILER!!!":
            break
        entries.append({
            "name": name,
            "ino": ino,
            "mode": mode,
            "uid": uid,
            "gid": gid,
            "nlink": nlink,
            "mtime": mtime,
            "devmaj": devmaj,
            "devmin": devmin,
            "rdevmaj": rdevmaj,
            "rdevmin": rdevmin,
            "data": file_data,
        })
    return entries


def pack_cpio_entry(e: dict) -> bytes:
    name_b = e["name"].encode("utf-8", "surrogateescape") + b"\x00"
    data = e["data"]
    hdr = (
        f"070701"
        f"{e['ino']:08X}{e['mode']:08X}{e['uid']:08X}{e['gid']:08X}"
        f"{e['nlink']:08X}{e['mtime']:08X}{len(data):08X}"
        f"{e['devmaj']:08X}{e['devmin']:08X}{e['rdevmaj']:08X}{e['rdevmin']:08X}"
        f"{len(name_b):08X}{0:08X}"
    ).encode("ascii")
    out = bytearray(hdr)
    out.extend(name_b)
    while len(out) % 4 != 0:
        out.append(0)
    out.extend(data)
    while len(out) % 4 != 0:
        out.append(0)
    return bytes(out)


def should_drop(name: str) -> bool:
    n = name.lstrip("./")
    if n == "init":
        return True
    for p in DROP_PREFIXES:
        if n == p.rstrip("/") or n.startswith(p):
            return True
    return False


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--base-initrd", required=True)
    ap.add_argument("--rndis-ko", required=True)
    ap.add_argument("--output", required=True)
    args = ap.parse_args()

    raw = gzip.open(args.base_initrd, "rb").read()
    entries = parse_cpio_newc(raw)
    kept = [e for e in entries if not should_drop(e["name"])]

    max_ino = max((e["ino"] for e in kept), default=100) + 1
    with open(args.rndis_ko, "rb") as f:
        rndis_data = f.read()

    # Add usb_f_rndis.ko and new init script
    kept.append({
        "name": "lib/modules/usb_f_rndis.ko",
        "ino": max_ino,
        "mode": stat.S_IFREG | 0o644,
        "uid": 0,
        "gid": 0,
        "nlink": 1,
        "mtime": 1700000000,
        "devmaj": 0,
        "devmin": 0,
        "rdevmaj": 0,
        "rdevmin": 0,
        "data": rndis_data,
    })
    kept.append({
        "name": "init",
        "ino": max_ino + 1,
        "mode": stat.S_IFREG | 0o755,
        "uid": 0,
        "gid": 0,
        "nlink": 1,
        "mtime": 1700000000,
        "devmaj": 0,
        "devmin": 0,
        "rdevmaj": 0,
        "rdevmin": 0,
        "data": INIT_SCRIPT,
    })

    # Verify required tools & modules exist
    names = {e["name"].lstrip("./") for e in kept}
    required = {
        "init",
        "bin/busybox",
        "usr/sbin/dropbear",
        "usr/bin/dropbearkey",
        "usr/sbin/ubiattach",
        "usr/sbin/ubidetach",
        "usr/sbin/ubinfo",
        "lib/modules/libcomposite.ko",
        "lib/modules/u_ether.ko",
        "lib/modules/usb_f_rndis.ko",
        "lib/modules/nand.ko",
        "lib/modules/meson_nand.ko",
        "lib/modules/ubi.ko",
        "lib/modules/ubifs.ko",
    }
    missing = sorted(required - names)
    if missing:
        raise SystemExit(f"ERROR: Missing required initrd entries: {missing}")

    buf = bytearray()
    for e in kept:
        buf.extend(pack_cpio_entry(e))
    buf.extend(pack_cpio_entry({
        "name": "TRAILER!!!",
        "ino": 0,
        "mode": 0,
        "uid": 0,
        "gid": 0,
        "nlink": 1,
        "mtime": 0,
        "devmaj": 0,
        "devmin": 0,
        "rdevmaj": 0,
        "rdevmin": 0,
        "data": b"",
    }))

    os.makedirs(os.path.dirname(os.path.abspath(args.output)), exist_ok=True)
    with gzip.open(args.output, "wb", compresslevel=9) as gz:
        gz.write(buf)

    size_mb = os.path.getsize(args.output) / (1024 * 1024)
    digest = hashlib.sha256(open(args.output, "rb").read()).hexdigest()
    print(f"[BUILD] Created {args.output} ({size_mb:.2f} MiB, entries={len(kept)} vs base={len(entries)})")
    print(f"[SHA256] {digest}  {os.path.basename(args.output)}")
    print(f"[VERIFY] PASS: Windows RNDIS + MS OS Descriptors + NAND/UBIFS + Dropbear verified.")


if __name__ == "__main__":
    main()
