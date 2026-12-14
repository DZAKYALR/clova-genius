# Clova Xiaozhi Edition v1.0 (LINE Clova ON+ / NL-S300KRL)

Firmware **Clova Xiaozhi Edition v1.0** dan **Native Windows 10/11 64-bit GUI Installer** untuk speaker pintar **LINE Clova ON+** (Amlogic A113X `axg_s420_v03`), dirancang untuk pengguna umum dengan backend default **Xiaozhi / Tenclass (`https://xiaozhi.me`)**.

[Lihat foto dan spesifikasi speaker CLOVA ON+ (NL-S300KRL) di LG U+](https://www.lguplus.com/smart-home/device/IOT1000114)

<table>
  <tr>
    <th>Speaker Clova ON+</th>
    <th>Installer Windows</th>
  </tr>
  <tr>
    <td align="center"><a href="docs/images/clova-on-plus.jpg"><img src="docs/images/clova-on-plus.jpg" alt="Speaker Clova ON+ dengan LED hijau" width="135"></a></td>
    <td align="center"><a href="docs/images/windows-installer-v1.1-startup-audio-rc-r2.jpg"><img src="docs/images/windows-installer-v1.1-startup-audio-rc-r2.jpg" alt="Tampilan Clova Xiaozhi Installer v1.1 Startup Audio RC r2 di Windows" width="180"></a></td>
  </tr>
</table>

## Unduh Installer Windows v1.0

- [Unduh paket Windows 10/11 x64 (.zip)](https://github.com/bapul-droid/clova-genius/releases/download/v1.0/Clova-Xiaozhi-v1.0-Windows-x64.zip)
- [Checksum SHA-256](https://github.com/bapul-droid/clova-genius/releases/download/v1.0/Clova-Xiaozhi-v1.0-Windows-x64.zip.sha256)
- [Release v1.0 dan petunjuk instalasi](https://github.com/bapul-droid/clova-genius/releases/tag/v1.0)

Ekstrak seluruh ZIP agar EXE, firmware, driver, dan panduan tetap dalam satu folder. Jalankan **Test RAM Boot Only** dan verifikasi backup dari unit yang sama sebelum menulis firmware. **Update Firmware** paket ini bukan jalur downgrade bersih dari wifi-lab atau v1.1.

## Status Versi & Changelog

- **[v1.1.0-rc2 — Pre-release](https://github.com/bapul-droid/clova-genius/releases/tag/v1.1.0-rc2):** kandidat rilis dengan perbaikan keamanan token Device Plane. Token tidak lagi tampil di log, dan konfigurasi token lama tetap kompatibel. Paket ini telah diuji offline, belum pada perangkat fisik.
- **[v1.0.0 — Stable](https://github.com/bapul-droid/clova-genius/releases/tag/v1.0):** firmware dan Windows Installer.
- [Riwayat perubahan lengkap (CHANGELOG.md)](CHANGELOG.md)

Fitur eksperimental dicatat terpisah dan tidak otomatis menjadi bagian dari paket rilis.

## Fitur Utama (Core Firmware — 100% Mandiri Tanpa Server Privat)

- **Default Xiaozhi / Tenclass (`xiaozhi.me`)**: Setiap pengguna mengaktivasi perangkat dengan akun Xiaozhi masing-masing dan bebas mengonfigurasi **MCP Endpoint** sendiri di portal `xiaozhi.me`.
- **Wake Word Lokal (`microWakeWord` "Alexa")**: Berjalan lokal di perangkat (TFLite C), rendah latensi, otomatis kembali aktif setelah percakapan.
- **Percakapan Natural**: On-demand WebSocket (tanpa idle drop/beep berkala), sapaan awal (`greet.raw`) & penutup (`goodbye.raw`) tersinkron dengan volume utama, follow-up conversation, barge-in, dan audio arbitration ala K10.
- **LED RGB & 4+1 Tombol Fisik**:
  - `O` (tekan): Wake / barge-in; `O` (double-click): Stop media permanen + langsung listening.
  - `+` / `-`: Volume naik / turun (sinkron untuk suara AI, media, dan Bluetooth).
  - `Mute`: Bisukan mikrofon (LED merah).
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
├── core-firmware/             # Firmware publik Clova Xiaozhi Edition v1.0
│   ├── client/                # Go voice client, on-device MCP, audio mixer, optional device plane
│   ├── bluetooth/             # BlueZ/BlueALSA config, LADSPA EQ C plugin, HCI attach, clova-bt-ctl
│   ├── kws/                   # microWakeWord Alexa wrapper & config
│   ├── system/                # S99xiaozhi, S55dropbear (opt-in), clova-led, config templates
│   └── builder/               # Builder public rootfs (DLP-verified) & Windows RNDIS RAM-boot initrd
├── optional-integrations/     # Modul integrasi opsional (dipisahkan dari firmware publik)
│   └── genius-v3/             # Contoh konfigurasi & bridge integrasi ekosistem Genius V3
├── windows-installer/         # Native Windows 10/11 64-bit GUI Installer (.exe, Go murni)
│   ├── cmd/installer/         # Entry point GUI/CLI + manifest UAC/ComCtl32/DPI
│   ├── internal/usb/          # Native Windows winusb.dll + setupapi.dll (tanpa libusb/Python)
│   ├── internal/ramboot/      # Amlogic AXG U-Boot uploader (256 KiB window, 16 KiB bulk, retry)
│   ├── internal/netcfg/       # Auto-konfigurasi adapter RNDIS Windows (192.168.77.2/30)
│   ├── internal/sshflash/     # Native Go SSH: HW verify, mandatory backup, fresh/update/restore
│   ├── internal/gui/          # Native Win32 64-bit GUI (progress bar, live log, auto USB detect)
│   └── scripts/               # Reproducible cross-compile & manifest generator
└── docs/                      # Audit MNIROY USB, panduan build, dan panduan recovery
```

## Dokumentasi & Lisensi

- Audit kegagalan USB bulk transfer Windows MNIROY & solusinya: [`docs/MNIROY-WINDOWS-USB-AUDIT.md`](docs/MNIROY-WINDOWS-USB-AUDIT.md)
- Panduan Build Firmware & Windows Installer `.exe`: [`docs/BUILD-WINDOWS-INSTALLER.md`](docs/BUILD-WINDOWS-INSTALLER.md)
- Panduan Recovery & Restore Original Firmware: [`docs/RECOVERY-GUIDE.md`](docs/RECOVERY-GUIDE.md)
- Integrasi Opsional Genius V3: [`optional-integrations/genius-v3/README.md`](optional-integrations/genius-v3/README.md)
- Lisensi Komponen Pihak Ketiga: [`LICENSES.md`](LICENSES.md)
