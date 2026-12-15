# Changelog — Clova Xiaozhi Edition

All notable changes to the Clova ON+ (Amlogic A113X) Xiaozhi firmware, optional integrations, and Windows Installer are documented in this file.

## [1.2.1] - 2026-12-15 (Release Candidate: User Experience & Compatibility)

- **Kode aktivasi dibacakan otomatis** dengan suara Dewi setelah chime startup, dari aset PCM tertanam 48 kHz stereo; tombol O mengulanginya tanpa reboot.
- **Installer menampilkan kode aktivasi** dengan tombol "Salin Kode" dan "Buka xiaozhi.me"; pemilihan host LAN memakai SSH-terbuka lebih dulu, tanpa IP tetap.
- **Diagnostik USB Boot Mode** dalam bahasa manusia beserta langkah perbaikan, juga pada pesan habis waktu 120 detik. Pesan galat LAN/SSH kini menuntun.
- **SSH native terverifikasi**: tidak ada `ssh.exe`, `scp.exe`, `plink`, `pscp`, `winscp`, atau `sshpass`, di sumber maupun di biner.
- **Mekanisme rilis dirapikan**: satu sumber versi, audit dan packaging membaca versi dari nama paket / `edition.go`; skrip yang menulis ulang sumber diam-diam digantikan `package_release.py`.
- **Atribusi MNIROY** ditambahkan di `LICENSES.md`; perbandingan upstream ada di [audit MNIROY](docs/MNIROY-UPSTREAM-AUDIT.md). Tidak ada kode atau aset MNIROY yang didistribusikan ulang.
- Uji: seluruh unit test klien & installer PASS, `go vet` Windows bersih, kedua biner reprodusibel, audit paket 46 pemeriksaan PASS. Hanya 2 dari 2.137 entri rootfs berubah.
- Belum diuji di perangkat fisik: kualitas akustik pembacaan kode dan pemasangan penuh Windows → NAND. Rincian di [laporan uji RC](docs/RELEASE-v1.2.1-rc1.md) dan [backlog](docs/BACKLOG-v1.2.1.md).

## [1.2.0] - 2026-12-14

- [Windows 10/11 x64 installer, firmware, drivers and guide](https://github.com/bapul-droid/clova-genius/releases/tag/v1.2). ZIP SHA-256 `14c903321391caf77dcd87dc0144d667fd4f06c716b6ea725113f63c025746be`.
- Ships the user-tested v1.2.0-rc2 ARM64 client unchanged. The release metadata reports 1.2.0.
- Improved quiet FOLLOWUP detection with a 600 ms pre-roll, 80 RMS minimum, 1.7 times the adaptive noise floor and three 60 ms frames. Global gain remains 2.5.
- Removed duplicate Bluetooth mode confirmations and retained separate connection notifications. Device Plane supports Bearer credentials and masks secrets in connection logs.
- Verified 51 installer tests, Windows x64 vet, reproducible EXE, 41 package checks and all 2,137 rootfs entries against the v1.1.0-rc2 base. Only the client and release metadata changed. Full Windows-to-NAND installation remains untested on hardware.

## [1.2.0-rc2] - 2026-12-14

- Tune quiet FOLLOWUP detection, extend pre-roll to 600 ms and count speech immediately after handoff.
- [RC2 calibration and rollback](docs/RELEASE-v1.2.0-rc2.md)

## [1.2.0-rc1] - 2026-12-14

- Added a separate FOLLOWUP voice gate with a 180 ms onset and unchanged wake sensitivity.
- Suppressed duplicate local Bluetooth mode prompts after Xiaozhi TTS. Kept a local fallback for zero-frame responses.
- Extended secret redaction and added DSP replay, WebSocket and Bluetooth regression tests.
- [Incremental client release notes](docs/RELEASE-v1.2.0-rc1.md)

## [1.1.0-rc2] — 2026-12-13 (Release Candidate: Device Plane token hardening)

**Offline-tested only.** This build fixes a credential leak in the Device Plane
client. It is verified by unit tests, a reproducible build and the package audit,
but it has **not** been flashed to hardware — Clova #1 and Clova #2 are untouched.
Promote to a stable release only after one device cycle: cold boot, Device Plane
up with a Bearer token, and Device Plane up with the legacy query-string token.

### Core Firmware (`core-firmware/`)
- **Device Plane token is no longer logged, and can be separated from the URL.** The client printed the Device Plane URL verbatim on every successful connection, and `S99xiaozhi` redirects client stdout to `/tmp/xiaozhi-live.log`, so a token placed in the query string (`wss://…/device/ws?token=…`) — the only supported path until now — was written to that log.
  - A new `device_plane_token` key in `/etc/xiaozhi/config.json` (or `CLOVA_DEVICE_PLANE_TOKEN` / `GENIUS_DEVICE_TOKEN`) is sent as `Authorization: Bearer <token>`, so the token never enters the URL.
  - **Legacy configuration keeps working:** when `device_plane_ws_url` already carries `?token=…`, that URL is dialed verbatim, so a server that reads the token from the query string needs no change.
  - No URL, token or credential reaches the log: the success line prints only `scheme://host/path` (query and userinfo dropped), and the reconnect line is scrubbed so neither a dial error nor a parse error can leak the token.
  - Device Plane stays optional and off by default — `Enabled()` still depends on `device_plane_ws_url`; a token alone enables nothing.
  - No other feature changed and no new feature was added. Six new security tests (Bearer header, legacy query-token compatibility, redacted success and error logs, still disabled without a URL) plus the full client suite pass with no regression.
  - Closes item 4 of `NEXT-VERSION-v1.2.md`.
- Package: only `usr/local/bin/clova-xiaozhi-v2` differs from the frozen v1.1 rootfs; the boot chain and the installer are **byte-identical** to the previous candidate.

## [1.1.0] — 2026-12-12 (Stable Release)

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
  - **Fixed: switching back to the default wake word (Alexa) always reported a failure.** The default is stored as the *absence* of `/etc/xiaozhi/wakeword.json`, so the manager read it back as `""`; the portal compared that with the requested `"alexa"` as raw strings and rejected a save that had in fact succeeded — the phone showed *"Kata pemicu tidak tersimpan di perangkat."* while the device was already back on Alexa. Choosing Jarvis was unaffected, which is why it survived the first round of testing. `effectiveWakeWord()` now names the model that will actually load and every comparison and display goes through it, so `""` and `"alexa"` are the same choice; the manager reports the same model in its read-back, and the "unchanged" notice now states the phrase the device is listening for instead of a bare "tidak berubah". The server-only path never had the asymmetry (its default is `""` on both sides). Regression tests drive the real config writer and reader, so they fail on the old code.
  - **Fixed: the microphone log line named "Alexa" even when Jarvis was loaded.** `[MIC] Mikrofon aktif (… + Alexa)` was a fixed string, so a device running Jarvis still logged Alexa — exactly the ambiguity this feature is supposed to remove. The line now names the model that was actually started (`… + JARVIS`).
  - **Fixed: the boot banner reported v1.0 on a v1.1 device.** `Clova Xiaozhi Edition v1.0 (Tenclass)` was compiled in, so the first line of every boot log contradicted the release the device was actually running — the one line anyone checks to confirm new firmware landed. The client now reads `CLOVA_VERSION` from `/etc/clova-release`, the same file the rootfs builder writes and the release audit verifies, with a compiled-in fallback if the file is missing; so a device updated in place and a device flashed from the package report the same version.
  - **Jarvis sensitivity is a known, accepted limitation of v1.1.** Jarvis still needs to be called more deliberately than Alexa, because the upstream `hey_jarvis` model itself peaks lower (0.986–0.995 versus >0.99 for Alexa) and its cutoff cannot be lowered further without eroding the false-trigger margin. Alexa therefore remains the **default**. No recalibration and no retraining were done for v1.1; improving Jarvis is v1.2 work. Documented in the release notes and `docs/WAKE-WORD-CALIBRATION.md`.
  - See `docs/WIFI-PROVISIONING.md` and `docs/WAKE-WORD-CALIBRATION.md`.

### Windows Installer (`windows-installer/`)
- **Version-agnostic packaging:** the firmware rootfs is discovered by pattern (`clova-xiaozhi-*-rootfs.tar.gz`) instead of a hardcoded `v1.0` filename, so shipping v1.1 needed no installer code change and a mismatch now stops the run before anything is written to NAND (zero or two rootfs files in `firmware/` is a fatal error).
- The product version lives in exactly one place (`internal/edition`: `Version = "1.1"`, `Name = "Clova Xiaozhi Edition v1.1"`) and feeds the window title, the log header, the backup metadata and the embedded UAC manifest description — so no part of the package can still claim v1.0.
- The wake word chosen in the installer is written to `/mnt/sys/etc/xiaozhi/wakeword.json` alongside the Wi-Fi and server settings, through the same normalizing writer the portal uses; a value whose model is not shipped is refused, not written silently.
- `scripts/build_windows.sh` passes `-buildvcs=false`, so the release build no longer fails when the checkout's VCS status is unavailable.
- **A configuration write made a valid backup look like new damage, so the next operation was refused.** The comparison treated the UBIFS allocation counters (`good_ec`, `empty_ec`, `good_vid`) as part of the ECC fingerprint. Those counters say where the file system currently keeps its data, not how healthy the flash is: every write to `/mnt/sys` — every Configure Only, every Update Firmware — erases and rewrites erase blocks on mtd1, so they legitimately move. On Clova #2 the sequence was: Backup Only recorded one damaged block, Configure Only accepted that backup and saved the settings, and the very next operation was refused with *"pola ECC berbeda dari kondisi perangkat sekarang"* — the fault was byte-for-byte the same block, only the file system had moved. The comparison now rests solely on the evidence of physical damage: which blocks fail their EC header read, and how many ECC failures each produces. A newly damaged block still blocks (and the message names it), a recorded block that starts failing harder still blocks, and the total failure count is still compared — but normal UBIFS churn no longer invalidates a verified baseline. The same comparison is used by the RAM boot diagnostic and the write gate, and a table test now drives both with the same fixtures so they cannot classify a finding differently.
- **A verified backup of this very device was refused as "a backup of another device".** The device tie pinned the **`mtd0` (`bootloader_boot_ro`) dump**: the manifest's `mtd0-ecc.bin` hash had to still match the live bootloader. That dump is not reproducible. `mtd0` carries the U-Boot environment area (blocks 24–25, `0x300000`–`0x340000`), whose cells are marginal: in one backup the never-written partition read clean (`ecc_failed=0`, real contents — `Board_id=3`, `bootargs=…`), and in the next the same 64 pages came back as `0xFF` with `ecc_failed=64`. Two backups of **one** device therefore pinned different `mtd0` hashes (`9c0d1e2f…` vs `3a4b5c6d…`), and the second could never match a live read producing the other variant — on Clova #2, Fresh Install was refused even though the backup was this unit's own and recorded **identical** mtd1 damage (block 414, `failed_delta=4`). The tie now uses the partition that actually carries the unit identity — **`mtd2` (`nv_ro`)**, which holds `dev_serial_num`, the radio id and the hobot id. The evidence that this is the right anchor: it is **stable** (both Clova #2 backups pin a byte-identical `mtd2-ecc.bin`, `5e6f7a8b…`, while `mtd0` and `mtd3` both differ), it **separates units** (Clova #1's `nv_ro` is `1a2b3c4d…`, `dev_serial_num=10000001`, versus Clova #2's `5e6f7a8b…`, `dev_serial_num=20000002`, so a foreign backup is still refused), and the installer never writes it. The live identity partition is read up to three times before declaring a different device — one NAND read is not always reproducible, which is the lesson `mtd0` taught — and a mismatch that survives the retries quotes the digests actually read instead of just asserting a different unit. Nothing is loosened: the manifest must still verify, damage is still compared block by block, a backup with no identity dump is still refused, and `mtd0` remains a fallback for older backups that predate the identity pin.
- **The ECC gate could not find the backup it was supposed to accept, so every write mode was blocked.** The historical comparison read `nand-audit.txt` directly from the folder the operator selects, but that folder is the backup **root**: every backup the installer writes lands in a dated subfolder of it (`clova-full-backup-*`), so the report was never where the gate looked and no verified backup could ever clear a finding. The lookup now searches the selected folder *and* the backup subfolders inside it, newest first, and names the folder it searched in the log and in the dialog. The comparison itself is unchanged and still requires the audit report to match block-for-block, the manifest to verify, and the backup's pinned `mtd0` dump to match the live bootloader — so a backup from another device, or one that records a different fault, still does not clear the gate. A write refused by the audit now reports which folder was searched, why it did not help, and the two ways to supply a baseline: point "Folder Backup / Restore" at a folder holding a verified full backup, or run **Backup Only** once to record the current pattern. The set of modes the gate covers is now a named function with a test, so a mode cannot silently drift out of (or into) it again; **Backup Only** and **Test RAM Boot Only** stay outside the gate on purpose, because they are what produces the baseline that clears it.
- **"Test RAM Boot Only" no longer reports a healthy RAM session as a failure.** The read-only test fused three separate verdicts into one return value — is RAM Linux up, is SSH reachable, and what is the ECC condition of mtd1 — and returned a hard error as soon as `ec_ecc_err > 0`, which the GUI rendered as *"RAM Boot Only gagal"* even when RAM Linux, USB RNDIS and SSH were all fine. Reading an already-damaged block reproduces the same ECC failure on every boot, so that finding describes the NAND content, not the RAM boot. The three verdicts are now separate (`internal/sshflash/nand_audit.go`): the RAM/USB/SSH/hardware result stands on its own and is reported **ready**, the ECC finding is reported as its own warning naming the affected block, and the ECC protection moves to the gate where it belongs — NAND **writes**. A write is blocked by a new or unproven ECC finding, and allowed with a loud warning only when the pattern matches a SHA256-verified historical backup, so a device with one damaged EC header does not become permanently unserviceable. The mandatory backup-before-write guard is untouched, and the read-only test still writes zero bytes to NAND.

### Release Packaging
- `build_public_rootfs.py` gained `--mww-model-dir`, which ships `alexa.json`/`alexa.tflite`/`jarvis.json`/`jarvis.tflite` **explicitly** and drops the copies inherited from the base image. Previously the calibrated `jarvis.json` could not reach a release at all — a freshly flashed device would have kept whatever cutoff happened to sit in the base.
- `--version` writes `CLOVA_VERSION`; the Wi-Fi prompt list is now the exact 16 prompts `clova-wifi check` verifies (the stale `code.wav` the firmware never plays is gone), and the builder refuses any prompt that is not 48 kHz stereo 16-bit PCM.
- `--self-test` exercises every output guard without building anything (Jarvis cutoff must be `0.9` — `0.97`/`0.95`/`0.85` are refused; unreadable manifest, missing required entry, unlocked Bluetooth EQ preset and wrong prompt format are all refused). Run it before a release build.
- The image is now **byte-reproducible**: the gzip container is written with `mtime=0` and no embedded filename, so the same inputs produce the same bytes and the SHA256 published with a release can be reproduced by rebuilding.
- `scripts/audit_release_package.py` re-derives every release-note claim from the bytes actually in the built package — layout, installer version strings, `SHA256SUMS.txt`, boot-chain equality with v1.0, the four model hashes, both cutoffs, the **Wi-Fi manager digest** (so a stale build that cannot save the default wake word cannot ship), the absence of personal data, the plain (non-telemetry) engine and the 16 prompt formats — and exits non-zero on any mismatch. It also pins the **installer digest** and greps the binary for the RAM-session wording, for the ECC-baseline guidance, for the statement that only damage evidence is compared and for the fact that a backup is tied to this unit by the identity partition (`mtd2`/`nv_ro`) rather than the bootloader, so none of these can ship again: the build that reported a healthy RAM session as "RAM Boot Only gagal", the one that blocked every write without telling the operator how to supply a baseline, the one that refused a valid backup merely because configuration had been written, and the one that called a verified backup of this very unit a backup of another device. Verified against deliberately tampered packages (cutoff reverted to 0.97, installer relabelled v1.0, a personal file slipped in, the pre-fix Wi-Fi manager swapped back in, and all four earlier installers swapped back in); all eight were caught.

### Final v1.1 artifacts (Clova #1)

- `firmware/clova-xiaozhi-v1.1-rootfs.tar.gz` — 74 981 862 B, SHA256 `83b6e6e8544bc280ef66e0342bcb13c64073e9574d04f1d046842fa934bfdbe1`, byte-reproducible across repeated builds. It differs from the first v1.1 image in **exactly two** files, both of them binaries proven on Clova #1:
  - `opt/clova-wifi/bin/clova-wifi`, `7c9bd68e…` → `621996736161df6762690ece1b92fdfe3fd6ace93b482709df0c2edfa40660a9` (the earlier build rejected saving the default wake word).
  - `usr/local/bin/clova-xiaozhi-v2`, `190bc8fb…` → `b4a6797bad1a627e29ed6ea84bc5b2ed920b89b1cc5b181e03cc660c96d4bdb6` (the mic log line named "Alexa" even when Jarvis was loaded, and the boot banner claimed v1.0).
- `ClovaXiaozhiInstaller.exe` — 7 556 608 B, SHA256 `464a8a5aff3c891312e6ec01083ebbc0189c2e7a443c62676ab68f040c7f578a`, byte-reproducible across repeated builds. The firmware inside this package is byte-identical to the frozen v1.1 image above; the only changes are in the installer.
- Boot chain (`clova-128m-final.dtb`, `vmlinuz-6.12.32-current-meson64`, `initrd-clova-installer.cpio.gz`) byte-identical to the hardware-tested v1.0.
- Device verification: the three binaries in the image (`clova-xiaozhi-v2`, `clova-wifi`, `kws_stdin`) hash-match what runs on Clova #1, and the wake word choice survived **three consecutive cold boots** (Jarvis loaded each time from `/etc/xiaozhi/wakeword.json`; removing the file returned the device to Alexa).

### Physical test status (v1.1)

Recorded with the build that was actually run, and stated the same whether or not the result is good. Full matrix in `docs/TEST_MATRIX.md`.

- **Backup Only** — PASS. Two complete backups on Clova #2, both verifying **10/10** against their own `SHA256SUMS.txt`.
- **Test RAM Boot Only** — PASS on build `c7e6aa80…` and later. On the first v1.1 build (`1646c4bb…`) it wrongly reported *"RAM Boot Only gagal"* for a healthy RAM session (bug 1).
- **Configure Only** — PASS on build `c7e6aa80…`. It was blocked on `f4796832…` (bug 2).
- **Fresh Install** — PASS on the shipped build `464a8a5a…`, owner-confirmed: *"Fresh Install v1.1 pada Clova #2 berhasil dan seluruh fungsi normal."* It was refused on `c7e6aa80…` (bug 3) and on `1fac6e35…` (bug 4).
- **Update Firmware** — **not tested on hardware.** No `clova-checkpoint-*` folder exists anywhere, and an Update always creates one; the v1.0 release notes already warned that this mode was unverified.
- **Restore Original** — **not tested on hardware.**
- **Portal from a real phone** — the Android fixes were verified over real HTTP; one wake-word-switching flow remains unconfirmed because the portal listener is bound to `wlan0` and can only be reached from a phone.
- **Clova #2** was used to test the installer only. The released rootfs is the one proven on **Clova #1**; no firmware changed after the freeze.

None of the untested items was completed by reflashing a device, and none will be — the firmware is frozen and the units were left untouched.

### Blueprints added in v1.1

- `docs/ARCHITECTURE.md` — system map, trust boundaries, single-source-of-truth table, reproducibility recipe.
- `docs/INSTALLER_ARCHITECTURE.md` — the six modes, the `Run()` pipeline, the NAND write path, the ECC gate in full.
- `docs/FIRMWARE_ARCHITECTURE.md` — on-device processes, file ownership, the frozen-v1.1 boundary, and the Device Plane deployment security recommendations (§2.4/§2.4.1: verify the client at the server, one token per device, and never log the token — the v1.1 client writes its full Device Plane URL, token included, to `/tmp/xiaozhi-live.log`).
- `docs/SAFETY_RULES.md` — every rule with the code that enforces it.
- `docs/ECC-NAND-NOTES.md` — how to read an audit report, the Clova #2 finding, all four bugs, backup validation, and why `mtd2` is the identity anchor.
- `docs/TEST_MATRIX.md` — what was tested, with which build, and what was not.
- `docs/ROADMAP.md` — what v1.2 will cover (boot time, equalizer, new wake-word candidates).
- `docs/HANDOVER-GITHUB-RELEASE.md` — the release procedure and the precondition for starting it.
- `AGENTS.md` — the rules an agent (or a person) must follow in this repository.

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
