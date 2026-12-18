# Panduan pembaruan Clova ON+ v1.2.1 Tier 4

**Hanya NL-S300KRL (Amlogic A113X) yang sudah menjalankan klien Clova Xiaozhi v1.1 atau v1.2 yang cocok.** Firmware pabrik, modifikasi lain dan instalasi kosong tidak didukung. Jangan pasang versi lama untuk memenuhi syarat. Ini prarilis dengan pengujian offline.

## 1. Periksa unduhan

Gunakan Windows 10/11 x64, hak administrator, kabel data USB dan daya stabil. Sediakan setidaknya 1 GB ruang kosong di PC untuk backup. Unduh ZIP dan berkas .sha256 dari [GitHub Releases](https://github.com/bapul-droid/clova-genius/releases/tag/v1.2.1). Buka PowerShell di folder unduhan.

~~~powershell
$zip = 'Clova-Xiaozhi-v1.2.1-Windows-x64-tier4.zip'
$expected = ((Get-Content "$zip.sha256" -Raw).Trim() -split '\s+')[0]
if ((Get-FileHash $zip -Algorithm SHA256).Hash -ne $expected) { throw 'Checksum berbeda. Jangan jalankan.' }
Expand-Archive -LiteralPath $zip -DestinationPath .\Clova121
~~~

Gunakan folder baru. Jangan campur isi paket lain. Buka folder hasil ekstraksi, lalu jalankan **ClovaXiaozhiInstaller.exe**. Pastikan versi 1.2.1 tampil.

## 2. Sambungkan satu unit

Lihat juga [petunjuk masuk USB boot](docs/USB-BOOT-ID.md).

1. Sambungkan satu Clova saja. Cabut adaptor daya Clova, lalu colokkan kabel USB **data** langsung ke port USB-A PC. Tidak perlu menahan Mute/Action atau menyambungkan adaptor daya kembali.
2. Jika WinUSB belum tersedia, buka Install Driver USB. Di Zadig pilih Options > List All Devices, lalu GX-CHIP atau WorldCup Device. **Pastikan VID 1B8E dan PID C003** sebelum memilih WinUSB dan Install/Replace Driver. Jika ID berbeda, batalkan. Jangan mengganti driver RNDIS.
3. Pilih **Test RAM Boot Only** dan mulai. Jika installer masih menunggu U-Boot, cabut lalu colokkan kembali kabel USB data saat diminta. Tunggu pemeriksaan WinUSB, RNDIS, SSH, model serta NAND. RAM Boot sukses belum menjamin NAND sehat. Jika ada kesalahan ECC yang belum dijelaskan atau identitas berbeda, berhenti.
4. Tentukan folder backup lokal khusus unit ini. Jalankan **Backup Original Saja** sebelum pembaruan dan simpan hasil beserta SHA256SUMS.txt di tempat aman. Jangan unggah backup atau log mentah. Bila perlu masuk ulang ke U-Boot, ulangi langkah 1 setelah proses selesai.

## 3. Perbarui dan periksa

1. Pilih **Update Firmware** dan mulai. Installer membuat checkpoint sistem dan konfigurasi serta memeriksa SHA-256. Audio startup diambil secara lokal dari klien lama. Hanya klien dan metadata versi yang diganti. Fresh Install dinonaktifkan.
2. Jangan mencabut kabel, menutup installer atau membiarkan PC tidur selama penulisan. Tunggu laporan selesai dan reboot. Setelah selesai, gunakan adaptor normal.
3. Pastikan speaker tersambung ke Wi-Fi. Jika aktivasi diminta, dengarkan kode Dewi, tekan O untuk mengulang, lalu masukkan di akun [Xiaozhi](https://xiaozhi.me). Unit yang sudah aktif bisa langsung digunakan.
4. Uji wake word, percakapan lanjutan saat LED ungu, Bluetooth dan satu reboot normal. Simpan backup sampai semua pemeriksaan selesai.

## Pemulihan

Jika installer menolak basis, ruang atau checksum, hentikan proses dan lihat FAQ. Jangan paksa Fresh Install. Jika pembaruan sempat menulis lalu boot gagal, simpan checkpoint. Setelah memastikan RAM Boot dan NAND sehat, gunakan Restore Original Firmware hanya dengan folder backup sistem terverifikasi milik unit yang sama dari sebelum update. Restore menimpa sistem mtd1 beserta konfigurasi dengan isi backup. Jika identitas atau kondisi NAND meragukan, jangan lanjutkan penulisan.
