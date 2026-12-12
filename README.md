# Clova Xiaozhi Edition v1.1 (LINE Clova ON+ / NL-S300KRL)

Firmware **Clova Xiaozhi Edition v1.1** dan **Native Windows 10/11 64-bit GUI Installer** untuk speaker pintar **LINE Clova ON+** (Amlogic A113X `axg_s420_v03`), dirancang untuk pengguna umum dengan backend default **Xiaozhi / Tenclass (`https://xiaozhi.me`)**.

> **Status: v1.1.0 — beku.** Firmware tidak berubah lagi pada siklus ini; yang
> masih menerima perbaikan hanya installer. Mulai dari sini:
> [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) ·
> [`docs/SAFETY_RULES.md`](docs/SAFETY_RULES.md) ·
> [`docs/TEST_MATRIX.md`](docs/TEST_MATRIX.md)

## Fitur Utama (Core Firmware — 100% Mandiri Tanpa Server Privat)

- **Default Xiaozhi / Tenclass (`xiaozhi.me`)**: Setiap pengguna mengaktivasi perangkat dengan akun Xiaozhi masing-masing dan bebas mengonfigurasi **MCP Endpoint** sendiri di portal `xiaozhi.me`.
- **Provisioning Wi-Fi lewat Captive Portal (v1.1)**: Tahan Mute lima detik membuka hotspot **`Clova-Setup-xxxx`** (tanpa sandi) dengan portal di `192.168.4.1`. Portal juga bisa mengubah **Server OTA** dan **kata pemicu** tanpa mengetik ulang sandi Wi-Fi dan tanpa aktivasi ulang.
- **Pilihan Kata Pemicu Alexa / Jarvis (v1.1)**: Dipilih dari portal **maupun** dari installer, memakai engine `microWakeWord` yang sudah ada di perangkat — tanpa flash ulang. Hanya **satu** model dimuat pada satu waktu; Alexa tetap menjadi bawaan.
- **Suara Dewi (v1.1)**: Notifikasi Bluetooth (masuk/keluar mode, ponsel terhubung/terputus) diucapkan dengan suara Dewi, bukan bip. Ditambah **chime startup + sapaan** *"Selamat datang. Perangkat siap digunakan."* dan 16 prompt portal berbahasa Indonesia.
- **Percakapan Natural**: On-demand WebSocket (tanpa idle drop/beep berkala), sapaan awal (`greet.raw`) & penutup (`goodbye.raw`) tersinkron dengan volume utama, follow-up conversation, barge-in, dan audio arbitration ala speaker pintar.
- **LED RGB & 4+1 Tombol Fisik**:
  - `O` (tekan): Wake / barge-in; `O` (double-click): Stop media permanen + langsung listening.
  - `+` / `-`: Volume naik / turun (sinkron untuk suara AI, media, dan Bluetooth).
  - `Mute`: Bisukan mikrofon (LED merah); tahan 5 detik: buka portal Wi-Fi.
  - `Bluetooth` (tahan 0.5 detik): Aktif/nonaktif mode **Bluetooth A2DP Speaker**.
- **Bluetooth A2DP Speaker + Locked Warm Bass EQ**:
  - LADSPA EQ in-process (`clova_bt_eq.so`) dengan preset terverifikasi:
    - Low-Shelf `125 Hz`: `+9.5 dB`
    - Kick-Punch `80 Hz`: `+3.8 dB`
    - Treble `7.5 kHz`: `+1.8 dB`
    - Makeup Gain: `+3.0 dB` + `45 Hz` subsonic HPF + `tanh` soft-limiter.
- **Kontrol Suara Bawaan (On-Device MCP)**: Atur volume (`self.audio_speaker.set_volume` / `adjust_volume`), aktif/nonaktif Bluetooth (`self.bluetooth.set_mode`), kontrol media lokal, dan cek status perangkat.
- **SSH Maintenance Opsional & Aman**: **Nonaktif secara default** (`S55dropbear` hanya aktif jika pengguna secara eksplisit mengaktifkannya beserta SSH public key sendiri).

## Arsitektur 3 Pilar Repository

```text
.
├── core-firmware/             # Firmware publik Clova Xiaozhi Edition v1.1
│   ├── client/                # Go voice client, on-device MCP, audio mixer, optional device plane
│   │   └── cmd/clova-wifi/    # Manager Wi-Fi + captive portal (v1.1)
│   ├── bluetooth/             # BlueZ/BlueALSA config, LADSPA EQ C plugin, HCI attach, clova-bt-ctl
│   ├── kws/                   # microWakeWord wrapper & config (Alexa + Jarvis)
│   ├── wifi-voice/            # 16 prompt portal (suara Dewi, 48 kHz stereo S16_LE)
│   ├── system/                # S99xiaozhi, S42wifi, S55dropbear (opt-in), clova-led, config templates
│   ├── tools/                 # clova-nand-tool (audit + dump ECC/RAW+OOB, O_RDONLY)
│   └── builder/               # Builder public rootfs (DLP-verified) & Windows RNDIS RAM-boot initrd
├── optional-integrations/     # Modul integrasi opsional (dipisahkan dari firmware publik)
│   └── genius-v3/             # Contoh konfigurasi & bridge integrasi ekosistem Genius V3
├── windows-installer/         # Native Windows 10/11 64-bit GUI Installer (.exe, Go murni)
│   ├── cmd/installer/         # Entry point GUI/CLI + manifest UAC/ComCtl32/DPI
│   ├── internal/usb/          # Native Windows winusb.dll + setupapi.dll (tanpa libusb/Python)
│   ├── internal/ramboot/      # Amlogic AXG U-Boot uploader (256 KiB window, 16 KiB bulk, retry)
│   ├── internal/netcfg/       # Auto-konfigurasi adapter RNDIS Windows (192.168.77.2/30)
│   ├── internal/sshflash/     # Native Go SSH: HW verify, mandatory backup, ECC gate, fresh/update/restore
│   ├── internal/orchestrator/ # Urutan langkah seluruh mode operasi (writesNAND)
│   ├── internal/gui/          # Native Win32 64-bit GUI (progress bar, live log, auto USB detect)
│   └── scripts/               # Reproducible cross-compile, audit paket, manifest generator
└── docs/                      # Blueprint arsitektur, keselamatan, matriks uji, ECC, roadmap
```

## Dokumentasi & Lisensi

**Blueprint (mulai di sini):**
- Peta sistem & batas kepercayaan: [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md)
- Aturan keselamatan yang tidak boleh dilanggar: [`docs/SAFETY_RULES.md`](docs/SAFETY_RULES.md)
- Arsitektur installer & gerbang ECC NAND: [`docs/INSTALLER_ARCHITECTURE.md`](docs/INSTALLER_ARCHITECTURE.md)
- Arsitektur firmware di perangkat: [`docs/FIRMWARE_ARCHITECTURE.md`](docs/FIRMWARE_ARCHITECTURE.md)
- Matriks pengujian (apa yang sudah/belum diuji): [`docs/TEST_MATRIX.md`](docs/TEST_MATRIX.md)
- Catatan ECC NAND, `mtd2`, dan validasi backup: [`docs/ECC-NAND-NOTES.md`](docs/ECC-NAND-NOTES.md)
- Roadmap v1.2: [`docs/ROADMAP.md`](docs/ROADMAP.md)
- Handover GitHub Release: [`docs/HANDOVER-GITHUB-RELEASE.md`](docs/HANDOVER-GITHUB-RELEASE.md)

**Panduan lain:**
- Audit kegagalan USB bulk transfer Windows MNIROY & solusinya: [`docs/MNIROY-WINDOWS-USB-AUDIT.md`](docs/MNIROY-WINDOWS-USB-AUDIT.md)
- Panduan Build Firmware & Windows Installer `.exe`: [`docs/BUILD-WINDOWS-INSTALLER.md`](docs/BUILD-WINDOWS-INSTALLER.md)
- Panduan Recovery & Restore Original Firmware: [`docs/RECOVERY-GUIDE.md`](docs/RECOVERY-GUIDE.md)
- Provisioning Wi-Fi: [`docs/WIFI-PROVISIONING.md`](docs/WIFI-PROVISIONING.md)
- Kalibrasi kata pemicu: [`docs/WAKE-WORD-CALIBRATION.md`](docs/WAKE-WORD-CALIBRATION.md)
- Integrasi Opsional Genius V3: [`optional-integrations/genius-v3/README.md`](optional-integrations/genius-v3/README.md)
- Lisensi Komponen Pihak Ketiga: [`LICENSES.md`](LICENSES.md)
