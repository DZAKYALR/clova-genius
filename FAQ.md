# FAQ Clova Xiaozhi v1.2.1

**Clova saya masih bawaan pabrik. Bisa langsung dipasang?**  
Tidak. Tier 4 memakai komponen yang sudah ada di unit sendiri. Paket tidak memuat rootfs lengkap, audio startup vendor atau kunci perangkat. Gunakan hanya pada basis yang disebut di [panduan](INSTALL.md).

**Mengapa versi saya benar tetapi update ditolak?**  
Nomor versi saja tidak cukup. Installer mencocokkan SHA-256 klien, berkas pendukung di checkpoint dan hasil rekonstruksi. Versi modifikasi, berkas hilang atau ruang kosong sistem 16 MiB atau kurang dapat menghentikan proses. Jangan mengedit manifest, menghapus berkas sistem atau meminjam backup unit lain.

**Tidak terdeteksi setelah 120 detik?**  
Dengan adaptor daya Clova tercabut, lepas dan colokkan kembali kabel USB **data** langsung ke port USB-A PC saat installer menunggu U-Boot. Tidak perlu menahan Mute/Action. Coba kabel data atau port lain bila belum muncul. Jika Windows mendeteksi ID `1B8E:C003` tetapi installer belum siap, periksa driver WinUSB. Setelah boot RAM, Windows beralih ke adaptor jaringan RNDIS. Jika RNDIS belum muncul, periksa Device Manager. Jangan memasang WinUSB pada adaptor jaringan.

**RAM Boot sukses tetapi muncul ECC?**  
Hentikan pembaruan. Simpan hasil audit dan bandingkan dengan backup terverifikasi dari unit yang sama. Jangan mematikan pemeriksaan ECC.

**Kode aktivasi tidak muncul di PC?**  
Jika akun sudah aktif, kode baru tidak diperlukan. Jika belum, tekan O untuk mengulang suara Dewi. Tampilan kode di PC bergantung pada LAN dan akses SSH yang sudah dikonfigurasi. Gunakan jaringan yang sama, periksa identitas unit dan jangan membuka SSH ke internet. Jangan membagikan kode atau kunci.

**Wi-Fi atau pairing Bluetooth harus diatur ulang?**  
Update tidak mengganti konfigurasi. Jika Wi-Fi berubah, gunakan portal Wi-Fi perangkat dengan menahan Mute saat boot normal hingga ada petunjuk. Gunakan jaringan 2,4 GHz.

**Apa yang aman dikirim saat melaporkan masalah?**  
Sebutkan versi lama, versi Windows, tahap terakhir dan pesan kesalahan yang sudah disamarkan. Hapus alamat perangkat, SSID, kode aktivasi, token dan data akun. Jangan unggah backup, konfigurasi atau log lengkap.
