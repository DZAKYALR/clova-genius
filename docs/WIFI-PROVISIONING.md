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

## Server OTA (opsional)

Portal punya kolom **Server OTA (opsional)** dengan tombol **Simpan server** tersendiri, jadi pengguna bisa berpindah server tanpa mengetik ulang sandi Wi-Fi.

- Kosong = server bawaan Xiaozhi.me (`https://api.tenclass.net/xiaozhi/ota/`).
- Terisi = URL OTA milik pengguna. Nilai tersimpan ditampilkan kembali saat portal dibuka lagi.
- Dikosongkan lalu disimpan = kembali ke server bawaan (berkas dihapus).
- Perubahan server **tidak** mengubah Wi-Fi, dan perubahan Wi-Fi **tidak** mengubah server.

Penyimpanan:

- Endpoint ditulis ke `/etc/xiaozhi/server.json` (mode 0600, root, ditulis atomik oleh manajer `clova-wifi` yang berjalan sebagai root). Berkas terpisah ini sengaja dipakai agar `/etc/xiaozhi/config.json` — yang memuat Genius MCP dan Device Plane — tidak pernah ditulis ulang oleh portal.
- Klien membaca `server.json` **setelah** `config.json`. Bila ada, `ota_url` dari berkas itu dipakai dan `WSURL` dari `config.json` diabaikan, supaya `ws_url` lama tidak menyematkan perangkat ke server sebelumnya.
- Identitas perangkat (`/etc/xiaozhi/device_id`, `client-id`) tidak pernah disentuh. Saat server berganti, `/tmp/xiaozhi-activation.json` yang sudah basi dihapus; klien lalu OTA ulang ke server baru dan menampilkan kode aktivasi baru bila server itu belum mengenal perangkat.

Validasi:

- Diperiksa **secara sintaksis** saja saat portal aktif: skema `http`/`https`, host wajib ada, tanpa kredensial di URL, tanpa `#`, panjang ≤ 200, hanya karakter ASCII tercetak. Uji endpoint sungguhan baru bisa dilakukan setelah perangkat tersambung sebagai STA.
- `https://` selalu dipakai dengan verifikasi sertifikat penuh. `http://` hanya diizinkan untuk host loopback, privat, atau link-local (server sendiri di LAN); `http://` ke host publik ditolak agar token aktivasi tidak dikirim terbuka.
- `loadClovaConfig` di klien mengulang pemeriksaan yang sama sebelum memakai berkas.

## Kata pemicu (wake word)

Portal punya pilihan **Kata pemicu (wake word)** dengan tombol **Simpan kata pemicu** tersendiri, dengan pola yang sama seperti Server OTA: hotspot tetap hidup dan halaman dimuat ulang di tempat.

- Pilihan: **Alexa** (bawaan) dan **Jarvis** ("Hey Jarvis").
- Hanya **satu model** yang dimuat oleh mesin microWakeWord yang sudah ada (`/opt/mww/bin/kws_stdin`), jadi CPU dan RAM tidak bertambah saat model kedua ikut dipasang.
- Berpindah kata pemicu **tidak** perlu flash ulang, tidak perlu mengetik ulang sandi Wi-Fi, dan tidak mengaktifkan ulang Xiaozhi.
- Pilihan disimpan di `/etc/xiaozhi/wakeword.json` (mode 0600, root). Berkas terpisah ini dipakai agar `config.json` tidak pernah ditulis ulang. Bawaan (Alexa) diwakili oleh **tidak adanya berkas**, sehingga "kembali ke bawaan" tidak meninggalkan sisa.
- Klien membaca berkas itu di `loadClovaConfig`, lalu `resolveWakeWordSpec` memilih satu model. Nama yang tidak dikenal atau berkas model yang hilang **tidak pernah** dimuat: klien jatuh kembali ke Alexa dan mencetak alasannya (`[KWS] Model kustom tidak ditemukan -> fallback otomatis ke Alexa`).
- Nilai `cutoff` dan `window` diambil dari `/opt/mww/model/<nama>.json`, jadi Jarvis memakai `probability_cutoff` miliknya sendiri (`0.9`), bukan nilai Alexa. Berkas ini adalah satu-satunya tombol kalibrasi: mengubahnya langsung berlaku pada sambungan berikutnya, tanpa flash ulang. Lihat `docs/WAKE-WORD-CALIBRATION.md`.
- Windows Installer punya pilihan yang sama dan menulis berkas yang sama, sehingga hasilnya konsisten tanpa reflash.

**Penyimpanan dibuktikan, bukan diasumsikan.** Manager menjawab permintaan simpan dengan nilai yang ia **baca kembali dari berkas**, dan portal membandingkannya dengan yang diminta. Bila berkas tidak berubah, portal menampilkan galat ("Kata pemicu tidak tersimpan di perangkat."), bukan pesan hijau. Manager yang tidak menjawab juga tidak dianggap berhasil. `writeFileAtomic` menyinkronkan direktori setelah `rename`, sehingga putus daya tepat setelah menyimpan tidak bisa menghilangkan pengaturan yang baru dikonfirmasi.

Validasi: portal dan installer hanya menerima model yang benar-benar dikirim di `/opt/mww/model`. Nama lain (mis. `jason`) ditolak dengan pesan galat, bukan ditulis diam-diam.

## Bunyi startup

Perangkat ini memutar `startup_chime_and_welcome.pcm` dari dalam klien Go (sekali per cold boot, penanda di tmpfs). Supervisor **tidak** lagi memutar `startup.wav` sendiri, supaya bunyi tidak dobel. Aset vendor `kr/b_bootUp.mp3` (SHA256 `72386d6d861409e1f10cd8a7519de14298edc51fbb3014da2910052b2f710941`) tetap tersedia lewat `--startup-chime` untuk build lain.

## Kriteria uji

Sebelum rollout, uji dua HP, DHCP/DNS captive, koneksi ulang setelah sandi salah, perpindahan profil, durasi 60 detik/5 menit pada perangkat, tombol bersamaan dan indikator audio/LED. Verifikasi isolasi IPv4 dan IPv6, termasuk akses SSH dan layanan lokal dari AP. Uji reboot atau putus daya saat pengujian kandidat dan pastikan profil lama masih berlaku. Setelah perangkat kembali STA, periksa audio, Bluetooth, fungsi tombol, wake word, aktivasi Xiaozhi dan Genius MCP.

Untuk kata pemicu: pilih Jarvis di portal, pastikan penyimpanan kata pemicu tidak meminta sandi Wi-Fi, lalu ucapkan "Hey Jarvis" setelah perangkat tersambung kembali. Buka ulang portal (pilihan harus tetap Jarvis), lalu cold boot dan ulangi — pilihan harus bertahan. Terakhir kembali ke Alexa dan pastikan "Alexa" berfungsi lagi.

## Diagnosis cepat

- **"Sesi portal tidak valid" di HP.** Periksa `Sec-Fetch-Site`/`Origin` yang dikirim HP. Hanya origin asing eksplisit yang boleh ditolak; `Origin: null` dan `Sec-Fetch-Site: cross-site` harus diterima. `go test -run TestPortalAcceptsAndroidCaptivePortalPost ./cmd/clova-wifi` menutup regresi ini.
- **Server OTA ditolak.** Pesan galat menyebut alasannya. `http://` ke host publik memang ditolak; pakai `https://`. `go test -run 'TestServerURL|TestServerConfig|TestPortalSavesServer|TestPortalRejectsUnusable' ./cmd/clova-wifi` menutup regresi ini.
- **Perangkat tetap menyambung ke server lama.** Periksa `/etc/xiaozhi/server.json` dan baris `[OTA] Menghubungi …` di log klien. Bila `server.json` ada, `ws_url` di `config.json` sengaja diabaikan.
- **Kata pemicu tidak berubah.** Periksa `/etc/xiaozhi/wakeword.json` dan baris `[KWS] Wake word lokal aktif (…)` di log klien. Baris `[KWS] Model kustom tidak ditemukan` berarti berkas `/opt/mww/model/<nama>.tflite` hilang. `go test -run 'WakeWord' ./...` menutup regresi ini.
- **Portal bilang "Kata pemicu tidak tersimpan di perangkat."** Manager menulis berkas tetapi hasil baca-ulang tidak sama dengan yang diminta. Periksa `/etc/xiaozhi/wakeword.json` dan baris `Provisioning: stored wake word reads back as "…"` di `/tmp/clova-wifi.log`. Pesan ini sengaja muncul alih-alih pesan hijau: pengaturan yang tidak sampai ke flash tidak boleh dilaporkan berhasil.
- **Jarvis sulit terpicu.** Bukan lagi masalah `cutoff` bawaan. Ukur ulang dengan telemetri: `: > /etc/xiaozhi/kws-report`, lalu restart; setiap ucapan mencetak `[MWW] PEAK=…` di `/tmp/kws-mww.log` dan deteksi mencetak `prob=…`. PEAK yang jauh di bawah `cutoff` berarti gain atau jarak mikrofon; hapus penanda setelah selesai. Lihat `docs/WAKE-WORD-CALIBRATION.md`.
- **Panduan suara terdengar seperti chipmunk.** Format WAV salah. Jalankan `clova-wifi check`; ia menolak apa pun yang bukan 48 kHz stereo 16-bit. Ukur juga durasi putar: `start.wav` harus ≈8,6 detik, bukan ≈5,2 detik.
- **Kandidat gagal padahal sandi benar.** Lihat `/tmp/clova-wifi.log`; baris `station test failed (wpa_state=…)` memuat ringkasan supplicant. Bandingkan blok `network={…}` dengan `wpa_clova.conf` yang sudah terbukti (`key_mgmt=WPA-PSK`, tanpa `proto`/`pairwise`).
