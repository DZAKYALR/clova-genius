# Clova Xiaozhi Edition v1.2

Untuk LINE Clova ON+ NL-S300KRL dan Windows 10/11 x64.

## Perubahan yang terasa

- Saat LED ungu menyala, pertanyaan lanjutan dengan suara pelan lebih mudah terdeteksi. Klien menyimpan hingga 600 ms suara awal di memori agar suku kata pertama ikut diproses.
- Saat mode Bluetooth diubah lewat suara, konfirmasi tidak lagi diucapkan dua kali. Notifikasi ponsel tersambung atau terputus tetap terpisah.
- Kredensial Device Plane dapat dikirim lewat header Bearer. Klien menyamarkan token dalam log koneksi. Pengguna Xiaozhi standar tidak perlu mengisi token Genius.

## Memasang

1. Cocokkan SHA-256 ZIP dengan berkas checksum di GitHub Releases. Ekstrak seluruh folder.
2. Baca README-WINDOWS.txt, lalu jalankan ClovaXiaozhiInstaller.exe. Pilih Test RAM Boot Only.
3. Jalankan Backup Only dan simpan backup terverifikasi dari unit yang sama di luar folder installer. Ikuti pemeriksaan ECC dan identitas unit. Hentikan jika installer menolak penulisan.
4. Untuk perangkat yang sudah memakai edisi ini, pilih Update Firmware. Fresh Install dapat mengganti data dan pengaturan.
5. Setelah boot, periksa versi, Wi-Fi, wake word, percakapan lanjutan, Bluetooth, dan kembalinya perangkat ke siaga.

## Cakupan uji

Klien ARM64 identik dengan v1.2.0-rc2 yang diuji di satu Clova ON+. Firmware melaporkan versi 1.2.0 melalui /etc/clova-release. Pengujian pada speaker dilakukan lewat pembaruan binary. Alur pemasangan penuh dari Windows v1.2 ke NAND belum diuji pada perangkat fisik.

Ambang FOLLOWUP memakai RMS 80, pengali derau 1,7 dan rasio suara minimal 0,38 selama tiga frame (180 ms). Gain mikrofon tetap 2,5. Batas sesi tanpa aktivitas valid tetap 30 detik. Rantai boot, pengelola Wi-Fi, model Alexa dan Jarvis, suara startup, serta preset EQ dipertahankan.
