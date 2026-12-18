# Panduan Universal RC7.1 LAB

Prarilis untuk Windows 10/11 x64 dan LINE Clova ON+ NL-S300KRL. Rilis stabil tetap v1.2. Jika perangkat sudah bekerja, tidak perlu memasang ulang hanya untuk mencoba kandidat ini.

1. Unduh ZIP Windows dan file SHA-256. Cocokkan SHA-256 sebelum mengekstrak seluruh isi paket ke folder baru.
2. Cabut adaptor daya. Saat installer menunggu U-Boot, colok kabel USB data langsung ke PC tanpa menahan Mute/Action. Jika teks dalam paket berbeda, ikuti instruksi ini.
3. Jalankan **Test RAM Boot Only** terlebih dahulu. Mode ini tidak menulis NAND.
4. Gunakan **Update Firmware** untuk Clova Genius yang sudah terpasang dan kompatibel. Jalur Update dipertahankan dari RC7.
5. Untuk beralih dari MNIROY Xiaozhi yang kompatibel, gunakan **Fresh Install**, bukan Update. Fresh Install mengganti sistem dan tidak memindahkan otomatis Wi-Fi, aktivasi, SSH, atau pairing lama. Dukungan tidak mencakup MNIROY HA Voice atau semua modifikasi pihak ketiga.
6. Sebelum operasi tulis, simpan backup lengkap terverifikasi dari unit yang sama di PC. Jika pemeriksaan NAND/ECC atau backup menolak, hentikan proses. Jangan menonaktifkan proteksi. Backup MNIROY memulihkan MNIROY, bukan firmware pabrik Naver.
7. Jangan putuskan daya selama pemasangan. Jika melapor, periksa dan samarkan `log.txt`; jangan bagikan backup, identitas perangkat, atau kredensial.

## Hasil uji

- Pemilik proyek mengonfirmasi Fresh Install RC7.1 lulus uji fisik. Ini bukan klaim bahwa semua varian MNIROY diuji pada perangkat.
- Offline: MNIROY Xiaozhi v1.0.0, v2.0.0, v2.0.1, v2.0.2 (dua rootfs berbeda); 177 tes Go dan 44 pemeriksaan sebelum penghapusan lulus.
- Tidak ada perubahan pada payload firmware atau proteksi NAND/ECC dibanding basis RC7.

Dokumen historis dalam ZIP masih menyebut paket LAB lokal. Panduan ini dan catatan rilis GitHub menggantikan petunjuk tersebut; ZIP teruji tidak dibangun ulang.
