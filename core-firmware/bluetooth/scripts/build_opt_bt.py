#!/usr/bin/env python3
import lzma
import os
import re
import shutil
import subprocess
import urllib.request
from pathlib import Path

BASE = Path(os.environ.get("CLOVA_BUILD_ROOT", "/path/to/clova-build"))
BT_BASE = BASE / "clova-bt-build"
DEBS_DIR = BT_BASE / "debs"
EXTRACT_DIR = BT_BASE / "extract"
STAGE_OPT = BT_BASE / "stage-bt" / "opt" / "bt"
MWW_LIB = BASE / "kws-build" / "stage-mww" / "opt" / "mww" / "lib"

MIRROR = "https://deb.debian.org/debian/"
PKG_IDX = BT_BASE / "bookworm-arm64-Packages.xz"

WANT_PKGS = [
    "bluez",
    "bluez-alsa-utils",
    "libasound2-plugin-bluez",
    "bluez-tools",
    "dbus-daemon",
    "dbus-bin",
    "libdbus-1-3",
    "libasound2",
    "libasound2-data",
    "libsbc1",
    "libglib2.0-0",
    "libbluetooth3",
    "libreadline8",
    "libtinfo6",
    "libudev1",
    "libexpat1",
    "libffi8",
    "libpcre2-8-0",
    "zlib1g",
    "libldacbt-abr2",
    "libldacbt-enc2",
    "libbsd0",
    "libmd0",
    "libsystemd0",
    "libapparmor1",
    "libaudit1",
    "libcap-ng0",
    "libselinux1",
    "libcap2",
    "libgcrypt20",
    "libgpg-error0",
    "liblz4-1",
    "liblzma5",
    "libzstd1",
    "libdw1",
    "libelf1",
    "libmount1",
    "libblkid1",
    "libbz2-1.0",
    "libmp3lame0",
    "libmpg123-0",
    "libopenaptx0",
    "libopus0",
    "libspandsp2",
    "libtiff6",
    "libjpeg62-turbo",
    "libdeflate0",
    "libjbig0",
    "liblerc4",
    "libwebp7",
]

print("Parsing Debian bookworm arm64 Packages.xz ...")
pkgs = {}
with lzma.open(PKG_IDX, "rt", encoding="utf-8", errors="ignore") as f:
    for block in f.read().strip().split("\n\n"):
        info = {}
        for line in block.splitlines():
            if ": " in line and not line.startswith(" "):
                k, v = line.split(": ", 1)
                info[k] = v
        if "Package" in info:
            pkgs[info["Package"]] = info

DEBS_DIR.mkdir(parents=True, exist_ok=True)
if EXTRACT_DIR.exists():
    shutil.rmtree(EXTRACT_DIR)
EXTRACT_DIR.mkdir(parents=True)

for name in WANT_PKGS:
    if name not in pkgs:
        print(f"  [SKIP] {name} not in main index")
        continue
    rel = pkgs[name]["Filename"]
    dest = DEBS_DIR / os.path.basename(rel)
    if not dest.exists():
        print(f"  [DL] {name} -> {dest.name}")
        urllib.request.urlretrieve(MIRROR + rel, dest)
    subprocess.run(["dpkg-deb", "-x", str(dest), str(EXTRACT_DIR)], check=True)

# Prepare stage-bt/opt/bt
if STAGE_OPT.exists():
    shutil.rmtree(STAGE_OPT)
for sub in ("bin", "libexec", "lib", "lib/alsa-lib", "etc/bluetooth", "etc/dbus-1", "share/alsa"):
    (STAGE_OPT / sub).mkdir(parents=True, exist_ok=True)

# Copy our static Go brcm-hci-attach
shutil.copy2(BT_BASE / "brcm-hci-attach", STAGE_OPT / "bin" / "brcm-hci-attach")
os.chmod(STAGE_OPT / "bin" / "brcm-hci-attach", 0o755)

# Locate target binaries from extracted debs
BIN_CANDIDATES = {
    "dbus-daemon": ["usr/bin/dbus-daemon"],
    "dbus-send": ["usr/bin/dbus-send"],
    "bluetoothd": ["usr/libexec/bluetooth/bluetoothd", "usr/lib/bluetooth/bluetoothd"],
    "bluetoothctl": ["usr/bin/bluetoothctl"],
    "hciconfig": ["usr/bin/hciconfig", "usr/sbin/hciconfig"],
    "bluealsa": ["usr/bin/bluealsa"],
    "bluealsa-aplay": ["usr/bin/bluealsa-aplay"],
    "bluealsa-cli": ["usr/bin/bluealsa-cli"],
    "bt-agent": ["usr/bin/bt-agent"],
}

copied_elfs = []
for bname, rels in BIN_CANDIDATES.items():
    src = None
    for r in rels:
        p = EXTRACT_DIR / r
        if p.exists():
            src = p
            break
    if not src:
        print(f"  [WARN] binary not found: {bname}")
        continue
    dst = STAGE_OPT / "libexec" / bname
    shutil.copy2(src, dst)
    os.chmod(dst, 0o755)
    copied_elfs.append(dst)
    print(f"  [BIN] {bname} ({dst.stat().st_size // 1024} KB)")

# Copy ALSA config & bluealsa ALSA plugin
alsa_share_src = EXTRACT_DIR / "usr" / "share" / "alsa"
if alsa_share_src.exists():
    shutil.copytree(alsa_share_src, STAGE_OPT / "share" / "alsa", dirs_exist_ok=True)
alsa_plugin_src = EXTRACT_DIR / "usr" / "lib" / "aarch64-linux-gnu" / "alsa-lib"
if alsa_plugin_src.exists():
    for so in alsa_plugin_src.glob("*.so*"):
        dst = STAGE_OPT / "lib" / "alsa-lib" / so.name
        shutil.copy2(so, dst)
        copied_elfs.append(dst)

# Resolve DT_NEEDED recursively
mww_libs = {p.name for p in MWW_LIB.iterdir()} if MWW_LIB.exists() else set()
lib_search_dirs = [
    EXTRACT_DIR / "lib" / "aarch64-linux-gnu",
    EXTRACT_DIR / "usr" / "lib" / "aarch64-linux-gnu",
]

def get_needed(elf_path: Path):
    out = subprocess.check_output(["readelf", "-d", str(elf_path)], text=True, stderr=subprocess.DEVNULL)
    return re.findall(r"\(NEEDED\)\s+Shared library:\s+\[([^\]]+)\]", out)

def find_lib(soname: str):
    for d in lib_search_dirs:
        p = d / soname
        if p.exists() or p.is_symlink():
            return p
    return None

queue = list(copied_elfs)
seen_libs = set()
missing = set()

while queue:
    cur = queue.pop(0)
    for soname in get_needed(cur):
        if soname in mww_libs or soname.startswith("ld-linux-aarch64"):
            continue
        if soname in seen_libs:
            continue
        found = find_lib(soname)
        if not found:
            missing.add(soname)
            continue
        seen_libs.add(soname)
        real_src = found.resolve()
        # Copy real file under exact soname (simplifies symlink clutter)
        dst = STAGE_OPT / "lib" / soname
        shutil.copy2(real_src, dst)
        queue.append(dst)

print(f"\nCopied {len(seen_libs)} shared libraries into /opt/bt/lib (reusing {len(mww_libs)} core libs from /opt/mww/lib).")
if missing:
    print("MISSING LIBS:", sorted(missing))
    raise SystemExit(1)

# Create wrapper scripts in /opt/bt/bin
for bname in BIN_CANDIDATES:
    if not (STAGE_OPT / "libexec" / bname).exists():
        continue
    wrapper = STAGE_OPT / "bin" / bname
    wrapper.write_text(
        "#!/bin/sh\n"
        "export DBUS_SYSTEM_BUS_ADDRESS=unix:path=/var/run/dbus/system_bus_socket\n"
        "export ALSA_CONFIG_PATH=\"${ALSA_CONFIG_PATH:-/opt/bt/share/alsa/alsa.conf}\"\n"
        "export ALSA_PLUGIN_DIR=/opt/bt/lib/alsa-lib\n"
        f"exec /opt/mww/lib/ld-linux-aarch64.so.1 --library-path /opt/bt/lib:/opt/mww/lib /opt/bt/libexec/{bname} \"$@\"\n"
    )
    os.chmod(wrapper, 0o755)

# Minimal standalone D-Bus system bus config (root-only, no systemd/polkit)
(STAGE_OPT / "etc" / "dbus-1" / "system.conf").write_text("""<!DOCTYPE busconfig PUBLIC "-//freedesktop//DTD D-Bus Bus Configuration 1.0//EN"
 "http://www.freedesktop.org/standards/dbus/1.0/busconfig.dtd">
<busconfig>
  <type>system</type>
  <listen>unix:path=/var/run/dbus/system_bus_socket</listen>
  <auth>EXTERNAL</auth>
  <policy context="default">
    <allow user="root"/>
    <allow send_destination="*" eavesdrop="true"/>
    <allow eavesdrop="true"/>
    <allow own="*"/>
  </policy>
</busconfig>
""")

# BlueZ main.conf for Clova ON+ speaker
(STAGE_OPT / "etc" / "bluetooth" / "main.conf").write_text("""[General]
Name = Clova ON+
Class = 0x200414
DiscoverableTimeout = 180
PairableTimeout = 180
JustWorksRepairing = always
FastConnectable = true
Experimental = false

[Policy]
AutoEnable = true
ReconnectAttempts = 3
ReconnectIntervals = 1, 2, 4
""")

# Report total size
total_bytes = sum(p.stat().st_size for p in STAGE_OPT.rglob("*") if p.is_file())
print(f"\nSUCCESS! Total staged /opt/bt size: {total_bytes / (1024*1024):.2f} MiB")
for sub in ("bin", "libexec", "lib", "share", "etc"):
    sub_b = sum(p.stat().st_size for p in (STAGE_OPT / sub).rglob("*") if p.is_file())
    print(f"  /opt/bt/{sub}: {sub_b / (1024*1024):.2f} MiB")
