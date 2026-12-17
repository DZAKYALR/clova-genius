# Clova Xiaozhi Edition v1.2.1 Universal RC6

[Unduh RC6 dan checksum](https://github.com/bapul-droid/clova-genius/releases/tag/v1.2.1-universal-rc6) | [Halaman proyek](https://bapul-droid.github.io/clova-genius/)

**Windows 10/11 x64 | Universal RC6 LAB | kandidat rilis**

Satu installer untuk unit pabrik dan pengguna Xiaozhi. Periksa SHA256 ZIP sebelum ekstraksi. Simpan backup asli milik unit Anda di tempat terpisah.

[Panduan instalasi dan pemulihan](INSTALL.md) | [SSH Windows, Linux dan Termux](SSH.md) | [Panduan SSH mode USB](docs/SSH-GUIDE-ID.md) | [Tutorial Facebook](docs/TUTORIAL-FACEBOOK-ID.md) | [FAQ](FAQ.md) | [Changelog](CHANGELOG.md)

## Cakupan pengujian

Tiga hasil SSH dan monitoring di bawah berasal dari pengujian versi sebelumnya.

| Bagian | Status |
|---|---|
| Configure SSH Access: tambah, ganti dan cabut kunci lewat USB | Lulus pengujian fisik |
| Autentikasi SSH: koneksi key-only dan verifikasi sidik jari host key | Lulus pengujian fisik |
| Monitoring realtime dan percakapan Xiaozhi | Lulus pengujian fisik |
| Fresh Install RC6 | Lulus pada satu unit split-usr (1.1939.33). Tester mengonfirmasi boot ulang, Wi-Fi, aktivasi, percakapan dan Bluetooth. |
| Regresi offline | Perakitan berhasil pada 1.2019.62, 1.2040.70 dan backup asli 1.1939.33. |
| Update Tier 4 dan Restore Original | Belum diuji fisik pada RC6. |

Paket ini berstatus **kandidat uji**: jangan dipasang sebagai satu-satunya jalur pemulihan, dan simpan
backup unit Anda.

| Perangkat Anda | Pilihan dalam satu installer |
|---|---|
| Clova ON+ NL-S300KRL dengan firmware pabrik yang cocok | Fresh Install. Backup penuh, validasi identitas, perakitan lokal, wipe-first selektif dan ekstraksi langsung berjalan otomatis. Tidak perlu instal v1.0 atau v1.1. |
| Clova Xiaozhi v1.1 atau v1.2 yang kompatibel | Update Firmware Tier 4. Pertahankan konfigurasi, aktivasi dan pairing. |
| Sudah memakai v1.2.1 | Tidak perlu mengulang instalasi. |
| Hanya ingin menambah, mengganti atau mencabut kunci SSH | Configure SSH Access lewat USB. Tanpa reflash dan tanpa mengubah Wi-Fi, aktivasi atau berkas lain. Sudah lulus pengujian fisik. |
| Model berbeda atau pemeriksaan gagal | Hentikan proses dan simpan log yang sudah disamarkan. |

Ekstrak ZIP ke folder baru. Aplikasi utama adalah ClovaXiaozhiInstaller.exe. Jangan campur paket lain. Simpan backup di folder lokal terpisah untuk setiap unit.
