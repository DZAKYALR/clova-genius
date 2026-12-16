# Changelog
## Universal RC1 - 16 Desember 2026 - internal

- Fresh Install langsung dari firmware asli yang kompatibel, backup penuh otomatis dan pemilihan berkas berdasarkan SHA-256.
- Validasi identitas mtd2 dan ECC sebelum menulis. Sistem baru disiapkan terpisah dan diperiksa sebelum pergantian.
- Update Tier 4 v1.1 dan v1.2 tetap tersedia. Tambahan panduan SSH dan validasi satu public key Ed25519.
- Uji Windows dan WSL2 offline. Boot, Wi-Fi, audio, SSH serta recovery fisik menunggu verifikasi.


## v1.2.1 - 16 Desember 2026 - Prarilis Tier 4

- Dewi membacakan kode aktivasi saat diperlukan. Tekan O untuk mengulang tanpa reboot.
- Installer menyediakan Salin Kode dan Buka xiaozhi.me jika akses LAN dan SSH tersedia. Diagnostik USB, batas waktu dan pemilihan unit di LAN diperjelas.
- Update Firmware memakai checkpoint lokal dan memeriksa SHA-256 klien sebelum mengganti dua berkas. Bootloader, konfigurasi dan komponen vendor tetap di perangkat.
- Fresh Install diblokir. Test RAM Boot Only menjadi pilihan awal. Paket ini tidak mendukung firmware pabrik.
- Uji offline pada dua basis mencakup rekonstruksi, penolakan data rusak, simulasi penggantian dan rollback. Belum ada uji Windows ke NAND untuk paket publik ini.
