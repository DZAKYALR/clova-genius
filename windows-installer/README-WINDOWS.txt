========================================================================
  Clova Xiaozhi Edition v1.2.1 — Windows 10/11 64-bit Portable Installer
========================================================================

Persyaratan:
- PC Windows 10 / Windows 11 (64-bit) — TANPA WSL, TANPA Linux, TANPA Python.
- Kabel USB-A ke micro-USB/USB-C (JANGAN pakai kabel USB C-to-C langsung).
- LINE Clova ON+ (NL-S300KRL / Amlogic A113X).

Perubahan v1.2.1
- Clova langsung membacakan kode aktivasi 6-digit dengan suara Dewi setelah
  chime startup. Kode bisa diulang dengan menekan tombol O, tanpa reboot.
- Installer menampilkan kode aktivasi itu di layar PC (bagian 4), lengkap dengan
  tombol "Salin Kode" dan pintasan "Buka xiaozhi.me".
- Installer berjalan penuh tanpa ssh.exe/scp.exe/plink: SSH native di dalam .exe.
- Status USB kini menjelaskan kondisinya dalam bahasa manusia (belum terdeteksi,
  Boot Mode terdeteksi, driver belum sesuai, komunikasi gagal) beserta langkah
  perbaikannya, termasuk saat menunggu U-Boot habis waktu.
- Lihat RELEASE-NOTES-v1.2.1.md untuk hasil pengujian dan batasannya.
- Jalankan Test RAM Boot Only dan Backup Only sebelum melakukan penulisan.
  Simpan backup terverifikasi dari speaker yang sama di lokasi terpisah.

Fitur yang dipertahankan
- Chime startup original diikuti sapaan Dewi "Selamat datang. Perangkat siap
  digunakan."
- Provisioning Wi-Fi lewat captive portal: tahan tombol Mute, sambungkan ponsel
  ke hotspot "Clova-Setup-xxxx", lalu isi SSID dan sandi Wi-Fi. Portal juga bisa
  mengubah Server OTA dan Kata pemicu (wake word).
- Pilihan kata pemicu: Alexa (bawaan) atau Jarvis ("Hey Jarvis"), dapat diganti
  kapan saja tanpa flash ulang, tanpa mengetik ulang sandi Wi-Fi, dan tanpa
  aktivasi ulang Xiaozhi.

Perbaikan keamanan di paket ini:
- Token Device Plane tidak lagi ditulis ke /tmp/xiaozhi-live.log, dan dapat
  dipisahkan dari URL: isi "device_plane_token" di /etc/xiaozhi/config.json agar
  klien mengirim "Authorization: Bearer <token>". Konfigurasi lama yang memakai
  "?token=" pada URL tetap bekerja tanpa perubahan.


Langkah Fresh Install untuk perangkat baru:
1. Ekstrak seluruh folder ini ke lokal PC (misal C:\Clova-Xiaozhi-v1.2.1\).
   Biarkan ClovaXiaozhiInstaller.exe berdampingan dengan folder firmware/ dan drivers/.
2. Jalankan ClovaXiaozhiInstaller.exe (klik Yes pada prompt UAC Administrator).
3. Masuk Mode U-Boot pada Clova ON+:
   - Cabut kabel power/USB Clova.
   - Tahan tombol Mute/Action sambil mencolok kabel USB-A ke PC.
4. Lihat bagian "1. Deteksi Perangkat USB Clova ON+":
   - Jika status "Driver WinUSB belum terpasang", klik "Install Driver USB (WinUSB)".
   - Di Zadig: Options -> List All Devices -> pilih "GX-CHIP" atau "WorldCup Device"
     (VID 1B8E PID C003) -> pilih driver "WinUSB" -> klik Install/Replace Driver.
   - Setelah selesai, status otomatis berubah menjadi "Clova U-Boot (1B8E:C003) — Siap (WinUSB)".
5. (Disarankan) Klik "Test RAM Boot Only" terlebih dahulu:
   - Menguji transfer WinUSB bulk, RNDIS Windows, SSH, hardware AXG & baca read-only mtd1
     TANPA menulis 1 byte pun ke NAND!
   - Uji ini melaporkan dua hal secara terpisah: sesi RAM (RAM Linux, USB RNDIS, SSH,
     hardware AXG) dan hasil audit ECC NAND.
   - Bila audit ECC menemukan blok dengan error ECC pada header EC mtd1, itu dilaporkan
     sebagai PERINGATAN, bukan kegagalan RAM Boot — RAM Linux memang sudah aktif dan
     temuan itu berasal dari isi NAND yang sudah rusak sebelumnya.
   - Operasi tulis diblokir oleh temuan ECC yang baru atau belum terbukti. Temuan yang
     polanya identik dengan backup historis terverifikasi SHA256 hanya diberi peringatan.
     Bila operasi tulis diblokir, installer menyebut folder yang diperiksa dan cara
     menyediakan pembanding: isi kolom "Folder Backup / Restore" dengan folder yang
     memuat backup lengkap terverifikasi, atau jalankan mode "Backup Only" sekali ke
     folder itu. Proteksi ini tidak dapat dilewati.
   - Yang dibandingkan hanya bukti kerusakan blok (blok mana yang gagal membaca header
     EC dan berapa kegagalannya). Menyimpan konfigurasi memang menggeser tata letak
     UBIFS — itu normal dan TIDAK membatalkan backup historis. Blok rusak baru, blok
     yang gagal lebih banyak, atau backup milik perangkat lain tetap diblokir.
   - Backup dianggap milik perangkat ini lewat dump partisi identitas mtd2 (nv_ro,
     yang memuat nomor seri unit), bukan dump mtd0. Dump mtd0 memuat area environment
     U-Boot yang kadang terbaca 0xFF, sehingga dua backup dari satu perangkat yang
     sama bisa mencatat hash mtd0 berbeda; dengan mtd2 backup itu tetap sah.
6. Pilih Mode Operasi: "Fresh Install Clova Xiaozhi Edition v1.2.1".
7. Isi Wi-Fi SSID (2.4 GHz) & Password Wi-Fi Anda.
   - Biarkan OTA URL default (https://api.tenclass.net/xiaozhi/ota/) untuk akun xiaozhi.me.
   - Biarkan "Device Plane WS (Opsional)" kosong untuk mode standar Xiaozhi.
   - Kata pemicu dapat dipilih di sini (Alexa / Jarvis); biarkan Alexa untuk bawaan.
   - Backup Original Wajib (mtd1 + mtd0/mtd2 + SHA256SUMS.txt) DIKUNCI DI BACKEND dan
     otomatis memblokir flashing jika ruang disk kurang (< 250 MiB) atau backup gagal.
8. Klik "MULAI PROSES" dan tunggu hingga 100% selesai dan Clova reboot.
   JANGAN cabut kabel USB selama proses penulisan!
9. Setelah selesai:
   - Cabut USB dari PC, nyalakan Clova dengan adaptor charger USB-C 5V biasa.
   - Tunggu ~30 detik sampai terdengar chime dan LED berwarna HIJAU; Clova langsung
     membacakan kode aktivasi 6-digit dengan suara Dewi (tombol O mengulanginya kapan saja).
   - Aktivasi Xiaozhi (pilih salah satu):
     a) Dengarkan kode aktivasi 6-digit dari speaker, ATAU
     b) Klik "Deteksi LAN" -> "Cek Status & Aktivasi" di bagian 4 installer ini untuk melihat
        IP, Wi-Fi, SNTP, OTA, log runtime, dan kode aktivasi 6-digit langsung di layar PC,
        lalu klik "Salin Kode".
   - Buka https://xiaozhi.me -> login akun Anda -> Add Device -> masukkan kode 6-digit
     (atau klik "Buka xiaozhi.me" di installer).
   - Atur MCP Endpoint Anda sendiri secara bebas melalui portal https://xiaozhi.me.

Catatan penting:
- Genius adalah integrasi OPSIONAL, bukan bawaan. ZIP ini tidak memuat satu pun
  URL, token, atau kredensial Genius. Device Plane hanya aktif bila Anda mengisi
  sendiri kolom "Device Plane WS (Opsional)"; dibiarkan kosong (bawaan), integrasi
  itu tidak pernah menyambung.
- Fresh Install TIDAK melepaskan ikatan akun Xiaozhi. Identitas perangkat mengikuti
  MAC wlan0, jadi Clova yang sudah pernah diaktivasi akan tersambung kembali ke
  akun xiaozhi.me yang sama (termasuk MCP Endpoint yang sudah terpasang di sana).
  Clova yang belum pernah diaktivasi memakai akun Anda sendiri.

Ganti kata pemicu tanpa flash ulang:
1. Pada Clova yang sudah menyala normal, tahan tombol Mute sampai terdengar prompt
   "Pengaturan Wi-Fi".
2. Di ponsel, sambungkan ke hotspot "Clova-Setup-xxxx" (tanpa sandi).
3. Pilih "Jarvis" pada bagian "Kata pemicu (wake word)", lalu klik "Simpan kata pemicu".
   Halaman akan memuat ulang dan menyebut frasa yang harus diucapkan ("Hey Jarvis").
   Kata pemicu hanya tersimpan bila perangkat benar-benar membacanya kembali dari
   penyimpanan; jika tidak, portal menampilkan pesan galat, bukan pesan hijau.
4. Sambungkan kembali ponsel ke Wi-Fi biasa; Clova kembali ke mode normal dan
   mendengarkan frasa baru. Pengaturan bertahan setelah reboot.

Mengganti kata pemicu TIDAK mengubah Wi-Fi, TIDAK mengaktifkan ulang Xiaozhi, dan
TIDAK menyentuh identitas perangkat.

Untuk perangkat yang sudah memakai firmware v1.0 atau v1.1:
1. Jalankan Test RAM Boot Only dan pastikan sesi RAM dinyatakan siap. Bila muncul
   peringatan ECC NAND, baca keterangannya: peringatan itu tidak berarti RAM Boot
   gagal, dan operasi tulis hanya diblokir bila temuan ECC-nya baru.
2. Gunakan Backup Only dan verifikasi backup di folder privat.
3. Pilih Update Firmware untuk mempertahankan pengaturan perangkat.
4. Setelah update selesai, uji chime + sapaan Dewi, LED, respons Xiaozhi, dan
   kata pemicu.

Fitur Keamanan:
- Bootloader & partisi mtd0, mtd2, mtd3 TIDAK PERNAH disentuh (hanya mtd1 'system').
- Preset EQ Bluetooth Speaker terkunci: 125Hz +9.5dB, 80Hz +3.8dB, 7.5kHz +1.8dB, Makeup +3.0dB.
- SSH Maintenance nonaktif secara default (hanya aktif jika diaktifkan dengan public key Anda).
- Update Firmware mempertahankan Wi-Fi, aktivasi Xiaozhi, kunci SSH & pairing Bluetooth.
- Restore Original Firmware mengembalikan mtd1 dari folder backup terverifikasi SHA256.
- Portal dan installer hanya menerima kata pemicu yang modelnya benar-benar ada di
  perangkat; nama lain ditolak, bukan ditulis diam-diam.

Klien v1.2.1 dan installer v1.2.1 telah diuji otomatis (unit test + audit paket).
Pengujian akustik pembacaan kode aktivasi dan pemasangan penuh dari Windows ke NAND
belum diuji pada perangkat fisik.
Untuk laporan masalah, sertakan mode dan pesan kesalahan tanpa data pribadi,
kunci, token, konfigurasi atau isi backup.
