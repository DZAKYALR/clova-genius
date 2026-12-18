# Panduan Universal RC7.2 LAB (Pengganti Rekomendasi RC7)

Prarilis untuk Windows 10/11 x64 dan LINE Clova ON+ NL-S300KRL. **Rilis stabil tetap v1.2.** Status RC7.2 adalah **prarilis kandidat uji yang menggantikan rekomendasi RC7.1**, dan **validasi komunitas masih menunggu**. Label aplikasi di dalam binary tetap menampilkan **Universal RC7.2 LAB (kandidat uji)** karena ZIP teruji tidak dibangun ulang.

Jika perangkat sudah bekerja dengan baik, tidak perlu memasang ulang hanya untuk mencoba kandidat ini.

1. Unduh ZIP `Clova-Xiaozhi-v1.2.1-Windows-x64-Universal-RC7.2-LAB.zip` dan file `.sha256` dari bagian **Assets** pada halaman prarilis `v1.2.1-universal-rc7.2`. Cocokkan SHA-256 sebelum mengekstrak seluruh isi paket ke folder baru.
2. Cabut adaptor daya. Saat installer menunggu U-Boot, colok kabel USB data langsung ke PC tanpa menahan Mute/Action. Jika teks historis dalam paket berbeda, ikuti petunjuk ini.
3. Jalankan **Test RAM Boot Only** terlebih dahulu. Mode ini tidak menulis NAND.
4. Gunakan **Update Firmware** untuk memperbarui instalasi Clova Genius yang kompatibel sambil mempertahankan konfigurasi. RC7.2 menambahkan validasi pra-update atas kelengkapan pustaka `opt/mww/lib/*`, bit eksekusi microWakeWord/supervisor, serta keabsahan konfigurasi wake word tanpa memutus kompatibilitas v1.0.
5. Gunakan **Fresh Install** untuk memasang bersih dari firmware pabrik (`1.2040.70`, `1.2019.62`, maupun `split-usr`), beralih dari MNIROY Xiaozhi yang kompatibel, atau melakukan **reinstall bersih** dari Clova Genius (`v1.0`, `v1.2`, `v1.2.1`). Fresh Install mengganti sistem secara bersih dan **dapat menghapus konfigurasi lama** (Wi-Fi, aktivasi, kunci SSH, dan setelan wake word). Dukungan tidak mencakup MNIROY HA Voice atau seluruh modifikasi pihak ketiga.
6. Backup penuh terverifikasi dari unit yang sama wajib dibuat otomatis sebelum penulisan. Jika pemeriksaan NAND/ECC menolak, bandingkan dengan backup historis terverifikasi milik unit yang sama — jangan menonaktifkan proteksi ECC.
7. Jangan putuskan daya selama pemasangan. Jika melapor, kirim hanya `log.txt` yang sudah diperiksa; jangan bagikan backup, identitas perangkat, alamat MAC/IP pribadi, atau kredensial.

## Status Pengujian & Catatan Wake Word

- **Uji fisik (pemilik proyek):** Fresh Install reinstall RC7.2 LAB **lulus 2 kali** pada unit fisik, semua fungsi normal, deteksi LAN berjalan, dan proteksi ECC historis bekerja dengan backup terverifikasi. **Validasi komunitas masih menunggu.**
- **Uji offline penuh:** `182` tes Go top-level (`399` total termasuk subtest) lulus, `0 FAIL`, `0 SKIP`, mencakup 9 basis firmware nyata (3 pabrik, 2 MNIROY, 4 Clova Genius), reinstall berulang 3 siklus, dan validasi microWakeWord (v1.0/v1.2/v1.2.1).
- **Kasus wake word komunitas:** Laporan kendala wake word dari komunitas **masih menunggu balasan diagnostik**. RC7.2 **belum mengklaim akar masalah wake word sudah teratasi**; perubahan pada RC7.2 adalah penguatan validasi pra-update microWakeWord dan dukungan Fresh Install reinstall bersih.
- **Proteksi NAND/ECC & payload firmware:** Tidak ada relaksasi proteksi NAND/ECC dan tidak ada perubahan pada payload firmware inti v1.2.1.

Panduan ini dan catatan rilis GitHub menggantikan teks historis di dalam arsip ZIP; ZIP teruji tidak dibangun ulang.
