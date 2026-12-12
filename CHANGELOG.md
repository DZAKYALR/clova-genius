# Changelog — Clova Xiaozhi Edition

All notable changes to the Clova ON+ (Amlogic A113X) Xiaozhi firmware, optional integrations, and Windows Installer are documented in this file.

## [1.1.0-dev] — 2026-12-12 (Development)

### Core Firmware (`core-firmware/`)
- **Bluetooth Dewi Voice Notifications:** Bluetooth Speaker mode now speaks with the Dewi voice (Indonesian) instead of beeping — "Mode Bluetooth aktif. Ponsel dapat terhubung." on entry, "Bluetooth terhubung." / "Bluetooth terputus." on phone connect/disconnect, and "Kembali ke mode Xiaozhi." on exit. Clips are 48 kHz stereo S16LE raw PCM, loudness-matched to the Dewi welcome (−16 LUFS), embedded in the client binary.
  - Connect/disconnect playback releases the single-substream `plughw:0,0` from the BlueALSA A2DP sink, speaks through the AI mixer, then hands the device back — **no AVRCP transport commands**, so a connected phone that is not playing is never started.
  - `clova-bt-ctl` publishes connection state to `/tmp/clova-bt/state` and gains `aplay-stop`/`aplay-start` subcommands (`pause-audio`/`resume-audio` reuse them); the client watcher is tied to a BT session generation so a rapid toggle never doubles the announcements.
  - Verified on Clova #1: automated RAM run plus **3 physical cold boots**.
  - See `docs/BLUETOOTH-DEWI-VOICE-V1.1.md`.
- **Wi-Fi AP Provisioning (Clova #1):** Holding Mute for five seconds opens an **open (no password)** `Clova-Setup-xxxx` hotspot with a captive portal at `192.168.4.1`; a short Mute press still toggles mute on release. The device opens the AP automatically after 60 s without a working saved network, blinks the LED blue while the AP is up, and closes the session after five minutes.
  - The portal lists scanned networks **sorted strongest signal first** and still accepts a manual SSID for hidden networks; open and WPA2-PSK targets are supported. A candidate is only saved after it obtains a lease and a default route; failures reopen the same AP, and cancel/timeout return the device to the previous network.
  - New profiles are stored atomically in `/etc/xiaozhi/wifi-profiles.json` (mode `0600`, max 8) while the legacy `wpa_clova.conf` blocks stay in use. The manager never writes Xiaozhi config, identity, activation, Genius, wake word or Bluetooth pairing.
  - The offline Indonesian prompts now use the **Dewi voice** (`core-firmware/wifi-voice`, **48 kHz stereo S16_LE**), matching the welcome and BT notifications.
  - `S99xiaozhi` stops the vendor supplicant before handing `wlan0` to the manager, and no longer plays its own startup chime (the client's chime + welcome already runs once per cold boot).
  - See `docs/WIFI-PROVISIONING.md` and `docs/WIFI-PROVISIONING-AUDIT.md`.
  - **Hardware-validation fixes (2026-12-12, first phone test):**
    - **Android phones could not save a network.** The portal rejected the captive-portal WebView's POST — Android sends `Origin: null` and `Sec-Fetch-Site: cross-site` — with "Sesi portal tidak valid", so the device never tried the credentials. Only an explicitly foreign origin is rejected now; the single-use nonce remains the CSRF protection. Verified over real HTTP against the old binary (403) and the new one (200 + hand-off).
    - **Scanned networks were not tappable.** The list is now a set of buttons: tapping one fills the SSID field, ticks "open network" when appropriate and moves focus to the password field. The page script is served under a CSP `script-src 'nonce-…'` instead of `unsafe-inline`.
    - **Prompts sounded like a chipmunk.** The 16 kHz mono WAVs played ~1.65× too fast on `plughw:0,0`, which does not resample. Every prompt is now 48 kHz stereo S16_LE — the same format as the startup chime and BT notifications — and is played with the client's own aplay arguments. `clova-wifi check` now fails if a prompt is not 48 kHz stereo 16-bit.
    - **Candidate networks could be rejected too eagerly.** The generated supplicant block dropped `proto=RSN`/`pairwise=CCMP` and now matches the vendor profile exactly (`key_mgmt=WPA-PSK`), which is the combination proven on this device. A failed candidate now logs `station test failed (wpa_state=…)` with the supplicant's own reason.
- **Server OTA Configuration (Clova #1):** The captive portal gained an optional **Server OTA** field with its own *Simpan server* button, so a user can point the device at a self-hosted Xiaozhi server without re-entering the Wi-Fi password.
  - Empty keeps the built-in `https://api.tenclass.net/xiaozhi/ota/`; a value is stored in the new `/etc/xiaozhi/server.json` (mode `0600`, root, written atomically by the manager) and is shown again when the portal is reopened. Clearing the field removes the file and restores the default.
  - The file is separate on purpose: `/etc/xiaozhi/config.json` — Genius MCP and Device Plane included — is **never** rewritten, so those settings survive by construction. The client reads `server.json` after `config.json` and, when it is present, ignores a pinned `ws_url` so a stale value cannot keep the device on the previous server.
  - `Simpan server` changes only the server (the hotspot stays up and the page is re-rendered); `Simpan dan sambungkan` changes only Wi-Fi. Device identity is never touched; a committed server change drops the stale `/tmp/xiaozhi-activation.json` so the client re-activates against the new server.
  - Validation is syntactic while the portal is up (the device has no internet then): scheme, host, port, no credentials in the URL, no `#`, length ≤ 200, printable ASCII only. `https://` always uses full certificate verification; `http://` is limited to loopback, private and link-local hosts so an activation token is never sent in the clear.
  - Scanned SSIDs are drawn through a display-safe label that strips control, zero-width and bidirectional characters; the tappable entry still carries the exact network name.
  - See `docs/WIFI-PROVISIONING.md`.
- **Wake Word Selection (Clova #1):** Alexa and Jarvis are now selectable from **both** the captive portal and the Windows Installer, using the microWakeWord engine already on the device — no new engine and no reflash.
  - The portal gains a **Kata pemicu (wake word)** dropdown with its own *Simpan kata pemicu* button, following the same server-only save pattern: the hotspot stays up and the page is re-rendered with a confirmation that names the phrase to say ("Jarvis" listens for "Hey Jarvis").
  - The choice is stored in the new `/etc/xiaozhi/wakeword.json` (mode `0600`, root). The default (Alexa) is represented by the **absence** of the file, so "back to default" leaves nothing behind. `/etc/xiaozhi/config.json`, the device identity, the Wi-Fi profiles and the Xiaozhi activation are never touched — switching the wake word needs no re-provisioning and no re-activation.
  - Only **one** model is ever loaded: `resolveWakeWordSpec` resolves a single `.tflite` and hands only that path to `kws_stdin`, so CPU and RAM stay flat. Per-model `probability_cutoff` and `sliding_window_size` come from `/opt/mww/model/<name>.json` (Jarvis: `0.9` / `5`), so the cutoff is a data knob — changing it takes effect on the next connection with no reflash.
  - A name that is not shipped (or whose model file is missing) is never loaded — the client falls back to Alexa and logs why, and both the portal and the installer refuse such a value instead of writing it.
  - Ships the upstream microWakeWord v2 **"hey_jarvis"** model as `jarvis.tflite` (`52272 B`, same input feature contract as the deployed `alexa.tflite`; verified to load in the on-device engine as `stride=3 in_type=9 out_type=3`), calibrated to `probability_cutoff 0.9` instead of the upstream `0.97`. See `docs/WAKE-WORD-CALIBRATION.md` for the measurements: on the real engine "Hey Jarvis" peaks at 0.986–0.995 while every negative stays ≤ 0.098, so at `0.97` the positive margin was only 0.016 — which is why the preset barely triggered. Alexa stays at `0.9`, unchanged.
  - **A save is now proved, not assumed.** The manager answers a wake-word or server-only save with the value it **read back from the file**, and the portal compares it with what was requested; a save that did not reach the flash is reported as an error instead of a green notice, and a silent manager is not treated as success either. `writeFileAtomic` also syncs the directory after the rename, so a power cut right after saving cannot bring the device back without the setting it just confirmed.
  - `kws_stdin` gains **opt-in** confidence telemetry for calibration (`[MWW] PEAK=…`), gated on `/etc/xiaozhi/kws-report` and off by default; with the marker absent its output is byte-identical to the previous build on all 35 reference clips. Detection logic is untouched.
  - `build_public_rootfs.py` now requires `opt/mww/model/jarvis.json` and refuses to build unless it carries the calibrated `0.9`, so a freshly flashed device cannot silently regress to the upstream cutoff.
  - See `docs/WIFI-PROVISIONING.md` and `docs/WAKE-WORD-CALIBRATION.md`.

### Windows Installer (`windows-installer/`)
- **Version-agnostic packaging:** the firmware rootfs is discovered by pattern (`clova-xiaozhi-*-rootfs.tar.gz`) instead of a hardcoded `v1.0` filename, so shipping v1.1 needed no installer code change and a mismatch now stops the run before anything is written to NAND (zero or two rootfs files in `firmware/` is a fatal error).
- The product version lives in exactly one place (`internal/edition`: `Version = "1.1"`, `Name = "Clova Xiaozhi Edition v1.1"`) and feeds the window title, the log header, the backup metadata and the embedded UAC manifest description — so no part of the package can still claim v1.0.
- The wake word chosen in the installer is written to `/mnt/sys/etc/xiaozhi/wakeword.json` alongside the Wi-Fi and server settings, through the same normalizing writer the portal uses; a value whose model is not shipped is refused, not written silently.
- `scripts/build_windows.sh` passes `-buildvcs=false`, so the release build no longer fails when the checkout's VCS status is unavailable.

### Release Packaging
- `build_public_rootfs.py` gained `--mww-model-dir`, which ships `alexa.json`/`alexa.tflite`/`jarvis.json`/`jarvis.tflite` **explicitly** and drops the copies inherited from the base image. Previously the calibrated `jarvis.json` could not reach a release at all — a freshly flashed device would have kept whatever cutoff happened to sit in the base.
- `--version` writes `CLOVA_VERSION`; the Wi-Fi prompt list is now the exact 16 prompts `clova-wifi check` verifies (the stale `code.wav` the firmware never plays is gone), and the builder refuses any prompt that is not 48 kHz stereo 16-bit PCM.
- `--self-test` exercises every output guard without building anything (Jarvis cutoff must be `0.9` — `0.97`/`0.95`/`0.85` are refused; unreadable manifest, missing required entry, unlocked Bluetooth EQ preset and wrong prompt format are all refused). Run it before a release build.
- The image is now **byte-reproducible**: the gzip container is written with `mtime=0` and no embedded filename, so the same inputs produce the same bytes and the SHA256 published with a release can be reproduced by rebuilding.
- `scripts/audit_release_package.py` re-derives every release-note claim from the bytes actually in the built package — layout, installer version strings, `SHA256SUMS.txt`, boot-chain equality with v1.0, the four model hashes, both cutoffs, the absence of personal data, the plain (non-telemetry) engine and the 16 prompt formats — and exits non-zero on any mismatch. Verified against deliberately tampered packages (cutoff reverted to 0.97, installer relabelled v1.0, a personal file slipped in); all three were caught.

## [1.0.0] — 2026-12-10 (Stable Public Release)

### Core Firmware (`core-firmware/`)
- **Public-First Xiaozhi/Tenclass Architecture:** Defaults to standard Xiaozhi (`https://api.tenclass.net/xiaozhi/ota/` & `wss://api.tenclass.net/xiaozhi/v1/`) with per-device unique MAC (`Device-Id`) and UUIDv4 (`Client-Id`). Zero hardcoded private credentials, domains, or device identities.
- **Cold-Boot Clock Sync Fix (SNTP + Plain HTTP):** Replaced HTTPS-only clock bootstrap with native Go SNTP (UDP 123: Cloudflare, Google, pool.ntp.org, Aliyun) + plain HTTP `Date:` header fallback, eliminating the cold-boot `2015-01-01` vs TLS x509 deadlock.
- **Simultaneous Multi-Device Session Finalization & History Fix:**
  - Fixed `endSessionWithGoodbye()` race condition that could close the WebSocket mid-TTS before `TTS:stop` completed; added a 3.5s server-STT confirmation grace window after 8s local timeout and an explicit `StateGoodbye` guard before closing.
  - Added explicit `{"type":"goodbye","session_id":"..."}` finalization frame (with 150ms flush) prior to WebSocket `CloseNormalClosure`.
  - Added secret-free handshake/session audit logging (`Device-Id`, `Client-Id`, `Serial-Number`, masked token SHA256 digest, and server `session_id`).
  - Verified live with two Clova ON+ units online simultaneously: independent Xiaozhi Console agents each record complete Chat History including MCP tool calls.
- **Rain/Noise-Robust DSP Speech VAD & Independent Idle Timer:**
  - Added 300–3000 Hz vocal formant bandpass (`VoiceRMS`), >3000 Hz hiss residual (`HighRMS`), and Zero-Crossing Rate (`ZCR`) speech-vs-noise classification with adaptive `voiceFloor` (`25..1000`, active in `STANDBY`, `FOLLOWUP`, and pre-speech `LISTENING`).
  - Preserves high sensitivity to quiet human speech in quiet rooms while rejecting broadband rain/fan/ambient noise and speaker echo tails (`450ms` speaker guard + `300ms` follow-up entry guard + `240ms` sustained voiced onset with `360ms` pre-roll).
  - Decoupled the 30-second session idle timer (`lastValidActivityNs`) from empty/noise triggers so ambient noise never resets idle timeout.
- **MCP-Safe Progress Watchdog:**
  - Split `StateProcessing` watchdog into 3.5s no-speech grace, 5.5s zero-STT rain/noise fast exit, and 40s progress-based watchdog (`lastServerProgressNs` refreshed on `stt`, `mcp`, and `llm` events) so long MCP tool calls (e.g., news, weather, media lookup) never time out prematurely.
- **Hardware & Audio Stack Preserved:**
  - Local `microWakeWord` v2 (`kws_stdin` + `alexa.tflite`), native Tenclass `greet.raw` / `goodbye.raw` volume-synchronized playback, physical buttons (`O` single/double-click, Vol+/-, Mute, BT hold-debounce), RGB LEDs, and Bluetooth A2DP speaker mode with locked LADSPA EQ preset (`125Hz:+9.5dB, 80Hz:+3.8dB, 7.5kHz:+1.8dB, Makeup:+3.0dB`).
  - Static ARM64 `O_RDONLY` `clova-nand-tool` for zero-write NAND inspection and verified ECC + RAW+OOB backup (`mtd0`–`mtd3`).

### Windows Installer (`windows-installer/`)
- Native 64-bit Windows 10/11 GUI executable (`ClovaXiaozhiInstaller.exe`) with zero Python/WSL/libusb dependencies.
- Pure Go `winusb.dll` + `setupapi.dll` backend with explicit `OVERLAPPED` I/O, 4096-byte aligned bulk transfers, 120s U-Boot catch loop, PnP initialization race retry, and automatic DTB verify-retry + USB `DATA0/DATA1` toggle resync (verified on real Windows hardware).
- Backend-enforced mandatory SHA256-verified original NAND backup prior to Fresh Install, non-overwriting reuse of verified backups, `Test RAM Boot Only` (0 bytes written to NAND), `Update Firmware` with automatic config checkpoint, `Configure Only`, and `Restore Original Firmware` protecting `mtd0`/`mtd2`/`mtd3`.
- Permanent **LAN Discovery & Status/Activation Panel** (`Deteksi Clova di LAN` + `Cek Status & Aktivasi`) supporting direct Tenclass OTA 6-digit activation code lookup and live runtime diagnostics over authorized key-only SSH.

### Optional Integrations (`optional-integrations/genius-v3/`)
- Separated Genius V3 Device Plane & MCP bridge configuration as an opt-in module (`config.genius.example.json`, `register_clova_genius_bridge.sh`), completely decoupled from the public core firmware.
