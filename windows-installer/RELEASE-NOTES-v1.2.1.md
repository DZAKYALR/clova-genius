# Clova Xiaozhi Edition v1.2.1

Untuk LINE Clova ON+ NL-S300KRL dan Windows 10/11 x64.

## Perubahan yang terasa

- **Kode aktivasi dibacakan otomatis.** Setelah chime startup, Clova langsung membacakan kode aktivasi 6-digit dengan suara Dewi. Bila terlewat, tekan tombol O sekali untuk mendengar ulang, tanpa reboot.
- **Kode aktivasi tampil di installer.** Bagian 4 kini menampilkan status aktivasi dan kode 6-digit, dengan tombol "Salin Kode" dan "Buka xiaozhi.me", jadi aktivasi bisa diselesaikan tanpa mendengar speaker.
- **Installer sepenuhnya native.** SSH berjalan di dalam `.exe` (Go `golang.org/x/crypto/ssh`); tidak ada `ssh.exe`, `scp.exe`, atau `plink` yang perlu terpasang.
- **Diagnostik USB Boot Mode.** Status USB menjelaskan kondisinya dalam bahasa manusia (belum terdeteksi, Boot Mode terdeteksi, driver belum sesuai, komunikasi gagal, siap) beserta langkah perbaikan. Pesan habis waktu 120 detik juga menyertakan panduan ini.
- **Pesan galat yang menuntun.** Kegagalan deteksi LAN, SSH tertutup, dan SSH gagal kini menyebut penyebab yang paling mungkin dan langkah berikutnya.

## Tidak berubah

FOLLOWUP VAD, MIC_GAIN, mode Bluetooth + preset EQ, provisioning Wi-Fi, kata pemicu, rantai boot, model Alexa/Jarvis, dan suara startup dipertahankan persis seperti v1.2.

## Memasang

1. Cocokkan SHA-256 ZIP dengan berkas checksum di GitHub Releases. Ekstrak seluruh folder.
2. Baca README-WINDOWS.txt, lalu jalankan ClovaXiaozhiInstaller.exe. Pilih Test RAM Boot Only.
3. Jalankan Backup Only dan simpan backup terverifikasi dari unit yang sama di luar folder installer. Ikuti pemeriksaan ECC dan identitas unit. Hentikan jika installer menolak penulisan.
4. Untuk perangkat yang sudah memakai edisi ini, pilih Update Firmware. Fresh Install dapat mengganti data dan pengaturan.
5. Setelah boot, dengarkan kode aktivasi 6-digit, lalu aktivasi di https://xiaozhi.me.

## Cakupan uji

Firmware melaporkan versi 1.2.1 melalui /etc/clova-release. Klien ARM64 memuat aset suara Dewi untuk lead-in "Kode aktivasi Clova adalah" dan digit 0-9, semuanya 48 kHz stereo 16-bit.

Pengujian otomatis mencakup: unit test klien (perakitan audio aktivasi, pemetaan digit, perintah ulang lewat tombol O), unit test installer (pemilihan host tanpa IP tetap, teks status aktivasi, kondisi diagnostik USB Boot Mode, larangan ketergantungan ssh/scp/plink), `go vet` Windows, build `.exe` reprodusibel, dan audit paket rilis.

Belum diuji pada perangkat fisik: kualitas akustik pembacaan kode di speaker, dan alur pemasangan penuh dari Windows ke NAND.

Ambang FOLLOWUP memakai RMS 80, pengali derau 1,7 dan rasio suara minimal 0,38 selama tiga frame (180 ms). Gain mikrofon tetap 2,5. Batas sesi tanpa aktivitas valid tetap 30 detik.

## Atribusi

Lihat LICENSES.txt. Proyek MNIROY-Clova-Xiaozhi dibahas sebagai referensi bring-up perangkat dan captive portal pada `docs/MNIROY-UPSTREAM-AUDIT.md`; tidak ada kode atau aset MNIROY yang didistribusikan ulang di paket ini.
