# Panduan Universal RC1

**Untuk pengujian setelah mendapat persetujuan.** Hanya Clova ON+ NL-S300KRL Amlogic A113X. Pengujian offline belum membuktikan proses boot atau pemulihan NAND fisik.

## Persiapan

Gunakan PC Windows 10/11 x64, hak administrator, kabel USB data, daya stabil, folder backup lokal privat dan minimal 1 GB kosong. Hindari hub USB, sleep dan sinkronisasi folder backup ke cloud. Fresh Install memerlukan Windows PowerShell serta codec MP3 bawaan Windows. Pada edisi N, Media Feature Pack mungkin diperlukan.

Simpan ZIP dan .sha256 berdampingan. Jalankan PowerShell di folder tersebut.

~~~powershell
$zip = 'Clova-Xiaozhi-v1.2.1-Windows-x64-Universal-RC1.zip'
$expected = ((Get-Content "$zip.sha256" -Raw).Trim() -split '\s+')[0]
if ((Get-FileHash $zip -Algorithm SHA256).Hash -ne $expected) { throw 'Checksum berbeda. Hentikan.' }
Expand-Archive -LiteralPath $zip -DestinationPath .\ClovaUniversalRC1
~~~

Buka folder hasil ekstraksi. Jalankan ClovaXiaozhiInstaller.exe dan periksa label Universal RC1.

## USB dan RAM Boot

1. Sambungkan satu unit saja. Untuk masuk U-Boot dari kondisi mati, tahan Mute/Action sambil memasang USB data ke PC. Lepaskan ketika terdeteksi.
2. Jika WinUSB diperlukan, gunakan Zadig > Options > List All Devices. Pilih GX-CHIP atau WorldCup Device hanya untuk VID 1B8E PID C003. Pilih WinUSB. Jangan mengganti driver RNDIS.
3. Mulai dengan Test RAM Boot Only. Periksa hasil USB, RNDIS, SSH, model dan ECC secara terpisah. Berhenti bila ada ketidakcocokan atau kerusakan NAND.
4. Tentukan Folder Backup / Restore khusus unit ini. Gunakan mode di bawah yang sesuai.

## Pengguna baru dengan firmware pabrik

Pilih **Fresh Install**, isi SSID 2,4 GHz dan sandi. SSH opsional, baca [panduan SSH](SSH.md). Periksa pilihan sebelum memulai. Proses ini mengganti sistem lama.

Installer membuat backup penuh baru dari sesi yang sama, memverifikasi 10 checksum, membandingkan identitas mtd2 dan memeriksa profil berkas asli. Driver, pustaka sistem dan chime diambil secara lokal. Tidak perlu mencari firmware lama atau memasukkan arsip orang lain.

Installer merakit sistem, memeriksa ulang ECC dan identitas, lalu menyiapkan berkas di mtd1. Checksum diperiksa sebelum dan setelah pergantian direktori. Fresh Install berhenti bila ECC bermasalah, profil berbeda, codec gagal atau ruang tidak cukup. Jangan mencoba melewati pemeriksaan.

## Pengguna lama

Pilih **Update Firmware** untuk klien v1.1 atau v1.2 yang cocok. Installer membuat checkpoint sistem dan konfigurasi. Jalur Tier 4 memakai audio unit sendiri dan hanya mengganti klien serta metadata. Jangan pilih Fresh Install untuk mengatasi kegagalan update.

## Setelah operasi

Jangan cabut kabel sampai proses selesai dan reboot dilaporkan. Setelah itu gunakan adaptor biasa. Periksa Wi-Fi, aktivasi jika diminta, tombol O untuk mengulang kode, percakapan, LED ungu, Bluetooth dan boot normal. Simpan backup.

## Pemulihan

Jika gagal sebelum penggantian, simpan pesan dan backup. Jika terjadi putus daya, perangkat tidak boot atau status penggantian tidak jelas, jangan ulangi Fresh Install. Rollback otomatis saat kegagalan perintah tidak menjamin pemulihan setelah putus daya.

Setelah pemeriksaan RAM Boot dan ECC serta persetujuan pemulihan, pilih **Restore Original Firmware** dan arahkan ke subfolder backup milik unit yang sama berisi SHA256SUMS.txt serta mtd1-system-backup.tar.gz. Restore mengganti isi sistem mtd1 beserta konfigurasi. Gunakan backup penuh dengan identitas mtd2 jika tersedia. Jangan menulis dump mentah, meminjam backup, atau mengirim folder backup ke pihak lain.
