# Changelog

## v1.2.1 - 16 Desember 2026 - Prarilis Tier 4

- Dewi membacakan kode aktivasi saat diperlukan. Tekan O untuk mengulang tanpa reboot.
- Installer menyediakan Salin Kode dan Buka xiaozhi.me jika akses LAN dan SSH tersedia. Diagnostik USB, batas waktu dan pemilihan unit di LAN diperjelas.
- Update Firmware memakai checkpoint lokal dan memeriksa SHA-256 klien sebelum mengganti dua berkas. Bootloader, konfigurasi dan komponen vendor tetap di perangkat.
- Fresh Install diblokir. Test RAM Boot Only menjadi pilihan awal. Paket ini tidak mendukung firmware pabrik.
- Uji offline pada dua basis mencakup rekonstruksi, penolakan data rusak, simulasi penggantian dan rollback. Belum ada uji Windows ke NAND untuk paket publik ini.
