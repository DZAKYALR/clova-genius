# Wi-Fi provisioning Clova ON+ (v1.1 — Clova #1)

## Perilaku

- Tekan singkat Mute untuk mengubah status mute saat tombol dilepas. Tahan Mute selama lima detik untuk membuka provisioning tanpa mengubah status mute. Wizard memakai event `EV_KEY 112` dan berjalan meski klien Xiaozhi belum berhasil OTA. Tombol O, volume, dan Bluetooth tetap ditangani klien.
- Jika tidak ada profil yang mendapat koneksi selama 60 detik, perangkat membuka AP. LED biru berkedip selama AP aktif. Panduan suara Indonesia menyebut empat angka terakhir nama `Clova-Setup-xxxx`. Sambungkan HP ke AP tersebut (tanpa sandi) dan buka portal captive atau `http://192.168.4.1/`.
- Portal menampilkan daftar hasil scan terurut dari sinyal terkuat sebagai **tombol yang bisa diketuk**: mengetuk satu jaringan mengisi kolom SSID otomatis dan mencentang "jaringan terbuka" bila perlu, lalu memindahkan fokus ke kolom sandi. SSID manual tetap bisa diketik untuk jaringan tersembunyi. Portal mendukung jaringan terbuka dan WPA2-PSK. Perangkat menutup AP sebentar, mencoba asosiasi dan DHCP, lalu menyimpan kandidat yang mendapat alamat serta rute default. Kegagalan membuka kembali AP dengan SSID yang sama. Batal atau batas sesi lima menit mengembalikan perangkat ke percobaan STA dengan profil sebelumnya.
- Profil baru disimpan atomik di `/etc/xiaozhi/wifi-profiles.json` (mode `0600`). Hingga delapan profil baru dapat disimpan. Blok dari `wpa_clova.conf` tetap dipakai dan file tersebut tetap utuh. Pengelola Wi-Fi tidak menulis config Xiaozhi, identitas, aktivasi, Genius, wake word, atau pairing Bluetooth.
- Portal berjalan dengan UID/GID tanpa hak administratif. Socket HTTP terikat ke `wlan0`. Gate IPv4 dan IPv6 dipasang sebelum AP. Firefox/Chrome/Safari bisa membuka alamat manual jika deteksi otomatis tidak muncul.
- **Kompatibilitas HP (Android/iOS).** WebView captive portal Android mengirim POST tanpa `Origin` yang berguna (`Origin: null`) dan menandainya `Sec-Fetch-Site: cross-site`; keduanya pernah ditolak dengan "Sesi portal tidak valid" sehingga tidak ada HP yang bisa menyimpan jaringan. Sekarang hanya origin asing yang eksplisit yang ditolak — proteksi CSRF sebenarnya adalah nonce sekali pakai yang tetap wajib. Halaman memakai CSP `script-src 'nonce-…'` (bukan `unsafe-inline`) untuk skrip pengetuk jaringan.
- **Format audio panduan.** Semua WAV panduan adalah **48 kHz stereo S16_LE**, sama seperti chime startup dan notifikasi Bluetooth yang sudah terbukti. `plughw:0,0` tidak melakukan resample: WAV 16 kHz mono diputar ~1,65× terlalu cepat (terdengar seperti chipmunk). `clova-wifi check` menolak panduan yang bukan 48 kHz stereo 16-bit.

## Alur status

| Kondisi | LED | Suara |
|---|---|---|
| Mencari jaringan tersimpan (maks. 60 dtk) | kuning (supervisor) | — |
| AP aktif, menunggu HP | biru berkedip | "Pengaturan Wi-Fi aktif…" + empat angka |
| Menguji jaringan pilihan | kuning | "Sedang menguji jaringan baru…" |
| Tersimpan | — | "Jaringan Wi-Fi berhasil disimpan." |
| Gagal / sesi ulang | biru berkedip | "Koneksi belum berhasil…" |
| Batas lima menit | kuning | "Waktu pengaturan habis…" |
| Dibatalkan | kuning | "Pengaturan dibatalkan…" |

## Verifikasi sebelum implementasi

Pada kernel NAND 4.9.68, pembacaan pasif `adc_keypad` di Clova #1 menerima `EV_KEY 112` dengan nilai 1 (tekan) dan 0 (lepas). Driver `bcmsdh_sdmmc` melalui `iw phy` mengiklankan mode AP dan `start_ap`. Dump scan kernel dan control socket supplicant mengembalikan entri scan tersimpan. Kernel mengaktifkan filter IP dan IPv6 beserta xtables match `comment`. Verifikasi ini membaca status perangkat.

Peralatan vendor yang tersedia di NAND: `hostapd` 2.11, `dnsmasq` 2.90, `wpa_supplicant`/`wpa_cli`, `iw`, `udhcpc`, dan `aplay`. `iptables`/`ip6tables` tidak ada, sehingga paket ini memasang multicall ARM64 `xtables-legacy-multi` di `/opt/clova-wifi/bin/`. Layanan vendor `S80dnsmasq` gagal start (user `dnsmasq` tidak ada) sehingga tidak berebut port 53.

## Build internal

- Build `./cmd/clova-wifi` dan aplikasi dari `core-firmware/client` untuk Linux ARM64.
- WAV sudah tersedia di `core-firmware/wifi-voice` (suara Dewi, **48 kHz stereo S16_LE**). `python3 core-firmware/builder/build_wifi_voice.py <direktori-keluaran>` menyalinnya, dan hanya memakai `espeak-ng` + `ffmpeg` bila direktori tersebut tidak ada (juga 48 kHz stereo). Jangan mengubah laju atau jumlah kanal: `plughw:0,0` tidak melakukan resample dan panduan akan terdengar terlalu cepat.
- Builder lab menerima `--wifi-bin`, `--wifi-firewall-bin` dan `--wifi-voice-dir`. Gunakan multicall ARM64 iptables legacy yang mendukung IPv4 dan IPv6.

## Bunyi startup

Perangkat ini memutar `startup_chime_and_welcome.pcm` dari dalam klien Go (sekali per cold boot, penanda di tmpfs). Supervisor **tidak** lagi memutar `startup.wav` sendiri, supaya bunyi tidak dobel. Aset vendor `kr/b_bootUp.mp3` (SHA256 `72386d6d861409e1f10cd8a7519de14298edc51fbb3014da2910052b2f710941`) tetap tersedia lewat `--startup-chime` untuk build lain.

## Kriteria uji

Sebelum rollout, uji dua HP, DHCP/DNS captive, koneksi ulang setelah sandi salah, perpindahan profil, durasi 60 detik/5 menit pada perangkat, tombol bersamaan dan indikator audio/LED. Verifikasi isolasi IPv4 dan IPv6, termasuk akses SSH dan layanan lokal dari AP. Uji reboot atau putus daya saat pengujian kandidat dan pastikan profil lama masih berlaku. Setelah perangkat kembali STA, periksa audio, Bluetooth, fungsi tombol, wake word, aktivasi Xiaozhi dan Genius MCP.

## Diagnosis cepat

- **"Sesi portal tidak valid" di HP.** Periksa `Sec-Fetch-Site`/`Origin` yang dikirim HP. Hanya origin asing eksplisit yang boleh ditolak; `Origin: null` dan `Sec-Fetch-Site: cross-site` harus diterima. `go test -run TestPortalAcceptsAndroidCaptivePortalPost ./cmd/clova-wifi` menutup regresi ini.
- **Panduan suara terdengar seperti chipmunk.** Format WAV salah. Jalankan `clova-wifi check`; ia menolak apa pun yang bukan 48 kHz stereo 16-bit. Ukur juga durasi putar: `start.wav` harus ≈8,6 detik, bukan ≈5,2 detik.
- **Kandidat gagal padahal sandi benar.** Lihat `/tmp/clova-wifi.log`; baris `station test failed (wpa_state=…)` memuat ringkasan supplicant. Bandingkan blok `network={…}` dengan `wpa_clova.conf` yang sudah terbukti (`key_mgmt=WPA-PSK`, tanpa `proto`/`pairwise`).
