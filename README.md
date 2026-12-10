# Clova-Genius — NAVER Clova ON+ (`NL-S300KRL`) for Xiaozhi & Genius V3

Standalone Linux (`4.9.68` NAND `mtd1`) client, microWakeWord Alexa wrapper, Bluetooth A2DP Speaker stack (with custom LADSPA bass EQ), and **Genius V3** ecosystem integration for **NAVER Clova ON+ (`axg_s420_v03`)**.

Runs completely standalone on a standard USB-C charger or powerbank, works both on home Wi-Fi and over the internet outside the home network, and operates alongside Minji and K10 on the existing Genius V3 infrastructure.

---

## Key Features
- **Tenclass Xiaozhi Voice Client ([client/](client)):**
  - On-demand Tenclass WebSocket (`wss://api.tenclass.net/xiaozhi/v1/`) with 20s active Ping while in conversation and clean close in standby (zero 60s idle disconnects or periodic beeps).
  - 1-pole high-pass DC blocker (`dcAlpha = 0.995`) + `2.5×` gain + clamped adaptive noise floor (`[30..160]`) for Amlogic `4.9.68` PDM microphone stability.
  - Instant local wake greeting (`"Iya?"`) & idle goodbye in Clova's native Tenclass agent voice, matched to conversation loudness and synchronized with volume controls.
- **Genius V3 Ecosystem Integration ([client/genius_plane.go](client/genius_plane.go), [client/ogg_media.go](client/ogg_media.go), [client/device_mcp.go](client/device_mcp.go)):**
  - Persistent Device Protocol V1 connection to `wss://genius.minjiai.my.id/device/ws` (`clova-on-plus`), supporting automatic LAN vs Cloudflare Tunnel media routing.
  - Pure-Go RFC 3533 Ogg/Opus streaming demuxer → `/usr/bin/opus2pcm` → real-time paced 2-channel `AudioMixer` (`aplay -R 1 -F 20000 -B 100000`) for music, live radio (`?live=1`), playlists (auto-advance & `media.next`), pause, resume, stop, and alarms.
  - K10-style state machine & audio arbitration (`STANDBY`, `MEDIA_PLAYING`, `GREETING`, `LISTENING`, `PROCESSING`, `SPEAKING`, `FOLLOWUP`, `GOODBYE`, `BLUETOOTH`):
    - Automatically closes the AI conversation session and enters `MEDIA_PLAYING` (wake-word only, zero STT) once radio/music starts.
    - Pauses media cleanly (`FlushHardware()`) before opening mic on voice interrupt, with automatic resume only for temporary interrupts (never for explicit stop or user pause).
    - **Double-click `O`**: permanently stops media, cancels active TTS, and enters `LISTENING`.
  - On-device MCP (`{"type":"mcp","payload":...}`) exposing only Clova's 7 physical tools (`self.audio_speaker.set_volume`, `self.audio_speaker.adjust_volume`, `self.bluetooth.set_mode`, `self.media.pause`, `self.media.resume`, `self.media.stop`, `self.get_device_status`).
- **Bluetooth Speaker Mode + Locked LADSPA Bass EQ ([bluetooth/](bluetooth)):**
  - Broadcom `BCM4345C0` UART bring-up at `2 Mbps` (`brcm_hci_attach.go` + kernel `hci_uart.ko` H4), BlueZ `5.66` + BlueALSA `4.0.0` (`SCHED_RR 20`, 600 ms ALSA buffer, auto-disable discovery when connected).
  - Toggle via physical Bluetooth button (`keycode=111`, 500 ms hold debounce) or voice (`"Alexa, aktifkan bluetooth"` / `"matikan bluetooth"`), with synchronized `+`/`-`/`mute` controls.
  - **Locked LADSPA EQ Preset (`clova_bt_eq.c` / `alsa-bt-eq.conf`):**
    - Subsonic High-Pass: `45 Hz` (Butterworth `Q=0.7071`)
    - Low-Shelf `125 Hz`: **`+9.5 dB`**
    - Kick-Punch `80 Hz`: **`+3.8 dB`**
    - Treble `7.5 kHz`: **`+1.8 dB`**
    - Makeup Gain: **`+3.0 dB`** + smooth `tanh` soft-limiter
- **Local Wake Word ([kws/](kws)):**
  - Lightweight C++ `microWakeWord` (`alexa.tflite`) stdin/stdout runner (`KWS_CUTOFF=0.90`, `window=5`, PCAN noise reduction).

---

## Repository Structure

```text
clova-genius/
├── client/                  # Go arm64 client (clova-xiaozhi-v2: Tenclass + Genius V3 + Device MCP)
│   ├── main.go              # Core state machine, mic/VAD/KWS loop, button handler
│   ├── ogg_media.go         # Pure-Go Ogg/Opus demuxer + real-time 2-ch AudioMixer
│   ├── genius_plane.go      # Genius V3 Device Plane WebSocket client (Protocol V1)
│   ├── device_mcp.go        # Tenclass On-Device MCP physical tools
│   └── tools/
│       └── capture_tenclass_tts.go
├── bluetooth/               # BlueZ 5.66 + BlueALSA 4.0.0 + LADSPA Bass EQ
│   ├── src/
│   │   ├── brcm_hci_attach.go
│   │   └── clova_bt_eq.c
│   ├── scripts/
│   │   ├── build_opt_bt.py
│   │   └── clova-bt-ctl
│   └── config/
│       ├── alsa-bt-eq.conf
│       ├── main.conf
│       └── system.conf
├── kws/                     # microWakeWord Alexa runner
│   ├── kws_stdin.cpp
│   └── alexa.json
├── system/                  # Clova 4.9.68 init scripts, LED helper & templates
│   ├── init.d/
│   │   ├── S99xiaozhi
│   │   └── S55dropbear
│   ├── bin/clova-led
│   ├── scripts/register_clova_genius_bridge.sh
│   └── config/
│       ├── config.example.json
│       └── wpa_clova.example.conf
└── docs/
    └── README-BUILD.md
```

---

## Build Quick Start

### 1. Cross-Compile `clova-xiaozhi-v2` (Static `arm64`)
```bash
cd client
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -buildvcs=false -ldflags="-s -w" -o clova-xiaozhi-v2 .
```

### 2. Cross-Compile Bluetooth Helpers (`arm64`)
```bash
# Broadcom BCM4345C0 HCI UART attach (2 Mbps)
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -buildvcs=false -ldflags="-s -w" \
  -o bluetooth/brcm-hci-attach bluetooth/src/brcm_hci_attach.go

# LADSPA Warm Bass EQ Plugin (glibc <= 2.36)
aarch64-linux-gnu-gcc -O2 -fPIC -shared -fno-stack-protector \
  bluetooth/src/clova_bt_eq.c -o clova_bt_eq.so -lm
```

### 3. Security & Privacy
This repository contains **source code, scripts, and example templates only**. Device activation credentials (`/etc/xiaozhi/*`), Wi-Fi passwords (`wpa_clova.conf`), SSH keys, MCP endpoint tokens, and NAND backups are strictly excluded via `.gitignore`.
