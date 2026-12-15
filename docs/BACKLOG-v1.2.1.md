# Backlog v1.2.1 — User Experience & Compatibility Update

Baseline: `v1.2` (`96916c8`). Branch: `dev/v1.2.1-ux-compatibility`.
Aturan tetap: tidak ada merge ke `main`, tidak ada tulis NAND, tidak ada flash, tidak ada
reboot perangkat, tidak ada publikasi GitHub Releases sebelum uji perangkat nyata dan
persetujuan pemilik. Fitur stabil (FOLLOWUP VAD, MIC_GAIN, Bluetooth, provisioning Wi-Fi,
kata pemicu) tidak disentuh.

## Selesai

| # | Item | Bukti |
|---|---|---|
| 1 | **Suara aktivasi.** Kode 6-digit dibacakan otomatis saat boot dengan suara Dewi, dari aset PCM tertanam (48 kHz stereo 16-bit), tanpa server TTS. | `core-firmware/client/activation_voice.go`, `actvoice/lead.pcm` + `d0..d9.pcm`, `activation_voice_test.go` (3 test PASS) |
| 2 | **Putar ulang kode lewat tombol O.** Saat perangkat belum teraktivasi, O membacakan ulang kode, bukan membuka sesi. | `main.go` blok `btnOCh` |
| 3 | **Installer menampilkan kode aktivasi** dengan tombol "Salin Kode" dan "Buka xiaozhi.me". | `app_windows.go` bagian 4, `copyToClipboard`, `openURL` |
| 4 | **Tanpa IP tetap.** Pemilihan host memakai `landiscover.PreferredHostIP` (SSH terbuka lebih dulu). | `lan.go`, `lan_test.go` |
| 5 | **Diagnostik USB Boot Mode** dalam bahasa manusia + panduan, juga pada pesan habis waktu 120 detik. | `internal/usb/diagnostic.go`, `runner.go usbBootModeHint` |
| 6 | **Pesan galat menuntun** untuk deteksi LAN, SSH tertutup, SSH gagal. | `app_windows.go` |
| 7 | **SSH native terverifikasi.** Test menolak `ssh.exe`/`scp.exe`/`plink`/`pscp`/`winscp`/`sshpass` di sumber dan di biner. | `nativeonly_test.go`, `audit_release_package.py` |
| 8 | **Mekanisme rilis bersih.** Satu sumber versi (`edition.go`), audit & packaging membaca versi dari nama paket / `edition.go`; skrip `package_v12.py` yang menulis ulang sumber diam-diam digantikan `package_release.py`. | `scripts/` |
| 9 | **Atribusi MNIROY** ditambahkan, tanpa menyalin kode/aset. | `LICENSES.md`, `docs/MNIROY-UPSTREAM-AUDIT.md` |
| 10 | **Aset suara ikut ter-commit** (`.gitignore` negation) agar clone bersih tetap bisa build. | `.gitignore` |

## Menunggu perangkat nyata (belum boleh dipromosikan ke stabil)

| # | Item | Kenapa tertunda |
|---|---|---|
| A | Uji akustik pembacaan kode aktivasi di speaker (volume, kejelasan digit, jeda 260/420 ms) | butuh speaker fisik; belum ada flash/reboot |
| B | Alur pemasangan penuh Windows → NAND | belum pernah diuji di perangkat (warisan v1.2) |
| C | Retry STA Wi-Fi berjenjang + backoff OTA dengan resync jam (ide upstream MNIROY v2.0.2) | perlu uji perangkat; belum terbukti kita punya bug penghapusan kredensial |
| D | Perbaikan STT hilang pada wake/follow-up pertama (satu sesi lapangan RC2) | belum tereproduksi |
| E | Arsip filesystem `mtd1-system-backup.tar.gz` untuk Clova #2 | perangkat OOM saat `tar` rootfs hidup; harus dibuat per-direktori setelah power cycle |
| F | `mtd0` hanya terbaca 196 KB dari 2 MB | driver NAND Amlogic menolak baca lanjut; bootloader dilindungi installer |

## Temuan yang harus ditutup sebelum publikasi

| # | Item | Rujukan |
|---|---|---|
| G | Perbaiki klausa `LICENSES.md` yang salah ("tidak menyertakan kunci privat") | `BASE-FIRMWARE-PROVENANCE-AUDIT.md` §2e, §4.1 |
| H | Atribusi pohon firmware vendor LG/Naver/LinkPlay (`system/workdir/**`, 45,9 MiB) | §2c, §4.2 |
| I | Evaluasi hapus `stunnel.pem`, `ble_local_keys`, `etc/dhcpcd.secret` dari paket publik; kunci yang sudah terbit dianggap bocor | §2d, §4.4 |
| J | Atribusi Mozilla CA bundle (MPL-2.0) | §2b, §4.3 |
| K | Perluas `build_public_rootfs.py` dengan daftar blokir material vendor/rahasia | §4.5 |

## Tidak diadopsi dari upstream

- Captive portal MNIROY (sandi tetap `12345678`, tanpa nonce) — implementasi kita lebih ketat.
- Rantai Python + pyusb + libusb + OpenSSH eksternal — sudah kita hapus.
- Firmware HA Voice (ESPHome) — di luar lingkup produk.
