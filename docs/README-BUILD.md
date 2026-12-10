# Clova ON+ (`NL-S300KRL`) — `clova-xiaozhi-v2` Build & Operations Guide

Client Xiaozhi AI (kompatibel Tenclass) khusus **NAVER Clova ON+ (`axg_s420_v03`)** pada kernel NAND bawaan **Linux `4.9.68`**, berjalan mandiri menggunakan adaptor USB-C / powerbank tanpa ASUS host maupun NFS.

## Ringkasan Fitur Stabil
- **Koneksi WebSocket On-Demand (Nol Beep 60 Detik):** WebSocket ke `wss://api.tenclass.net/xiaozhi/v1/` hanya dibuka saat sesi percakapan aktif (dilengkapi active Ping tiap 20 detik), dan ditutup bersih (`CloseNormalClosure`) saat kembali standby — menghilangkan disconnect idle 60 detik dan beep berulang.
- **Aktivasi Tenclass Bawaan Terjaga:** Membaca identitas dan konfigurasi dari `/etc/xiaozhi/{config.json,client-id,device_id,volume}` serta OTA check ke `https://api.tenclass.net/xiaozhi/ota/`.
- **Wake Word Lokal Ringan:** Terintegrasi dengan `/opt/mww` (`microWakeWord` model `alexa.tflite`, RAM kecil) + tombol fisik `O` (`keycode=114`) untuk pemicu manual.
- **DC Blocker & VAD Adaptif Stabil untuk PDM `4.9.68`:** Filter High-Pass 1-pole (`dcAlpha=0.995`) + penguatan `2.5x` + settling awal 1.5 detik + clamp adaptive noise floor `[30..160]` sehingga percakapan multi-turn stabil tanpa tersangkut di transient DC awal `plughw:0,2`.
- **Sapaan Welcome & Goodbye Suara Asli Agent Tenclass:**
  - `greet.raw`: `"Iya?"` (`0.31s`, 48 kHz stereo S16_LE, `rms ≈ 8002.7`) — diputar instan (`< 20 ms`) paralel dengan dial WebSocket.
  - `goodbye.raw`: `"Oke, istirahat dulu ya. Kalau butuh apa-apa tinggal panggil aku."` (`4.68s`, 48 kHz stereo S16_LE, `rms ≈ 8350.5`) — diputar setelah idle follow-up 30 detik sebelum kembali standby.
  - Volume sapaan memakai kurva scaling identik dengan TTS percakapan normal (`(vol/100)^1.5`) dan otomatis mengikuti tombol fisik `+`/`-`.
- **Kontrol Hardware Native `4.9.68`:**
  - LED RGB via `/usr/local/bin/clova-led` (`/sys/class/leds/led0..2`, termasuk `echo 256 > led0/brightness` saat boot untuk mematikan animasi kedip putih pabrik).
  - Tombol fisik `/dev/input/event0`: `114` (`O`), `109` (`+`), `107` (`-`), `112` (`mute`), `111` (`btpair` — toggle **Mode Bluetooth Speaker**).
- **Mode Bluetooth Speaker (`Clova ON+`, BlueZ `5.66` + BlueALSA `4.0.0`, UART `2 Mbps`, `SCHED_RR 20`):**
  - **Tahan tombol fisik Bluetooth (`111`) ~0,5–1 detik** atau ucapkan **"Alexa, aktifkan bluetooth"** / **"Alexa, matikan bluetooth"** (`self.bluetooth.set_mode`).
  - Preset EQ LADSPA terkunci di `/opt/bt/etc/alsa-bt.conf` (`clova_bt_eq.so`): **Low-Shelf 125 Hz `+9.5 dB`**, **Kick-Punch 80 Hz `+3.8 dB`**, **Treble 7.5 kHz `+1.8 dB`**, **Makeup Gain `+3.0 dB`** + subsonic HPF 45 Hz & soft-limiter.
  - Saat mode BT aktif, wake word `"Alexa"` & tombol `O` tetap aktif (otomatis `pause-audio` saat percakapan suara, lalu `resume-audio` jika tetap di mode BT, atau otomatis keluar BT jika diminta memutar musik/radio Genius).
- **Integrasi Ekosistem Genius V3 (Perangkat ke-3 berdampingan dengan Minji & K10):**
  - **Device Plane (`genius_plane.go`):** Koneksi persisten `wss://genius.minjiai.my.id/device/ws` (berjalan di rumah via LAN `auto` maupun di luar rumah via Cloudflare Tunnel), terdaftar sebagai `clova-on-plus` dengan `heartbeat` 30 dtk.
  - **Media Streaming & Mixer (`ogg_media.go`):** Demuxer Ogg/Opus murni Go → `/usr/bin/opus2pcm` → **AudioMixer 2-kanal** dengan K10-style **audio ducking** (`100%` normal → `12%` saat AI bicara → `0%` pause saat mendengar/follow-up → otomatis resume ke `100%` saat selesai), mendukung musik, radio live (`?live=1`), playlist auto-advance, pause, resume, stop, next, dan alarm.
  - **On-Device MCP (`device_mcp.go`):** Mengekspos 7 physical tools ke Tenclass (`self.audio_speaker.set_volume`, `self.audio_speaker.adjust_volume`, `self.bluetooth.set_mode`, `self.media.pause`, `self.media.resume`, `self.media.stop`, `self.get_device_status`) tanpa mengirim katalog server ke perangkat.
  - **Server-Side Genius V3 MCP Bridge:** Menggunakan unit template eksisting `genius-v3-bridge@clova` via `register_clova_genius_bridge.sh` (tanpa server MCP baru dan tanpa menyentuh Minji/K10).
  - Source & builder `/opt/bt`: `../clova-bt-build/{src/brcm_hci_attach.go,build_opt_bt.py,stage-bt/opt/bt/bin/clova-bt-ctl}`.

---

## Struktur Direktori Source
Lokasi: `/home/minji/Clova-Genius/dot-audit-20261209/nfs-ramboot/clova-v2-build/`

```text
clova-v2-build/
├── README-BUILD.md               # Dokumen ini
├── clova-xiaozhi-v2              # Binary static arm64 hasil build terakhir
├── go/                           # Toolchain Go 1.23.6 lokal (untuk cross-compile)
├── src/
│   ├── go.mod
│   ├── go.sum
│   └── main.go                   # Source code utama clova-xiaozhi-v2
├── tools/
│   ├── capture_tenclass_tts.go   # Utilitas capture audio TTS native dari agent Tenclass
│   └── capture_tenclass_tts      # Binary arm64 utilitas capture
├── sounds-tenclass/
│   ├── greet.raw                 # Sapaan native Tenclass ("Iya?", 48kHz stereo S16_LE)
│   ├── goodbye.raw               # Penutup native Tenclass (48kHz stereo S16_LE)
│   ├── greet_orig.raw            # Rekaman mentah sebelum trim hening
│   └── goodbye_orig.raw          # Rekaman mentah sebelum trim hening
└── sounds/                       # Arsip audio lama (edge-tts id-ID-GadisNeural, tidak dipakai)
```

---

## Cara Build (Cross-Compile `arm64` Statis)

Jalankan dari direktori `clova-v2-build/src` menggunakan toolchain Go lokal:

```bash
BASE="/home/minji/Clova-Genius/dot-audit-20261209/nfs-ramboot/clova-v2-build"
cd "$BASE/src"
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
  GOPATH="$BASE/gopath" GOCACHE="$BASE/gocache" \
  "$BASE/go/bin/go" build -buildvcs=false -ldflags="-s -w" \
  -o "$BASE/clova-xiaozhi-v2" .
```

Untuk build utilitas capture suara Tenclass (`capture_tenclass_tts`):

```bash
cd "$BASE/tools"
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
  GOPATH="$BASE/gopath" GOCACHE="$BASE/gocache" \
  "$BASE/go/bin/go" build -buildvcs=false -ldflags="-s -w" \
  -o "$BASE/tools/capture_tenclass_tts" capture_tenclass_tts.go
```

---

## Cara Deploy ke Clova via Wi-Fi SSH (`192.168.1.30`)

> **Penting:** Selalu buat checkpoint sebelum mengubah binary atau skrip pada Clova. Gunakan key proyek khusus (jangan menyentuh `~/.ssh/*`).

```bash
BOOT="/home/minji/Clova-Genius/dot-audit-20261209/nfs-ramboot"
KEY="$BOOT/clova-wifi-ssh/clova_wifi_ed25519"
KH="$BOOT/clova-wifi-ssh/clova-wifi.known_hosts"
SSH_OPTS="-i $KEY -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=yes -o UserKnownHostsFile=$KH"

# 1. Deploy binary baru secara atomik
ssh $SSH_OPTS root@192.168.1.30 'cat > /usr/local/bin/clova-xiaozhi-v2.new && chmod 755 /usr/local/bin/clova-xiaozhi-v2.new && mv /usr/local/bin/clova-xiaozhi-v2.new /usr/local/bin/clova-xiaozhi-v2' \
  < "$BOOT/clova-v2-build/clova-xiaozhi-v2"

# 2. Deploy audio sapaan (opsional jika berubah)
ssh $SSH_OPTS root@192.168.1.30 'mkdir -p /opt/xiaozhi/sounds && cat > /opt/xiaozhi/sounds/greet.raw.new && mv /opt/xiaozhi/sounds/greet.raw.new /opt/xiaozhi/sounds/greet.raw' \
  < "$BOOT/clova-v2-build/sounds-tenclass/greet.raw"
ssh $SSH_OPTS root@192.168.1.30 'cat > /opt/xiaozhi/sounds/goodbye.raw.new && mv /opt/xiaozhi/sounds/goodbye.raw.new /opt/xiaozhi/sounds/goodbye.raw' \
  < "$BOOT/clova-v2-build/sounds-tenclass/goodbye.raw"

# 3. Sync NAND UBIFS dan restart layanan Xiaozhi
ssh $SSH_OPTS root@192.168.1.30 'sync && /etc/init.d/S99xiaozhi restart'
```

---

## Cara Meregenerasi `greet.raw` / `goodbye.raw` dengan Suara Asli Agent Tenclass

1. Hentikan sementara `S99xiaozhi` agar tidak ada dua sesi WebSocket bersamaan ke Tenclass.
2. Jalankan `capture_tenclass_tts` di Clova dengan prompt pendek (`< 35` karakter; Tenclass menolak teks panjang pada `listen/detect`), lalu decode frame Opus memakai `/usr/bin/opus2pcm` (menghasilkan PCM 48 kHz stereo S16_LE dengan volume native `1.0x`).
3. Trim hening di awal/akhir menggunakan `ffmpeg` (`silenceremove`) tanpa mengubah gain agar loudness identik dengan balasan percakapan normal (`rms ≈ 8000–8400`).
4. Salin ke `/opt/xiaozhi/sounds/{greet.raw,goodbye.raw}` lalu `sync && /etc/init.d/S99xiaozhi start`.

---

## Checkpoint Stabil & Verifikasi Integritas

Checkpoint versi stabil (bebas kredensial / rahasia):
- `/home/minji/Clova-Genius/dot-audit-20261209/nfs-ramboot/checkpoints/20261210-clova-v2-tenclass-voice-stable/`
  - `clova-v2-stable-snapshot.tar`: snapshot `/usr/local/bin/clova-xiaozhi-v2`, `/etc/init.d/S99xiaozhi`, `/etc/init.d/S55dropbear`, `/usr/local/bin/clova-led`, `/opt/xiaozhi/sounds/{greet.raw,goodbye.raw}`
  - `main.go`, `go.mod`, `go.sum`, `capture_tenclass_tts.go`, `README-BUILD.md`
  - `SHA256SUMS.txt` (verifikasi via `sha256sum -c SHA256SUMS.txt`)

Checkpoint sebelum migrasi ke `clova-xiaozhi-v2`:
- `/home/minji/Clova-Genius/dot-audit-20261209/nfs-ramboot/checkpoints/20261210-before-v2-client/clova-before-v2.tar`

---

## Prosedur Rollback Aman

1. **Rollback 1-Baris ke Client Bawaan (`/usr/bin/xiaozhi-clova`):**
   Binary bawaan `/usr/bin/xiaozhi-clova` tetap utuh di NAND. Cukup ubah `CLIENT_BIN` di `/etc/init.d/S99xiaozhi` dari `/usr/local/bin/clova-xiaozhi-v2` kembali ke `/usr/bin/xiaozhi-clova`, lalu `sync && /etc/init.d/S99xiaozhi restart`.
2. **Rollback ke Checkpoint `clova-v2-tenclass-voice-stable`:**
   Ekstrak `clova-v2-stable-snapshot.tar` ke `/` pada Clova melalui Wi-Fi SSH, lalu `sync && /etc/init.d/S99xiaozhi restart`.
3. **Emergency Recovery NAND Asli Pabrik (`mtd1`):**
   Backup original terverifikasi (8/8 SHA256 OK) ada di `/home/minji/Clova-Genius/backup-original/`, dengan skrip pemulihan di `/home/minji/Clova-Genius/dot-audit-20261209/nfs-ramboot/final-nand/recover_clova_original_nand.sh` (`mtd0`, `mtd2`, `mtd3` tidak pernah dimodifikasi).
