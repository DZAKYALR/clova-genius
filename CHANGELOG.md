# Changelog
## Universal RC2 - 16 Desember 2026 - pre-release

- Mode baru **Configure SSH Access**: daftarkan, ganti atau cabut satu public key Ed25519 lewat USB RAM tanpa reflash. Hanya `authorized_keys` dan flag `enable_ssh` yang ditulis; Wi-Fi, aktivasi Xiaozhi dan berkas lain tidak diubah.
- Tanpa password root dan tanpa kunci privat di installer. Unit pabrik yang belum memakai sistem Xiaozhi ditolak, jalur tulis dijaga terhadap symlink, dan kegagalan di tengah proses mengembalikan keadaan sebelumnya.
- Dialog sukses menampilkan sidik jari host key perangkat (SHA256) untuk dicocokkan saat koneksi pertama. Tidak ada reboot otomatis pada mode ini.
- Kunci yang sudah terdaftar tetap bertahan setelah Update Firmware, diuji offline lewat simulasi sistem berkas.
- Dokumen baru: `docs/SSH-GUIDE-ID.md` dan `docs/TUTORIAL-FACEBOOK-ID.md`.
- **Hasil pengujian fisik:** Configure SSH Access, autentikasi SSH (koneksi key-only dan verifikasi sidik jari host key), monitoring realtime serta percakapan Xiaozhi lulus.
- **Belum diuji ulang secara fisik pada RC2:** Fresh Install dan Update Firmware. Keduanya memakai baseline pengujian sebelumnya dan lulus uji offline. Perlakukan keduanya sebagai belum terverifikasi untuk paket ini.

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
