# Panduan Build: Clova Xiaozhi Edition v1.1 & Windows 64-bit Installer

Dokumen ini menjelaskan cara membangun seluruh artefak dari source code secara reproducibel.

## Struktur 3 Pilar Repository

- `core-firmware/` — Firmware publik **Clova Xiaozhi Edition v1.1** (Go client, Bluetooth A2DP + LADSPA EQ, microWakeWord Alexa/Jarvis, manager Wi-Fi + captive portal, skrip init/LED, dan builder rootfs/initrd).
- `optional-integrations/` — Modul integrasi opsional (seperti `genius-v3/`) yang dipisahkan sepenuhnya dari firmware publik.
- `windows-installer/` — Source code installer native Windows 10/11 64-bit GUI (`.exe`) berbasis Go murni + Win32 + WinUSB + SSH native.

## 1. Build Binary Client (`clova-xiaozhi-v2`, Linux ARM64)

```bash
cd core-firmware/client
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -buildvcs=false -ldflags="-s -w" -o /tmp/clova-xiaozhi-v2 .
```

Bangun **di dalam** `core-firmware/client` (jangan `-trimpath`, jangan build dari
direktori lain): binary hasilnya memuat path source, jadi resep inilah yang
mereproduksi hash rilis. Contoh bukti — resep di atas, dijalankan pada source yang
sama, menghasilkan klien rilis `29e81dc4…` (RC 2026-12-13) dan, pada source
sebelumnya, klien beku `b4a6797b…` yang berjalan di Clova #1.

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

## 3. Build Public Firmware Rootfs (`clova-xiaozhi-<versi>-rootfs.tar.gz`)

Builder melakukan filter DLP otomatis agar tidak ada kredensial Wi-Fi, aktivasi Xiaozhi, kunci SSH, maupun domain privat yang masuk ke image publik:

```bash
python3 core-firmware/builder/build_public_rootfs.py \
  --base-rootfs /path/to/base-stock49-mww-rootfs.tar.gz \
  --client-bin /tmp/clova-xiaozhi-v2 \
  --repo-core ./core-firmware \
  --stage-bt /path/to/stage-bt/opt/bt \
  --stage-ssh /path/to/stage-ssh/opt/ssh \
  --sounds-dir /path/to/sounds-tenclass \
  --mww-model-dir /path/to/mww-models \
  --version 1.1.0 \
  --output release/firmware/clova-xiaozhi-v1.1-rootfs.tar.gz
```

`--mww-model-dir` harus berisi `alexa.json`, `alexa.tflite`, `jarvis.json`, dan
`jarvis.tflite`. Keempatnya **dikirim eksplisit** dan salinan dari base rootfs
dibuang, sehingga image selalu membawa manifest kata pemicu yang sudah
dikalibrasi (`jarvis.json` → `probability_cutoff` 0.9). Tanpa ini, perangkat yang
di-flash ulang akan memakai cutoff apa pun yang kebetulan ada di base.

Rootfs v1.1 yang dirilis: 74 981 862 B, SHA256
`83b6e6e8544bc280ef66e0342bcb13c64073e9574d04f1d046842fa934bfdbe1`. Bandingkan
selalu dengan nilai ini setelah membangun ulang.

Untuk Wi-Fi provisioning, tambahkan `--wifi-bin`, `--wifi-firewall-bin`, dan
`--wifi-voice-dir` (folder berisi 16 prompt `start`, `retry`, `testing`, `saved`,
`timeout`, `cancel`, dan `0`–`9`, semuanya **48 kHz stereo S16_LE**).

Guard keluaran dapat diuji tanpa membangun apa pun:

```bash
python3 core-firmware/builder/build_public_rootfs.py --self-test
```

Yang diperiksa: cutoff Jarvis harus 0.9 (0.97/0.95/0.85 ditolak), manifest yang
tidak terbaca ditolak, entri wajib yang hilang ditolak, preset EQ Bluetooth harus
utuh, dan format prompt Wi-Fi harus benar. Build dengan input yang sama
menghasilkan byte yang sama, jadi hash di `SHA256SUMS.txt` dapat direproduksi.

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
1. Menghasilkan `cmd/installer/rsrc_windows_amd64.syso` (manifest UAC `requireAdministrator` + ComCtl32 v6 + DPI `PerMonitorV2`). Deskripsi manifest dibaca dari `internal/edition/edition.go`, jadi versi tidak bisa tertinggal.
2. Menjalankan unit test Go (`go test -v ./...`).
3. Menjalankan analisis statis target Windows (`GOOS=windows GOARCH=amd64 go vet ./...`).
4. Kompilasi binary native Windows PE64 GUI (`CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags="-H=windowsgui -s -w"`).

Versi produk ada di satu tempat: `windows-installer/internal/edition/edition.go`
(`Version` dan `Name`). GUI, log, metadata backup, dan manifest memakai nilai itu.

## 6. Struktur Folder Distribusi Portable Windows

```text
Clova-Xiaozhi-v1.1-Windows-x64/
├── ClovaXiaozhiInstaller.exe
├── README-WINDOWS.txt
├── LICENSES.txt
├── drivers/
│   └── zadig-2.9.exe
└── firmware/
    ├── SHA256SUMS.txt
    ├── clova-128m-final.dtb
    ├── vmlinuz-6.12.32-current-meson64
    ├── initrd-clova-installer.cpio.gz
    └── clova-xiaozhi-v1.1-rootfs.tar.gz
```

Installer menemukan rootfs lewat pola `clova-xiaozhi-*-rootfs.tar.gz`, bukan nama
yang di-hardcode, sehingga versi berikutnya tidak perlu mengubah kode. Tepat satu
file rootfs harus ada di `firmware/`; nol atau dua file membuat proses berhenti
sebelum menulis apa pun ke NAND.

## 7. Audit Paket Sebelum Rilis

Setelah paket dirakit (dan di-zip), jalankan:

```bash
python3 windows-installer/scripts/audit_release_package.py \
  /path/to/Clova-Xiaozhi-v1.1-Windows-x64.zip
```

Skrip ini membuktikan ulang setiap klaim di release notes dari byte yang benar-benar
ada di paket, bukan dari ingatan:

- susunan berkas tepat (tidak ada berkas nyasar atau hilang);
- installer benar-benar PE64, menuliskan v1.1 dan tidak pernah v1.0, mencari
  rootfs lewat pola, dan hash-nya persis build yang memisahkan sesi RAM sehat dari
  temuan ECC NAND, menemukan laporan audit di dalam akar folder backup,
  membandingkan kerusakan tanpa ikut tersandung tata letak UBIFS, dan menambatkan
  backup ke unit ini lewat partisi identitas `mtd2`/`nv_ro` yang dapat
  direproduksi — bukan dump bootloader `mtd0` yang area environment-nya kadang
  terbaca `0xFF`
  (SHA256 `464a8a5aff3c891312e6ec01083ebbc0189c2e7a443c62676ab68f040c7f578a`).
  Lima pemeriksaan berdiri sendiri: hash binary, string yang hanya ada di build
  yang diperbaiki (`RAM/USB siap`, `Temuan ECC ini berasal dari isi NAND`, dan
  tidak adanya `RAM Boot Only gagal`), petunjuk penyediaan pembanding ECC
  (`Folder Backup / Restore`, `Backup Only`, `nand-audit.txt`), penegasan
  bahwa yang dibandingkan hanya bukti kerusakan
  (`Yang dibandingkan hanya bukti kerusakan blok`), dan penegasan bahwa penanda
  identitas perangkat memakai `/dev/mtd2ro` serta tidak lagi memakai kalimat lama
  `dump mtd0 di manifest tidak cocok dengan bootloader perangkat ini` — sehingga
  installer lama yang melaporkan sesi RAM sehat sebagai gagal, yang memblokir
  setiap operasi tulis tanpa jalan keluar, yang menolak backup sah hanya karena
  konfigurasi sudah ditulis, atau yang menyebut backup terverifikasi dari
  perangkat itu sendiri sebagai milik perangkat lain, tidak bisa terkirim lagi;
- `SHA256SUMS.txt` cocok dengan isi firmware yang dikirim;
- boot chain (`dtb`, `vmlinuz`, `initrd`) identik dengan v1.0 yang sudah teruji;
- keempat model kata pemicu hash-nya persis sama dengan yang terbukti bekerja di
  Clova #1, dan kedua manifest memakai cutoff 0.9;
- yang dikirim adalah engine biasa, bukan build kalibrasi bertelemetri;
- **manager Wi-Fi** yang dikirim adalah build yang bisa menyimpan kata pemicu
  bawaan (SHA256 `621996736161df6762690ece1b92fdfe3fd6ace93b482709df0c2edfa40660a9`,
  binary yang berjalan di Clova #1), sehingga image lama yang menolak penyimpanan
  Alexa tidak bisa terkirim lagi;
- tidak ada data pribadi (Wi-Fi, aktivasi, kunci SSH, pairing BT, identitas);
- 16 prompt Wi-Fi semuanya 48 kHz stereo 16-bit PCM;
- tidak ada anggota tar duplikat.

Keluar dengan kode bukan-nol bila ada satu pemeriksaan yang gagal. Skrip ini sudah
diuji dengan sengaja merusak paket (cutoff dikembalikan ke 0.97, installer diberi
label v1.0, satu berkas pribadi diselipkan, manager Wi-Fi versi lama dipasang
kembali, installer lama yang melaporkan sesi RAM sehat sebagai gagal dipasang
kembali, installer yang memblokir setiap operasi tulis tanpa jalan keluar dipasang
kembali, installer yang menolak backup sah setelah konfigurasi ditulis dipasang
kembali, dan installer yang menambatkan identitas ke dump `mtd0` dipasang kembali)
dan kedelapannya tertangkap.
