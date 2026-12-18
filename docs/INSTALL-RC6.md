# Panduan Universal RC6 (kandidat uji)

Hanya untuk Clova ON+ NL-S300KRL Amlogic A113X. Fresh Install RC6 lulus pada satu unit dengan penanda 1.1939.33. Update Tier 4 dan Restore Original belum diuji secara fisik pada RC6.

## Persiapan

Gunakan PC Windows 10/11 x64, hak administrator, kabel USB data, daya stabil, folder backup lokal privat dan minimal 1 GB kosong. Hindari hub USB, sleep dan sinkronisasi folder backup ke cloud. Fresh Install memerlukan Windows PowerShell serta codec MP3 bawaan Windows. Pada edisi N, Media Feature Pack mungkin diperlukan.

Simpan ZIP dan .sha256 berdampingan. Jalankan PowerShell di folder tersebut.

~~~powershell
$zip = 'Clova-Xiaozhi-v1.2.1-Windows-x64-Universal-RC6.zip'
$expected = ((Get-Content "$zip.sha256" -Raw).Trim() -split '\s+')[0]
if ((Get-FileHash $zip -Algorithm SHA256).Hash -ne $expected) { throw 'Checksum berbeda. Hentikan.' }
Expand-Archive -LiteralPath $zip -DestinationPath .\ClovaUniversalRC6
~~~

Buka folder hasil ekstraksi. Jalankan ClovaXiaozhiInstaller.exe dan periksa label Universal RC6 LAB (kandidat uji).

## USB dan RAM Boot

1. Sambungkan satu Clova saja. Cabut adaptor daya Clova. Saat installer menunggu U-Boot, colokkan kabel USB **data** langsung ke port USB-A PC, tanpa hub. **Tidak perlu menahan Mute/Action atau menyalakan Clova lewat adaptor.** Jika belum terdeteksi, cabut-colok ulang USB saat diminta.
2. Jika WinUSB diperlukan, gunakan Zadig > Options > List All Devices. Pilih GX-CHIP atau WorldCup Device hanya untuk VID 1B8E PID C003. Pilih WinUSB. Jangan mengganti driver RNDIS. Lihat [panduan manual Zadig](https://github.com/bapul-droid/clova-genius/blob/main/FAQ.md#instalasi-manual-driver-winusb-clova-di-windows).
3. Mulai dengan Test RAM Boot Only. Periksa hasil USB, RNDIS, SSH, model dan ECC secara terpisah. Berhenti bila ada ketidakcocokan atau kerusakan NAND.
4. Tentukan Folder Backup / Restore khusus unit ini. Gunakan mode di bawah yang sesuai.

## Pengguna baru dengan firmware pabrik

Pilih **Fresh Install**, isi SSID 2,4 GHz dan sandi. SSH opsional, baca [panduan SSH](https://github.com/bapul-droid/clova-genius/blob/v1.2.1-universal-rc6/SSH.md). Periksa pilihan sebelum memulai. Proses ini mengganti sistem lama pada `mtd1` tanpa menyentuh bootloader (`mtd0`), identitas (`mtd2`), atau `mtd3`.

Installer membuat backup penuh, memverifikasi 10 checksum dan mencocokkan identitas mtd2. Komponen vendor berasal dari backup unit sendiri. Sistem memeriksa tata letak, dependensi ELF, versi simbol dan modul kernel sebelum penulisan.

**Risiko kehilangan sistem saat listrik terputus.** Fresh Install membersihkan root, var, opt, etc dan usr pada mtd1 sebelum ekstraksi. Pada split-usr, bin, lib dan sbin diganti dengan tautan ke usr. Direktori system/workdir dapat dihapus. Tunggu verifikasi dan reboot selesai. Jika proses terputus, pertahankan backup dan tinjau prosedur Restore Original untuk unit yang sama.

Peringatan ECC saat membaca mtd0 perlu ditinjau terpisah dari hasil audit mtd1. Simpan semua backup. Jangan menulis ulang bootloader atau melewati penghentian otomatis. Checksum memeriksa salinan berkas dan tidak menjamin setiap halaman NAND terbaca benar.

## Pengguna lama

Pilih **Update Firmware** untuk klien v1.1 atau v1.2 yang cocok. Installer membuat checkpoint sistem dan konfigurasi. Jalur Tier 4 memakai audio unit sendiri dan hanya mengganti klien serta metadata. Jangan pilih Fresh Install untuk mengatasi kegagalan update.

## SSH saja, tanpa reflash

Pilih **Configure SSH Access** bila hanya ingin menambah, mengganti atau mencabut kunci SSH. Mode ini memakai sesi USB RAM yang sama, menulis hanya `/root/.ssh/authorized_keys` dan flag `/etc/xiaozhi/enable_ssh`, dan tidak mengubah Wi-Fi, aktivasi Xiaozhi maupun berkas lain. Isi kolom kunci dengan berkas `.pub` untuk mendaftar atau mengganti; kosongkan untuk mencabut. Unit yang masih memakai firmware pabrik ditolak, jadi jalankan Fresh Install dulu. Mode ini **tidak** melakukan reboot otomatis: cabut kabel USB, lalu cabut dan colokkan kembali adaptor daya Clova. Catat sidik jari host key (SHA256) yang ditampilkan dan cocokkan saat koneksi pertama. Detail di [panduan SSH mode USB](SSH-GUIDE-ID.md).

## Setelah operasi

Jangan cabut kabel sampai proses selesai dan reboot dilaporkan. Khusus mode **Configure SSH Access**, tidak ada reboot otomatis: selesaikan, cabut kabel USB, lalu nyalakan ulang Clova dengan mencabut dan mencolokkan adaptor daya. Setelah itu gunakan adaptor biasa. Periksa Wi-Fi, aktivasi jika diminta, tombol O untuk mengulang kode, percakapan, LED ungu, Bluetooth dan boot normal. Simpan backup.

## Pemulihan

Jika gagal sebelum pengosongan `mtd1`, simpan pesan dan backup ? firmware pabrik masih utuh. **Jika transfer, tautan symlink, verifikasi atau daya terputus setelah pengosongan `mtd1`, JANGAN ulangi Fresh Install.** Bootloader (`mtd0`), identitas (`mtd2`) dan backup penuh terverifikasi di PC tetap utuh.

Masuk kembali ke RAM Boot, pastikan pemeriksaan ECC lulus, lalu pilih **Restore Original Firmware** dan arahkan ke subfolder backup milik unit yang sama berisi `SHA256SUMS.txt` serta `mtd1-system-backup.tar.gz`. Restore mengembalikan isi sistem `mtd1` beserta konfigurasi asli. Gunakan backup penuh dengan identitas `mtd2` jika tersedia. Jangan menulis dump mentah, meminjam backup, atau mengirim folder backup ke pihak lain.
