# Clova Xiaozhi Edition v1.2.1 Universal RC2

**Pre-release untuk Windows 10/11 x64.** Paket Tier 4 v1.2.1 sebelumnya tetap tersedia dan tidak berubah.

[Unduh ZIP](https://github.com/bapul-droid/clova-genius/releases/download/v1.2.1-rc2/Clova-Xiaozhi-v1.2.1-Windows-x64-Universal-RC2.zip) | [SHA-256](https://github.com/bapul-droid/clova-genius/releases/download/v1.2.1-rc2/Clova-Xiaozhi-v1.2.1-Windows-x64-Universal-RC2.zip.sha256) | [Panduan instalasi dan pemulihan](INSTALL.md) | [SSH Windows, Linux dan Termux](SSH.md) | [Panduan SSH mode USB](docs/SSH-GUIDE-ID.md) | [Tutorial Facebook](docs/TUTORIAL-FACEBOOK-ID.md) | [FAQ](FAQ.md) | [Changelog](CHANGELOG.md)

## Cakupan pengujian (jujur, jangan dilebihkan)

| Bagian | Status |
|---|---|
| Configure SSH Access: tambah, ganti dan cabut kunci lewat USB | Lulus pengujian fisik |
| Autentikasi SSH: koneksi key-only dan verifikasi sidik jari host key | Lulus pengujian fisik |
| Monitoring realtime dan percakapan Xiaozhi | Lulus pengujian fisik |
| Fresh Install dan Update Firmware | **Belum diuji ulang secara fisik pada Universal RC2.** Keduanya memakai baseline hasil pengujian sebelumnya dan lulus uji offline. |

Paket ini tetap berstatus **Pre-release**: jangan dipasang sebagai satu-satunya jalur pemulihan, dan simpan
backup unit Anda.

| Perangkat Anda | Pilihan dalam satu installer |
|---|---|
| Clova ON+ NL-S300KRL dengan firmware pabrik yang cocok | Fresh Install. Backup, ekstraksi komponen lokal dan pemeriksaan identitas berjalan otomatis. Tidak perlu instal v1.0 atau v1.1. Belum diuji ulang secara fisik pada RC2. |
| Clova Xiaozhi v1.1 atau v1.2 yang kompatibel | Update Firmware Tier 4. Pertahankan konfigurasi, aktivasi dan pairing. Belum diuji ulang secara fisik pada RC2. |
| Sudah memakai v1.2.1 | Tidak perlu mengulang instalasi. |
| Hanya ingin menambah, mengganti atau mencabut kunci SSH | Configure SSH Access lewat USB. Tanpa reflash dan tanpa mengubah Wi-Fi, aktivasi atau berkas lain. Sudah lulus pengujian fisik. |
| Perangkat atau firmware tidak dikenal | Berhenti. Jangan memaksa mode lain. |

Ekstrak ZIP ke folder baru. Aplikasi utama adalah ClovaXiaozhiInstaller.exe. Jangan campur paket lain. Simpan backup di folder lokal terpisah untuk setiap unit.
