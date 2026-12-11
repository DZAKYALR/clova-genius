# Panduan Build: Clova Xiaozhi Edition v1.0 & Windows 64-bit Installer

Dokumen ini menjelaskan cara membangun seluruh artefak dari source code secara reproducibel.

## Struktur 3 Pilar Repository

- `core-firmware/` — Firmware publik **Clova Xiaozhi Edition v1.0** (Go client, Bluetooth A2DP + LADSPA EQ, microWakeWord Alexa, skrip init/LED, dan builder rootfs/initrd).
- `optional-integrations/` — Modul integrasi opsional (seperti `genius-v3/`) yang dipisahkan sepenuhnya dari firmware publik.
- `windows-installer/` — Source code installer native Windows 10/11 64-bit GUI (`.exe`) berbasis Go murni + Win32 + WinUSB + SSH native.

## 1. Build Binary Client (`clova-xiaozhi-v2`, Linux ARM64)

```bash
cd core-firmware/client
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o /tmp/clova-xiaozhi-v2 .
```

## 2. Build LADSPA Bluetooth EQ Plugin (Opsional bila memodifikasi `clova_bt_eq.c`)

Preset EQ terkunci pada `core-firmware/bluetooth/config/alsa-bt-eq.conf`:
- Low-Shelf 125 Hz: `+9.5 dB`
- Kick-Punch 80 Hz: `+3.8 dB`
- Treble 7.5 kHz: `+1.8 dB`
- Makeup Gain: `+3.0 dB`

```bash
aarch64-buildroot-linux-gnu-gcc -O2 -shared -fPIC \
  core-firmware/bluetooth/src/clova_bt_eq.c -lm -o clova_bt_eq.so
```

## 3. Build Public Firmware Rootfs (`clova-xiaozhi-v1.0-rootfs.tar.gz`)

Builder melakukan filter DLP otomatis agar tidak ada kredensial Wi-Fi, aktivasi Xiaozhi, kunci SSH, maupun domain privat yang masuk ke image publik:

```bash
python3 core-firmware/builder/build_public_rootfs.py \
  --base-rootfs /path/to/base-stock49-mww-rootfs.tar.gz \
  --client-bin /tmp/clova-xiaozhi-v2 \
  --repo-core ./core-firmware \
  --stage-bt /path/to/stage-bt/opt/bt \
  --stage-ssh /path/to/stage-ssh/opt/ssh \
  --sounds-dir /path/to/sounds-tenclass \
  --output release/firmware/clova-xiaozhi-v1.0-rootfs.tar.gz
```

## 4. Build Windows-Native RNDIS RAM-Boot Initrd (`initrd-clova-installer.cpio.gz`)

```bash
python3 core-firmware/builder/build_windows_rndis_initrd.py \
  --base-initrd /path/to/base-initrd.cpio.gz \
  --rndis-ko /path/to/6.12.32-current-meson64/usb_f_rndis.ko \
  --output release/firmware/initrd-clova-installer.cpio.gz
```

## 5. Build Native Windows 10/11 64-bit GUI Installer (`ClovaXiaozhiInstaller.exe`)

Dapat dijalankan langsung dari Linux (cross-compile) maupun Windows (dengan Go 1.23+ dan Python 3):

```bash
cd windows-installer
./scripts/build_windows.sh /path/to/release/ClovaXiaozhiInstaller.exe
```

Langkah internal skrip:
1. Menghasilkan `cmd/installer/rsrc_windows_amd64.syso` (manifest UAC `requireAdministrator` + ComCtl32 v6 + DPI `PerMonitorV2`).
2. Menjalankan unit test Go (`go test -v ./...`).
3. Menjalankan analisis statis target Windows (`GOOS=windows GOARCH=amd64 go vet ./...`).
4. Kompilasi binary native Windows PE64 GUI (`CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-H=windowsgui -s -w"`).

## 6. Struktur Folder Distribusi Portable Windows

```text
Clova-Xiaozhi-v1.0-Windows-x64/
├── ClovaXiaozhiInstaller.exe
├── README-WINDOWS.txt
├── drivers/
│   └── zadig-2.9.exe
└── firmware/
    ├── SHA256SUMS.txt
    ├── clova-128m-final.dtb
    ├── vmlinuz-6.12.32-current-meson64
    ├── initrd-clova-installer.cpio.gz
    └── clova-xiaozhi-v1.0-rootfs.tar.gz
```

## 7. Paket Startup Audio RC v1.1

Gunakan folder distribusi Windows v1.0 asli sebagai dasar dan bangun kedua
biner dari branch RC. Skrip packaging memverifikasi empat berkas firmware
referensi, mengganti biner Xiaozhi di rootfs, dan menghitung ulang SHA-256 paket.

```bash
python3 windows-installer/scripts/package_startup_audio.py \
  --base-dir /path/to/Clova-Xiaozhi-v1.0-Windows-x64 \
  --client-bin /tmp/clova-xiaozhi-v2 \
  --installer-exe /path/to/ClovaXiaozhiInstaller.exe \
  --out-dir dist
```

Untuk perangkat dengan v1.0 stabil, mulai dari **Test RAM Boot Only** lalu
gunakan **Update Firmware**. Simpan checkpoint perangkat secara privat.
