# Changelog — Clova Xiaozhi Edition

## Universal RC7.2 (prarilis, pengganti rekomendasi RC7) - 2026-12-18

- **Fresh Install Universal + Reinstall Bersih Clova Genius:** mendukung pemasangan bersih dari firmware pabrik (`1.2040.70`, `1.2019.62`, `split-usr`), MNIROY Xiaozhi yang kompatibel, serta reinstall bersih dari Clova Genius (`v1.0`, `v1.2`, `v1.2.1` split-usr dan merged-usr) dengan guard SHA-256 pra-wipe dan backup penuh baru wajib.
- **Validasi microWakeWord pada Update Firmware:** memverifikasi kelengkapan 9 pustaka `opt/mww/lib/*`, bit eksekusi (`0111`) komponen KWS/supervisor, `usr/bin/kws_stdin`, serta validasi JSON aman `wakeword.json` dan `config.json` tanpa memutus kompatibilitas v1.0 tanpa `jarvis.tflite`.
- **Pengujian & status:** Fresh Install reinstall lulus uji fisik 2 kali menurut pemilik proyek (seluruh fungsi normal, deteksi LAN berjalan, proteksi ECC historis bekerja dengan backup terverifikasi); uji offline penuh lulus 182 tes Go top-level (`399` total, `0 FAIL`, `0 SKIP`). **Validasi komunitas masih menunggu**, label binary tetap **Universal RC7.2 LAB (kandidat uji)**, dan kasus wake word komunitas masih menunggu balasan diagnostik (**akar masalah wake word belum diklaim teratasi**).
- SHA-256 ZIP: `2da5d864a0cd315d52d524d48a2cc508310714873e498fe376b5ed0429c8f865` | [Panduan instalasi](docs/INSTALL-RC7.2.md) | [Prarilis RC7.2](https://github.com/bapul-droid/clova-genius/releases/tag/v1.2.1-universal-rc7.2) | [Kode sumber RC7.2](https://github.com/bapul-droid/clova-genius/tree/v1.2.1-universal-rc7.2)

## Universal RC7.1 (prarilis) - 2026-12-18

- Fresh Install mendukung penggantian MNIROY Xiaozhi yang kompatibel. Pemeriksaan backup, identitas perangkat, NAND, dan ECC tetap berlaku.
- Update Firmware dipertahankan dari RC7; tidak perlu Fresh Install untuk memperbarui Clova Genius yang kompatibel.
- Fresh Install lulus uji fisik menurut pemilik proyek. Empat paket MNIROY Xiaozhi lulus uji offline; 177 tes Go dan 44 pemeriksaan sebelum penghapusan lulus.
- [Panduan instalasi](docs/INSTALL-RC7.1.md) | [Prarilis RC7.1](https://github.com/bapul-droid/clova-genius/releases/tag/v1.2.1-universal-rc7.1)


All notable changes to the Clova ON+ (Amlogic A113X) Xiaozhi firmware, optional integrations, and Windows Installer are documented in this file.


## v1.2.1 Universal RC5.4.1 — 17 Desember 2026 — Prarilis komunitas

**Prarilis untuk tester komunitas, bukan rilis stabil.** Windows 10/11 x64. [Unduh ZIP, SHA-256, panduan tester, dan formulir laporan](https://github.com/bapul-droid/clova-genius/releases/tag/v1.2.1-universal-rc5.4.1).

Paket dibuat dari artefak beku `a09ec67` tanpa rebuild. Dari isi ZIP, hanya satu alamat berformat MAC dalam changelog yang disamarkan. EXE, firmware, dan proteksi NAND tidak berubah.

**SHA-256 ZIP distribusi:** `b4a6ec576356e5928f2997aa2ece6dd08cb87af16b476ae79c11aa66f77e87b9`.

Deteksi LAN dan pesan saat akses SSH belum aktif sudah diuji pada kandidat ini. Tabel membedakan uji fisik pada kandidat sebelumnya dari uji langsung pada RC5.4.1.

| Pengujian kumulatif | Status |
| --- | --- |
| Fresh Install selektif, firmware pabrik `1.2040.70` | **Lulus fisik di RC5.3**; jalur dipertahankan di RC5.4.1. |
| Restore Original Firmware, `1.2040.70` | **Lulus fisik di RC5.1–RC5.3**; jalur dipertahankan di RC5.4.1. |
| Wi-Fi tersambung otomatis tanpa portal AP | **Lulus fisik di RC5.3**; dipertahankan di RC5.4.1. |
| Sapaan Dewi, wake word Alexa, percakapan Xiaozhi | **Lulus fisik di RC5.3**; dipertahankan di RC5.4.1. |
| Deteksi LAN, pilihan target, dan pesan saat SSH belum aktif | **Lulus fisik di RC5.4.1**. |
| Configure SSH Access via USB, key-only, dan verifikasi sidik jari host key | **Lulus fisik di RC2**; jalur dipertahankan. |
| Pengujian offline kedua revisi, `go vet` dan pemeriksaan Windows | **Lulus**: 144 lulus / 0 gagal; GUI 9/9, deteksi LAN 11/11, Windows 4/4, pemeriksaan live lulus. |
| Fresh Install dan Restore, firmware pabrik `1.2019.62` | **Lulus offline; uji fisik menunggu tester komunitas**. |
| Update Firmware Tier 4 pada Universal RC5.4.1 | **Lulus offline saja**; belum diuji ulang secara fisik pada paket ini. |

## v1.2.1 Universal RC2 - 16 Desember 2026 - Pre-release

- Mode baru **Configure SSH Access**: menambah, mengganti atau mencabut satu public key Ed25519 lewat kabel USB, tanpa reflash dan tanpa mengubah Wi-Fi, aktivasi Xiaozhi maupun berkas lain. Hanya `authorized_keys` dan flag `enable_ssh` yang ditulis, tanpa password root dan tanpa kunci privat di installer.
- Satu paket melayani firmware pabrik yang kompatibel (Fresh Install) dan klien Xiaozhi v1.1/v1.2 (Update Firmware Tier 4). Kunci SSH yang sudah terdaftar tetap bertahan setelah Update Firmware.
- Dialog sukses menampilkan sidik jari host key perangkat (SHA256) untuk dicocokkan saat koneksi pertama. Mode SSH tidak melakukan reboot otomatis.
- Dokumentasi baru: `docs/SSH-GUIDE-ID.md` dan `docs/TUTORIAL-FACEBOOK-ID.md`.
- **Lulus pengujian fisik:** Configure SSH Access, autentikasi SSH key-only, verifikasi sidik jari host key, monitoring realtime dan percakapan Xiaozhi.
- **Belum diuji ulang secara fisik pada paket ini:** Fresh Install dan Update Firmware. Keduanya memakai baseline pengujian sebelumnya dan lulus uji offline; perlakukan keduanya sebagai belum terverifikasi untuk RC2.
- Status tetap **pre-release**.

- [Unduhan dan SHA-256](https://github.com/bapul-droid/clova-genius/releases/tag/v1.2.1-rc2). SHA-256 ZIP 1b26766f9b18b3493c5d38a4ac467ece1749c532479e4545ed90cdb328f8569c.

## v1.2.1 - 16 Desember 2026 - Prarilis Tier 4

- Dewi membacakan kode aktivasi saat diperlukan. Tekan O untuk mengulang tanpa reboot.
- Installer menyediakan Salin Kode dan Buka xiaozhi.me jika akses LAN dan SSH tersedia. Diagnostik USB, batas waktu dan pemilihan unit di LAN diperjelas.
- Update Firmware memakai checkpoint lokal dan memeriksa SHA-256 klien sebelum mengganti dua berkas. Bootloader, konfigurasi dan komponen vendor tetap di perangkat.
- Fresh Install diblokir. Test RAM Boot Only menjadi pilihan awal. Paket ini tidak mendukung firmware pabrik.
- Uji offline pada dua basis mencakup rekonstruksi, penolakan data rusak, simulasi penggantian dan rollback. Belum ada uji Windows ke NAND untuk paket publik ini.

- [Unduhan dan SHA-256](https://github.com/bapul-droid/clova-genius/releases/tag/v1.2.1). SHA-256 ZIP 99a43e648bb950dc29fcc945ad3edf4aead2ec5a85c7e9bca4dd6304c7aa91a3.

## [1.2.0] - 2026-12-14

- [Windows 10/11 x64 installer, firmware, drivers and guide](https://github.com/bapul-droid/clova-genius/releases/tag/v1.2). ZIP SHA-256 `14c903321391caf77dcd87dc0144d667fd4f06c716b6ea725113f63c025746be`.
- Ships the user-tested v1.2.0-rc2 ARM64 client unchanged. The release metadata reports 1.2.0.
- Improved quiet FOLLOWUP detection with a 600 ms pre-roll, 80 RMS minimum, 1.7 times the adaptive noise floor and three 60 ms frames. Global gain remains 2.5.
- Removed duplicate Bluetooth mode confirmations and retained separate connection notifications. Device Plane supports Bearer credentials and masks secrets in connection logs.
- Verified 51 installer tests, Windows x64 vet, reproducible EXE, 41 package checks and all 2,137 rootfs entries against the v1.1.0-rc2 base. Only the client and release metadata changed. Full Windows-to-NAND installation remains untested on hardware.

## Historical v1.1 development notes

These experiments predate v1.2. The current package includes Alexa and Jarvis, the Wi-Fi portal and the original startup chime. Experimental custom wake words are excluded.

### Added
- Custom Indonesian wake words Clova and Nara using quantized microWakeWord v2 models, with Alexa fallback and experimental LAN configuration without reflashing.
- Wi-Fi provisioning prototype: long-press Mute for five seconds, temporary AP and mobile setup portal, multiple saved networks, connection testing and rollback.

### Testing and known issues
- Custom wake words have been deployed experimentally on two devices; real-world sensitivity and cross-trigger calibration remain in progress.
- Wi-Fi provisioning passed internal tests, but physical AP switching and recovery still require validation. The latest reported AP test lost SSH connectivity.
- Restoration of the original offline boot welcome chime is planned, not yet verified.

### Changelog policy
Record notable additions, fixes, security changes and known issues under Unreleased with each update. Move entries to a dated version section only when the release is validated. Keep experimental features separate from stable release claims.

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
