# Clova Xiaozhi Edition v1.2.1

**Tier 4 | Prarilis Windows 10/11 x64 | Pembaruan saja**

Paket untuk LINE Clova ON+ NL-S300KRL yang sudah memakai klien Xiaozhi v1.1 atau v1.2 yang kompatibel. Untuk firmware pabrik, berhenti di sini. Fresh Install tidak tersedia.

[Unduh ZIP](https://github.com/bapul-droid/clova-genius/releases/download/v1.2.1/Clova-Xiaozhi-v1.2.1-Windows-x64-tier4.zip) | [SHA-256](https://github.com/bapul-droid/clova-genius/releases/download/v1.2.1/Clova-Xiaozhi-v1.2.1-Windows-x64-tier4.zip.sha256) | [Panduan instalasi](INSTALL.md) | [FAQ](FAQ.md) | [Changelog](CHANGELOG.md)

## Apa yang berubah

Dewi membacakan kode aktivasi jika diperlukan. Tekan O untuk mendengarkan ulang. Installer memberi panduan saat USB gagal terdeteksi dan dapat menampilkan kode jika LAN serta SSH tersedia.

Tier 4 menggunakan audio startup dan komponen sistem dari unit sendiri. Installer memverifikasi checkpoint dan hasil rekonstruksi sebelum mengganti klien serta metadata versi. Pengaturan Wi-Fi, pairing Bluetooth dan aktivasi yang sudah tersimpan dipertahankan.

## Sebelum memulai

1. Cocokkan checksum ZIP dan ekstrak ke folder baru. Gunakan paket ZIP di Assets. Arsip Source code tidak berisi aplikasi siap pakai.
2. Ikuti [panduan](INSTALL.md) untuk Test RAM Boot Only dan Backup Original Saja sebelum Update Firmware.
3. Jangan lanjut jika model, checksum, ECC atau basis klien bermasalah. Jangan membagikan folder backup.

Uji offline lulus untuk kedua basis. Alur penuh Windows ke NAND pada paket publik ini belum diuji di perangkat fisik.

## Membangun installer dari tag ini

Snapshot sumber installer berdiri sendiri. Gunakan Linux, Go 1.23.6 atau lebih baru, Python 3 dan compiler silang ARM64 glibc statis. Set ARM64_GCC ke lokasi aarch64-buildroot-linux-gnu-gcc, lalu jalankan dari akar snapshot.

~~~bash
bash windows-installer/scripts/build_windows.sh "$PWD/ClovaXiaozhiInstaller.exe"
~~~

Build ini hanya menghasilkan EXE. Paket unduhan juga menyediakan aset RAM Boot dan delta. Untuk uji integrasi offline opsional, arahkan CLOVA_FIXTURES ke folder lokal dengan salinan binary v11 dan v12, client-v1.2.1.delta dan clova-release. Jangan commit input milik perangkat.
