# FAQ Clova Xiaozhi v1.2.1

**Clova saya masih bawaan pabrik. Bisa langsung dipasang?**  
Tidak. Tier 4 memakai komponen yang sudah ada di unit sendiri. Paket tidak memuat rootfs lengkap, audio startup vendor atau kunci perangkat. Gunakan hanya pada basis yang disebut di [panduan](INSTALL.md).

**Mengapa versi saya benar tetapi update ditolak?**  
Nomor versi saja tidak cukup. Installer mencocokkan SHA-256 klien, berkas pendukung di checkpoint dan hasil rekonstruksi. Versi modifikasi, berkas hilang atau ruang kosong sistem 16 MiB atau kurang dapat menghentikan proses. Jangan mengedit manifest, menghapus berkas sistem atau meminjam backup unit lain.

**Tidak terdeteksi setelah 120 detik?**  
Dengan adaptor daya Clova tercabut, lepas dan colokkan kembali kabel USB **data** langsung ke port USB-A PC saat installer menunggu U-Boot. Tidak perlu menahan Mute/Action. Coba kabel data atau port lain bila belum muncul. Jika Windows mendeteksi ID `1B8E:C003` tetapi installer belum siap, periksa driver WinUSB. Setelah boot RAM, Windows beralih ke adaptor jaringan RNDIS. Jika RNDIS belum muncul, periksa Device Manager. Jangan memasang WinUSB pada adaptor jaringan. Jika nama perangkat Clova tidak muncul di Zadig, ikuti [instalasi manual WinUSB](#instalasi-manual-driver-winusb-clova-di-windows) di bawah.

**RAM Boot sukses tetapi muncul ECC?**  
Hentikan pembaruan. Simpan hasil audit dan bandingkan dengan backup terverifikasi dari unit yang sama. Jangan mematikan pemeriksaan ECC.

**Kode aktivasi tidak muncul di PC?**  
Jika akun sudah aktif, kode baru tidak diperlukan. Jika belum, tekan O untuk mengulang suara Dewi. Tampilan kode di PC bergantung pada LAN dan akses SSH yang sudah dikonfigurasi. Gunakan jaringan yang sama, periksa identitas unit dan jangan membuka SSH ke internet. Jangan membagikan kode atau kunci.

**Wi-Fi atau pairing Bluetooth harus diatur ulang?**  
Update tidak mengganti konfigurasi. Jika Wi-Fi berubah, gunakan portal Wi-Fi perangkat dengan menahan Mute saat boot normal hingga ada petunjuk. Gunakan jaringan 2,4 GHz.

**Apa yang aman dikirim saat melaporkan masalah?**  
Sebutkan versi lama, versi Windows, tahap terakhir dan pesan kesalahan yang sudah disamarkan. Hapus alamat perangkat, SSID, kode aktivasi, token dan data akun. Jangan unggah backup, konfigurasi atau log lengkap.

## Instalasi manual driver WinUSB Clova di Windows

Jika `WorldCup Device` atau `GX-CHIP` tidak muncul di Zadig, pasang paket driver lebih dulu dengan memasukkan ID USB Clova secara manual. Cara ini diuji pada 16 Desember 2026 dengan Clova belum terhubung ke PC.

1. Lepas kabel USB Clova. Buka [Zadig](https://zadig.akeo.ie/) sebagai Administrator. Pilih **Options → Advanced Mode**, lalu **Device → Create New Device** ([panduan Zadig](https://github.com/pbatard/libwdi/wiki/Zadig#advanced-usage)).
2. Isi **Device Name**: `WorldCup Device`, **VID**: `1B8E`, **PID**: `C003`. Kosongkan **MI**, pilih **WinUSB** sebagai driver tujuan, dan periksa lagi ID-nya. Jangan mengganti driver perangkat USB lain atau adaptor RNDIS.

   ![Zadig: WorldCup Device, WinUSB, VID 1B8E, PID C003](docs/images/winusb-01-vid-pid.webp)

3. Klik **Install Driver**. Tunggu saat Zadig menampilkan **Installing Driver**, lalu pastikan muncul konfirmasi **The driver was installed successfully.** sebelum menutup Zadig.

   ![Zadig sedang memasang driver WinUSB](docs/images/winusb-02-installing.webp)

   ![Dialog Zadig: The driver was installed successfully](docs/images/winusb-03-installed.webp)

   Yang perlu dilihat di sini adalah dialog suksesnya. Nama perangkat lain yang terlihat di belakang dialog bukan target instalasi; gunakan ID Clova pada langkah 2.

4. Buka Clova Installer, pilih **Test RAM Boot Only**, lalu mulai. Saat installer menunggu U-Boot, pastikan adaptor daya Clova tercabut, lalu colokkan kabel USB **data** langsung ke PC, tanpa menahan Mute/Action. Pada pengujian ini, RAM Linux berhasil boot dan koneksi RNDIS serta SSH terdeteksi.

   ![Hasil uji Test RAM Boot Only setelah instalasi WinUSB](docs/images/winusb-04-ram-boot.webp)

**RAM Boot berhasil tidak berarti audit NAND lulus.** Pada screenshot, RAM Linux, RNDIS, dan SSH siap, tetapi audit NAND masih memperingatkan ECC. Jika installer melaporkan ECC atau gagal memverifikasi kondisi NAND, hentikan proses. Jangan lanjut ke Fresh Install atau Update Firmware. Jika USB belum terdeteksi, coba kabel data atau port USB-A lain.
