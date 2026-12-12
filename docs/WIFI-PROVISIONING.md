# Wi-Fi provisioning eksperimental

## Perilaku

- Tekan singkat Mute untuk mengubah status mute saat tombol dilepas. Tahan Mute selama lima detik untuk membuka provisioning tanpa mengubah status mute. Wizard memakai event `EV_KEY 112` dan berjalan meski klien Xiaozhi belum berhasil OTA. Tombol O, volume, dan Bluetooth tetap ditangani klien.
- Jika tidak ada profil yang mendapat koneksi selama 60 detik, perangkat membuka AP. LED biru berkedip selama AP aktif. Panduan suara Indonesia menyebut empat angka terakhir nama `Clova-Setup-xxxx` dan sandi sementara yang dibuat untuk sesi tersebut. Sambungkan HP ke AP dan buka portal captive atau `http://192.168.4.1/`.
- Pilih hasil scan atau masukkan SSID manual. Portal mendukung jaringan terbuka dan WPA2-PSK. Perangkat menutup AP sebentar, mencoba asosiasi dan DHCP, lalu menyimpan kandidat yang mendapat alamat serta rute default. Kegagalan membuka kembali AP dengan sandi yang sama. Batal atau batas sesi lima menit mengembalikan perangkat ke percobaan STA.
- Profil baru disimpan atomik di `/etc/xiaozhi/wifi-profiles.json` (mode `0600`). Hingga delapan profil baru dapat disimpan. Blok dari `wpa_clova.conf` tetap dipakai dan file tersebut tetap utuh. Pengelola Wi-Fi tidak menulis config Xiaozhi, identitas, aktivasi, Genius, wake word, atau pairing Bluetooth.
- Portal berjalan dengan UID/GID tanpa hak administratif. Socket HTTP terikat ke `wlan0`. Gate IPv4 dan IPv6 dipasang sebelum AP. Firefox/Chrome/Safari bisa membuka alamat manual jika deteksi otomatis tidak muncul. Panduan lokal memakai WAV dengan suara Indonesia hasil eSpeak NG.

## Verifikasi sebelum implementasi

Pada kernel NAND 4.9.68, pembacaan pasif `adc_keypad` di Clova #1 menerima `EV_KEY 112` dengan nilai 1 (tekan) dan 0 (lepas). Driver `bcmsdh_sdmmc` melalui `iw phy` mengiklankan mode AP dan `start_ap`. Dump scan kernel dan control socket supplicant mengembalikan entri scan tersimpan. Kernel mengaktifkan filter IP dan IPv6 beserta xtables match `comment`. Verifikasi ini membaca status perangkat; uji AP aktif dan radio belum dijalankan.

## Build internal

- Build `./cmd/clova-wifi` dan aplikasi dari `core-firmware/client` untuk Linux ARM64.
- Hasilkan WAV dengan `python3 core-firmware/builder/build_wifi_voice.py <direktori-keluaran>`. Perintah ini menggunakan `espeak-ng` dan `ffmpeg` pada mesin build.
- Builder lab menerima `--wifi-bin`, `--wifi-firewall-bin` dan `--wifi-voice-dir`. Gunakan multicall ARM64 iptables legacy yang mendukung IPv4 dan IPv6. Build lab mematikan startup `S42wifi` vendor agar hanya ada satu pemilik antarmuka. Bila pemeriksaan firewall gagal, supervisor menggunakan jalur STA lama.
- Paket lab berisi rootfs bersih untuk pengujian terisolasi. Package ini bukan mekanisme update perangkat harian. Update perangkat yang sudah diprovisi harus mempertahankan filesystem konfigurasi aktif dan opsi wake word masing-masing.

## Bunyi startup

Ambil `system/workdir/misc/Voice-prompt/kr/b_bootUp.mp3` dari arsip rootfs vendor. Aset pada arsip MNIROY dan snapshot NAND yang diperiksa memiliki SHA256 `72386d6d861409e1f10cd8a7519de14298edc51fbb3014da2910052b2f710941`. Konversi ke WAV PCM 16-bit stereo 48 kHz dan berikan kepada builder lewat `--startup-chime`, atau pasang di `/opt/xiaozhi/sounds/startup.wav` pada overlay lab. Supervisor memutarnya setelah audio siap sebelum memulai aplikasi dan pemeriksaan OTA. Penanda di tmpfs menahan pemutaran ulang selama boot yang sama.

## Kriteria uji lab

Sebelum rollout, uji dua HP, DHCP/DNS captive, koneksi ulang setelah sandi salah, perpindahan profil, durasi 60 detik/5 menit pada perangkat, tombol bersamaan dan indikator audio/LED. Verifikasi isolasi IPv4 dan IPv6, termasuk akses SSH dan layanan lokal dari AP. Uji reboot atau putus daya saat pengujian kandidat dan pastikan profil lama masih berlaku. Setelah perangkat kembali STA, periksa audio, Bluetooth, fungsi tombol, wake word, aktivasi Xiaozhi dan Genius MCP.
