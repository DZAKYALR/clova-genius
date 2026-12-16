# FAQ Universal RC2 (pre-release)

> Pre-release. Configure SSH Access, autentikasi SSH, monitoring realtime dan percakapan Xiaozhi sudah lulus
> pengujian fisik. Fresh Install dan Update Firmware belum diuji ulang secara fisik pada RC2.

**Harus memasang v1.0 dulu?**
Tidak. Pilih Fresh Install untuk unit pabrik yang kompatibel, atau Update Firmware untuk Xiaozhi v1.1 dan v1.2. Lihat [panduan](INSTALL.md).

**Mengapa proses berhenti sebelum instalasi?**
Untuk firmware pabrik, periksa profil, ECC, ruang staging mtd1 dan codec Windows. Jangan memaksa pemasangan bila profil berbeda. Untuk pembaruan Tier 4 berlaku pemeriksaan berikut.

**Mengapa versi saya benar tetapi update ditolak?**
Nomor versi saja tidak cukup. Installer mencocokkan SHA-256 klien, berkas pendukung di checkpoint dan hasil rekonstruksi. Versi modifikasi, berkas hilang atau ruang kosong sistem 16 MiB atau kurang dapat menghentikan proses. Jangan mengedit manifest, menghapus berkas sistem atau meminjam backup unit lain.

**Tidak terdeteksi setelah 120 detik?**
Pastikan kabel mendukung data, gunakan port langsung tanpa hub dan periksa ID USB. U-Boot memakai WinUSB. Setelah boot RAM, Windows beralih ke adaptor jaringan RNDIS. Jika RNDIS belum muncul, periksa Device Manager. Jangan memasang WinUSB pada adaptor jaringan.

**RAM Boot sukses tetapi muncul ECC?**
Hentikan pembaruan. Simpan hasil audit dan bandingkan dengan backup terverifikasi dari unit yang sama. Jangan mematikan pemeriksaan ECC.

**Kode aktivasi tidak muncul di PC?**
Jika akun sudah aktif, kode baru tidak diperlukan. Jika belum, tekan O untuk mengulang suara Dewi. Tampilan kode di PC bergantung pada LAN dan akses SSH yang sudah dikonfigurasi. Gunakan jaringan yang sama, periksa identitas unit dan jangan membuka SSH ke internet. Jangan membagikan kode atau kunci.

**Wi-Fi atau pairing Bluetooth harus diatur ulang?**
Update tidak mengganti konfigurasi. Jika Wi-Fi berubah, gunakan portal Wi-Fi perangkat dengan menahan Mute saat boot normal hingga ada petunjuk. Gunakan jaringan 2,4 GHz.

**Apa yang aman dikirim saat melaporkan masalah?**
Sebutkan versi lama, versi Windows, tahap terakhir dan pesan kesalahan yang sudah disamarkan. Hapus alamat perangkat, SSID, kode aktivasi, token dan data akun. Jangan unggah backup, konfigurasi atau log lengkap.

**Cara mengakses SSH dari PC atau HP?**
Ikuti [SSH untuk Windows, Linux dan Termux](SSH.md).

**Bisa menambah, mengganti atau mencabut kunci SSH tanpa reflash?**
Bisa. Pilih mode **Configure SSH Access** dan sambungkan Clova lewat USB RAM seperti mode lain. Hanya `/root/.ssh/authorized_keys` dan flag `/etc/xiaozhi/enable_ssh` yang ditulis; Wi-Fi, aktivasi Xiaozhi dan berkas lain tidak diubah. Kolom kunci kosong berarti mencabut akses. Mode ini tidak melakukan reboot otomatis, jadi cabut kabel USB lalu nyalakan ulang Clova sendiri. Unit yang masih memakai firmware pabrik ditolak; jalankan Fresh Install dulu. Kunci yang sudah terdaftar tetap bertahan setelah Update Firmware. Detail dan diagnosa ada di [panduan SSH mode USB](docs/SSH-GUIDE-ID.md).
