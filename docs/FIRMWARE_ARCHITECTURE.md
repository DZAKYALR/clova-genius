# Blueprint Arsitektur Firmware — v1.1

Dokumen ini menjelaskan apa yang berjalan **di dalam Clova ON+** setelah boot,
berkas apa yang dimiliki siapa, dan di mana batas antara firmware beku v1.1 dan
bagian yang masih boleh berubah.

Peta besar: [`ARCHITECTURE.md`](ARCHITECTURE.md) ·
Aturan keselamatan: [`SAFETY_RULES.md`](SAFETY_RULES.md) ·
Portal Wi-Fi: [`WIFI-PROVISIONING.md`](WIFI-PROVISIONING.md) ·
Kalibrasi kata pemicu: [`WAKE-WORD-CALIBRATION.md`](WAKE-WORD-CALIBRATION.md)

> **Firmware v1.1 sudah beku** (tag `v1.1-clova1-final-20261212`, commit
> `30aa504`). Rootfs `83b6e6e8…`. Tidak ada fitur atau perubahan firmware lagi
> pada siklus ini; sisa pekerjaan adalah installer. Rencana v1.2 ada di
> [`ROADMAP.md`](ROADMAP.md).

---

## 1. Susunan proses saat boot

```text
kernel 4.9.68 (vendor, NAND)
  └─ init
       ├─ S42wifi            → driver wlan0 + mode station
       ├─ S55dropbear        → SSH (hanya bila pengguna mengaktifkannya)
       └─ S99xiaozhi         → supervisor tunggal
            ├─ clova-wifi <run>        manager Wi-Fi + AP + portal
            ├─ clova-xiaozhi-v2        klien percakapan
            │    └─ kws_stdin          (proses anak; satu model saja)
            └─ clova-led               (dipanggil untuk animasi LED)
```

`S99xiaozhi` adalah **supervisor**: ia mengaktifkan amplifier speaker (GPIO),
memastikan `wlan0` naik, menjalankan manager Wi-Fi, lalu menjalankan klien dan
memantaunya. Karena itu hanya boleh ada **satu** supervisor — `stop` menunggu
supervisor lama benar-benar berhenti sebelum yang baru mulai, supaya dua manager
tidak berebut `wlan0` (bug yang ditemukan dan diperbaiki pada FASE 2).

---

## 2. Klien percakapan — `clova-xiaozhi-v2`

Binary Go statis arm64. Hash rilis: `b4a6797bad1a627e29ed6ea84bc5b2ed920b89b1cc5b181e03cc660c96d4bdb6`.

### 2.1 State machine

```go
StateStandby → StateGreeting → StateListening → StateProcessing
             → StateSpeaking → StateFollowUp → StateGoodbye
                                ↘ StateMediaPlaying
                                ↘ StateBluetooth
```

- WebSocket ke Tenclass dibuka **on-demand** hanya saat sesi aktif (tanpa beep
  berkala), ditutup bersih saat kembali standby.
- VAD adaptif: bandpass forman 300–3000 Hz + residual hiss >3000 Hz + zero-crossing
  rate, dengan `voiceFloor` adaptif — sensitif pada suara pelan, tahan terhadap
  hujan/kipas/echo speaker.
- Idle 30 detik dipisahkan dari pemicu kosong, sehingga kebisingan tidak pernah
  memperpanjang sesi.
- Watchdog progres (`stt`/`mcp`/`llm`) supaya panggilan MCP panjang tidak
  dianggap timeout.

### 2.2 Yang dimiliki klien

| Berkas | Baca | Tulis |
| --- | --- | --- |
| `/etc/clova-release` | ✔ (`CLOVA_VERSION` untuk banner boot) | ✘ |
| `/etc/xiaozhi/config.json` | ✔ (Device Plane, MCP) | ✘ |
| `/etc/xiaozhi/server.json` | ✔ (override server OTA) | ✘ |
| `/etc/xiaozhi/wakeword.json` | ✔ (pilihan model) | ✘ |
| `/etc/xiaozhi/device_id`, `/etc/xiaozhi/client-id` | ✔ | ✔ (hanya bila belum ada) |
| `/etc/xiaozhi/volume` | ✔ | ✔ (tombol `+`/`-`) |
| `/opt/mww/model/<nama>.{json,tflite}` | ✔ | ✘ |
| `/opt/xiaozhi/sounds/{greet,goodbye}.raw` | ✔ | ✘ |
| `/tmp/xiaozhi-activation.json` | ✔ | ✔ (hilang saat reboot) |

### 2.3 On-device MCP

Tujuh tool fisik yang diekspos ke Tenclass: `self.audio_speaker.set_volume`,
`self.audio_speaker.adjust_volume`, `self.bluetooth.set_mode`,
`self.media.pause/resume/stop`, `self.get_device_status`.

### 2.4 Device Plane (opsional)

Nonaktif secara default. Bila `device_plane_ws_url` diisi di
`/etc/xiaozhi/config.json`, klien membuka WebSocket persisten untuk pemutaran
radio/musik jarak jauh. `ogg_media.go` melakukan demux Ogg/Opus murni Go →
`opus2pcm` → **AudioMixer** dengan ducking ala speaker pintar (100 % → 12 % saat AI bicara →
0 % saat mendengar → kembali 100 %).

**Genius adalah integrasi opsional, bukan bawaan.** Paket rilis tidak memuat satu
pun URL, token, atau kredensial Genius: `device_plane_ws_url` kosong (bawaan)
membuat `Enabled()` bernilai `false` dan klien mencetak
`Optional Device Plane nonaktif (mode standar Xiaozhi / xiaozhi.me)` — tidak ada
koneksi yang dibuka. Hanya 7 tool fisik yang diekspos lewat MCP perangkat;
pemutar URL hanya dapat dijangkau lewat pesan `media.play_url` dari Device Plane.

**Device Plane tidak punya autentikasi sendiri.** `connectAndServe` melakukan dial
hanya dengan header `User-Agent` dan `Device-Id` — **tidak ada header autentikasi**;
**URL WebSocket adalah satu-satunya rahasia**. Siapa pun yang mengetahui URL itu
dapat mengirim perintah ke perangkat. Karena itu URL Device Plane harus
diperlakukan seperti kredensial (jangan di-commit, jangan dibagikan), dan server
sisi penerima wajib memverifikasi klien sendiri.

**Sejak `1.1.0-rc` (2026-12-13), klien tidak lagi mencatat URL atau token.**
Sebelumnya klien mencetak `[GENIUS] Terhubung ke Device Plane (<URL>)`, dan
`S99xiaozhi` mengalihkan seluruh keluaran klien ke `/tmp/xiaozhi-live.log`, jadi
token yang ditaruh sebagai query string ikut tertulis di log. Sekarang:

- **Token terpisah dari URL.** Isi `device_plane_token` di
  `/etc/xiaozhi/config.json` (atau `CLOVA_DEVICE_PLANE_TOKEN` /
  `GENIUS_DEVICE_TOKEN`); klien mengirimnya sebagai `Authorization: Bearer`.
- **Konfigurasi lama tetap bekerja.** Bila `device_plane_ws_url` sudah memuat
  `?token=…`, URL itu tetap didial apa adanya, sehingga server yang membaca token
  dari query string tidak perlu diubah.
- **Tidak ada URL, token, atau kredensial di log.** Baris sukses hanya mencetak
  `scheme://host/path` (query dan userinfo dibuang), dan baris reconnect
  dibersihkan sehingga galat dial maupun galat parse tidak membocorkan token.

Perbaikan ini **diuji offline saja** (unit test, build reproducibel, audit paket);
belum ada perangkat yang di-flash dengan klien ini. Sampai itu terjadi, tetap
perlakukan `/tmp/xiaozhi-live.log` seperti kredensial pada perangkat yang
menjalankan klien lama (`b4a6797b…`).

#### 2.4.1 Rekomendasi bila Anda menjalankan Device Plane sendiri

Bagian ini untuk pengguna yang mengaktifkan Device Plane dan menjalankan
servernya sendiri. Kalau Anda memakai mode standar Xiaozhi (`device_plane_ws_url`
kosong), tidak ada yang perlu dilakukan.

1. **Verifikasi klien di server, jangan andalkan kerahasiaan URL.** URL bisa
   bocor lewat log proxy, riwayat shell, atau screenshot. Server harus meminta
   kredensial **per perangkat** — bukan satu token global — dan menolak klien
   yang tidak membawanya. Token per perangkat juga membuat satu perangkat yang
   bocor tidak membahayakan perangkat lain.
2. **Kirim token lewat header, bukan URL.** Pada `1.1.0-rc` ke atas, isi
   `device_plane_token` di `/etc/xiaozhi/config.json`; klien mengirimnya sebagai
   `Authorization: Bearer <rahasia>`, sehingga token tidak pernah muncul di URL
   maupun di log. Server yang lebih lama masih bisa memakai query string —
   `wss://server-anda.example/device/ws?token=<rahasia>` tetap didial apa adanya —
   tetapi jalur itu menaruh rahasia di URL, jadi pakailah header bila bisa.
   **Jangan pernah mencatat token ke log** — termasuk access log: redaksi query
   string wajib.
3. **Jangan pernah mengarahkan seluruh hostname ke API internal server.**
   Autentikasi berbasis "permintaan datang dari localhost" **tidak berlaku**
   begitu ada tunnel/reverse proxy: cloudflared dan proxy lain menyambung ulang
   dari `127.0.0.1`, sehingga setiap permintaan dari internet terlihat lokal.
   Batasi rute ke path yang benar-benar dipakai perangkat (`/device/ws`,
   `/media/stream/...`), dan sisanya kembalikan 404 — jangan pernah meneruskan
   `/local/*`, `/api/internal/*`, atau UI admin ke internet.
4. **Jangan mengandalkan header proxy sebagai pengaman.** Header seperti
   `X-Forwarded-For` bisa hilang di jalur proxy berlapis. Kalau dipakai, posisinya
   adalah **penolakan tambahan** ("permintaan ini diteruskan, jadi bukan lokal"),
   bukan sumber kepercayaan.
5. **Proteksi UI admin.** Portal/UI manajemen harus punya autentikasi sendiri
   (token operator atau login), dan idealnya juga berada di belakang lapisan
   login di edge (mis. Cloudflare Access). Membind ke `127.0.0.1` saja bukan
   kontrol keamanan bila UI itu dipublikasikan lewat tunnel.
6. **Jangan arahkan `device_plane_ws_url` ke server yang tidak Anda kendalikan.**
   Server itu dapat mengirim `media.play_url` — yaitu memutar audio apa pun di
   speaker Anda — dan melihat seluruh metadata `hello` perangkat.

### 2.5 Ikatan akun Xiaozhi tidak dilepas oleh Fresh Install

Identitas perangkat (*Device-Id*) diturunkan dari **MAC `wlan0`**, dan MAC tidak
berubah saat reflash. Akibatnya perangkat yang **sudah pernah diaktivasi** akan
tersambung kembali ke akun `xiaozhi.me` yang sama setelah Fresh Install, termasuk
MCP Endpoint/plugin yang sudah terpasang di akun itu. Perangkat yang belum pernah
diaktivasi selalu memakai akun pengguna sendiri, dan paket rilis tetap bebas
kredensial. Untuk memindah-tangan perangkat, lepaskan dulu dari akun `xiaozhi.me`
(dan MCP Endpoint-nya) — Fresh Install sendiri tidak melakukannya.

---

## 3. Engine kata pemicu — `kws_stdin`

- Wrapper microWakeWord (`core-firmware/kws/kws_stdin.cpp`), hash rilis
  `859a969b8555fe79b729aaa2e2f7e2ad46a33546ab3cbf12cd3e66b169439069`.
- Dijalankan oleh klien dengan loader `ld-linux-aarch64.so.1` dari `/opt/mww/lib`.
- **Hanya satu model dimuat** pada satu waktu: `resolveWakeWordSpec` memilih satu
  `.tflite` dan menyerahkan hanya jalur itu, sehingga CPU dan RAM tetap datar.
- Cutoff dan window dibaca **saat runtime** dari `/opt/mww/model/<nama>.json`:

  | Model | Cutoff | Catatan |
  | --- | --- | --- |
  | `alexa` | 0.90 | bawaan; tidak diubah |
  | `jarvis` | 0.90 | diturunkan dari 0.97 upstream; lihat kalibrasi |

- Nama model yang tidak dikirim (atau berkasnya hilang) **tidak pernah dimuat** —
  klien jatuh kembali ke Alexa dan mencatat alasannya.
- Telemetri kalibrasi (`[MWW] PEAK=…`) bersifat **opt-in** lewat
  `/etc/xiaozhi/kws-report`; tanpa penanda itu outputnya byte-identical dengan
  build biasa.

---

## 4. Manager Wi-Fi + portal — `clova-wifi`

Binary Go statis arm64. Hash rilis: `621996736161df6762690ece1b92fdfe3fd6ace93b482709df0c2edfa40660a9`.

### 4.1 Perilaku

| Aksi | Hasil |
| --- | --- |
| Tahan **Mute 5 detik** | AP terbuka `Clova-Setup-NNNN` + captive portal `192.168.4.1` |
| Tekan Mute singkat | toggle mute seperti biasa (saat tombol dilepas) |
| 60 detik tanpa jaringan tersimpan | AP terbuka otomatis |
| 5 menit tanpa aktivitas | sesi ditutup, kembali ke station |

LED biru berkedip selama AP hidup. Prompt suara memakai **suara Dewi**
(48 kHz stereo S16_LE, `core-firmware/wifi-voice`, 16 berkas).

### 4.2 Subcommand

| Perintah | Fungsi |
| --- | --- |
| `clova-wifi` | jalankan manager (mode station ↔ AP) |
| `clova-wifi portal` | proses HTTP portal (di-spawn terpisah) |
| `clova-wifi check` | **gerbang rilis**: `iptables`/`ip6tables` ada + 16 prompt ada dan 48 kHz stereo 16-bit |

`check` adalah alasan format prompt tidak bisa diam-diam regresi: builder rilis
menolak prompt yang bukan 48 kHz stereo 16-bit.

### 4.3 Portal

- Nonce sekali pakai sebagai proteksi CSRF. Hanya origin **asing** yang ditolak —
  WebView captive portal Android mengirim `Origin: null` + `Sec-Fetch-Site:
  cross-site`, dan menolaknya membuat ponsel Android tidak bisa menyimpan jaringan.
- Daftar jaringan dipindai **terkuat lebih dulu**, dan setiap entri adalah tombol
  yang mengisi kolom SSID (bukan `<datalist>`, yang tidak muncul di WebView
  Android).
- Skrip halaman disajikan dengan CSP `script-src 'nonce-…'`, bukan
  `unsafe-inline`.
- SSID digambar lewat label aman (kontrol/zero-width/bidi dibuang); entri yang
  bisa diklik tetap membawa nama jaringan yang persis.
- Validasi server OTA bersifat sintaktis saat portal hidup; `http://` dibatasi ke
  loopback/privat/link-local supaya token aktivasi tidak pernah terkirim terbuka.

### 4.4 Berkas yang dikelola manager

| Berkas | Fungsi | Mode |
| --- | --- | --- |
| `/etc/xiaozhi/wifi-profiles.json` | profil Wi-Fi baru (maks 8), ditulis atomik | 0600 |
| `/etc/xiaozhi/wpa_clova.conf` | profil legacy vendor, tetap dipakai | — |
| `/etc/xiaozhi/server.json` | override Server OTA (kosong = default) | 0600 |
| `/etc/xiaozhi/wakeword.json` | pilihan kata pemicu (**default = berkas tidak ada**) | 0600 |
| `/tmp/clova-wifi/` | state sesi (hilang saat reboot) | 0700 |

Manager **tidak pernah** menulis `config.json`, identitas perangkat, aktivasi
Xiaozhi, konfigurasi Genius, pairing Bluetooth, atau berkas kata pemicu milik
pengguna selain yang di atas.

---

## 5. Bluetooth Speaker + EQ

- BlueZ `5.66` + BlueALSA `4.0.0`, HCI UART `2 Mbps`, prioritas `SCHED_RR 20`.
- **Tahan tombol Bluetooth ~0,5 detik** → mode Bluetooth A2DP Speaker.
- Preset EQ LADSPA **terkunci** di `/opt/bt/etc/alsa-bt.conf`:

  ```
  Low-Shelf 125 Hz : +9.5 dB
  Kick-Punch  80 Hz: +3.8 dB
  Treble     7.5 kHz: +1.8 dB
  Makeup Gain      : +3.0 dB   (+ subsonic HPF 45 Hz + soft-limiter tanh)
  ```

- Notifikasi suara Dewi (`bt_active`, `bt_connected`, `bt_disconnected`,
  `bt_exit`; 48 kHz stereo S16LE, loudness-matched −16 LUFS) diputar lewat mixer
  AI. Playback melepas `plughw:0,0` dari sink A2DP lalu mengembalikannya — **tanpa
  perintah AVRCP**, sehingga ponsel yang terhubung tapi tidak memutar tidak pernah
  ikut dijalankan.
- `clova-bt-ctl` menerbitkan state ke `/tmp/clova-bt/state` dan menyediakan
  `aplay-stop` / `aplay-start`.
- Wake word dan tombol `O` tetap aktif selama mode Bluetooth.

---

## 6. Audio: chime + sapaan

- `original_startup.pcm` = chime original Clova (dinaikkan 3 dB tanpa mengubah
  volume dialog).
- `startup_chime_and_welcome.pcm` = chime diikuti sapaan Dewi
  *"Selamat datang. Perangkat siap digunakan."*
- Sapaan Tenclass asli: `greet.raw` (*"Iya?"*, 0,31 s) dan `goodbye.raw`
  (kalimat penutup, 4,68 s), keduanya 48 kHz stereo S16_LE dengan RMS yang
  dicocokkan ke TTS percakapan normal, dan otomatis mengikuti tombol `+`/`-`.

---

## 7. Kepemilikan berkas konfigurasi

| Berkas | Ditulis oleh | Artinya |
| --- | --- | --- |
| `/etc/clova-release` | builder rootfs / deploy | **sumber tunggal** versi yang dilaporkan perangkat |
| `/etc/xiaozhi/config.json` | installer / portal (Genius) | Device Plane & MCP |
| `/etc/xiaozhi/server.json` | portal (tombol *Simpan server*) | override Server OTA |
| `/etc/xiaozhi/wakeword.json` | portal / installer | pilihan model kata pemicu |
| `/etc/xiaozhi/wifi-profiles.json` | manager Wi-Fi | profil baru |
| `/etc/xiaozhi/device_id`, `/etc/xiaozhi/client-id` | klien (sekali) | identitas Xiaozhi |
| `/etc/xiaozhi/enable_ssh`, `ssh_allowed_ips` | installer (Configure/Update) | SSH maintenance opt-in |

Karena `config.json` tidak pernah ditulis ulang oleh portal, pengaturan Genius dan
Device Plane **bertahan secara konstruksi**, bukan karena kebetulan.

---

## 8. Alat NAND — `clova-nand-tool`

`core-firmware/tools/clova_nand_tool.c`, dibangun statis arm64, **`O_RDONLY`**.

| Perintah | Fungsi |
| --- | --- |
| `audit` | pindai header EC `mtd1` + hitung ECC; mencetak `MTD1_UBI_SCAN` / `MTD1_EC_ECC_ERR` |
| `dump-ecc <dev>` | dump partisi dengan koreksi ECC |
| `dump-raw-oob <dev>` | dump mentah + OOB |

Semantik penting: `good_ec` / `empty_ec` adalah **status alokasi UBIFS**, bukan
kesehatan; `ecc_failed_before/after` adalah penghitung kumulatif **per-boot**;
`failed_delta` adalah kenaikan di sekitar satu pembacaan halaman 0. Detail dan
konsekuensinya ada di [`ECC-NAND-NOTES.md`](ECC-NAND-NOTES.md).

---

## 9. Builder & DLP

`core-firmware/builder/build_public_rootfs.py`:

- Menyertakan model kata pemicu **secara eksplisit** (`--mww-model-dir`) dan
  menolak build bila `jarvis.json` bukan `0.9`.
- `--version` menulis `CLOVA_VERSION`.
- Memverifikasi 16 prompt adalah 48 kHz stereo 16-bit.
- `--self-test` menjalankan **setiap** guard keluaran tanpa membangun apa pun —
  jalankan sebelum build rilis.
- gzip ditulis dengan `mtime=0` tanpa nama berkas tertanam → image
  **byte-reproducible**.
- DLP: seluruh data pribadi (Wi-Fi, aktivasi, kunci SSH, pairing BT, identitas
  perangkat) dibuang saat build. Rootfs publik: 0 pelanggaran.

`build_windows_rndis_initrd.py` membangun `initrd-clova-installer.cpio.gz` dengan
`usb_f_rndis.ko` + Microsoft OS Descriptors sehingga Windows 10/11 otomatis
memuat driver RNDIS bawaan. Initrd ini **byte-identical** dengan v1.0.

---

## 10. Batas beku v1.1

| Bagian | Status |
| --- | --- |
| rootfs `clova-xiaozhi-v1.1-rootfs.tar.gz` | **beku** — `83b6e6e8…` (v1.1.0); RC 2026-12-13: `8fff36d6…` |
| `clova-xiaozhi-v2`, `clova-wifi`, `kws_stdin` | **beku** — hash di atas; RC 2026-12-13: klien `29e81dc4…`, dua lainnya tidak berubah |
| boot chain (dtb/kernel/initrd) | **beku** — byte-identical dengan v1.0 |
| `ClovaXiaozhiInstaller.exe` | boleh berubah pada siklus ini (perbaikan bug) |
| dokumen di `docs/` | boleh berubah |

RC `1.1.0-rc` (2026-12-13) berbeda dari v1.1.0 **hanya pada satu member rootfs**,
`usr/local/bin/clova-xiaozhi-v2` (§2.4, perbaikan keamanan Device Plane). Perbaikan
itu diuji **offline saja**; perangkat yang sudah di-flash masih menjalankan
`b4a6797b…`.
