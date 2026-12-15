# Clova Xiaozhi Edition v1.2.1

Firmware LINE Clova ON+ **NL-S300KRL** (Amlogic A113X) dengan installer portabel untuk Windows 10/11 x64. Layanan bawaan menggunakan [Xiaozhi](https://xiaozhi.me). Integrasi Genius V3 bersifat opsional.

**[Unduh Windows Installer v1.2](https://github.com/bapul-droid/clova-genius/releases/download/v1.2/Clova-Xiaozhi-v1.2-Windows-x64.zip)** | [Checksum SHA-256](https://github.com/bapul-droid/clova-genius/releases/download/v1.2/Clova-Xiaozhi-v1.2-Windows-x64.zip.sha256) | [Catatan rilis](https://github.com/bapul-droid/clova-genius/releases/tag/v1.2) | [Changelog](CHANGELOG.md)

> **v1.2.1 masih release candidate**, belum diterbitkan. Paket RC, laporan uji, dan rollback ada di [laporan uji RC](docs/RELEASE-v1.2.1-rc1.md). Unduhan stabil saat ini tetap v1.2.

[Lihat foto dan spesifikasi speaker CLOVA ON+ (NL-S300KRL) di LG U+](https://www.lguplus.com/smart-home/device/IOT1000114)

<table>
  <tr>
    <th>Speaker Clova ON+</th>
    <th>Installer Windows (tampilan v1.1)</th>
  </tr>
  <tr>
    <td align="center"><a href="docs/images/clova-on-plus.jpg"><img src="docs/images/clova-on-plus.jpg" alt="Speaker Clova ON+ dengan LED hijau" width="135"></a></td>
    <td align="center"><a href="docs/images/windows-installer-v1.1-startup-audio-rc-r2.jpg"><img src="docs/images/windows-installer-v1.1-startup-audio-rc-r2.jpg" alt="Tampilan Clova Xiaozhi Installer v1.1 Startup Audio RC r2 di Windows" width="180"></a></td>
  </tr>
</table>

## Perubahan v1.2.1 (release candidate)

- **Kode aktivasi dibacakan otomatis** dengan suara Dewi setelah chime startup; tombol O mengulanginya tanpa reboot.
- **Installer menampilkan kode aktivasi** dengan tombol **Salin Kode** dan **Buka xiaozhi.me** — aktivasi bisa selesai tanpa mendengar speaker.
- **Diagnostik USB Boot Mode** dalam bahasa manusia beserta langkah perbaikannya, termasuk saat menunggu U-Boot habis waktu.
- **SSH native** di dalam `.exe`: tidak ada `ssh.exe`, `scp.exe`, atau `plink`.
- Perbandingan dengan proyek MNIROY: [`docs/MNIROY-UPSTREAM-AUDIT.md`](docs/MNIROY-UPSTREAM-AUDIT.md). Backlog: [`docs/BACKLOG-v1.2.1.md`](docs/BACKLOG-v1.2.1.md).

## Perubahan v1.2

- **Percakapan lanjutan** lebih peka saat LED ungu menyala. Buffer audio 600 ms membantu menangkap awal kalimat.
- **Bluetooth** memberi satu konfirmasi saat mode diubah lewat suara. Notifikasi ponsel tersambung dan terputus tetap terpisah.
- **Device Plane** mendukung autentikasi Bearer dan menyamarkan token di log koneksi.

## Pemasangan

1. Unduh ZIP. Jalankan perintah PowerShell berikut di folder unduhan dan cocokkan hasilnya dengan SHA-256 di bawah.
2. Ekstrak seluruh ZIP. Biarkan folder firmware dan drivers berdampingan dengan EXE.
3. Baca **README-WINDOWS.txt**, jalankan **Test RAM Boot Only**, lalu **Backup Only**. Simpan backup terverifikasi dari speaker yang sama sebelum menulis firmware.
4. Gunakan **Update Firmware** untuk perangkat yang sudah memakai edisi ini. Hentikan proses jika pemeriksaan ECC atau identitas perangkat menolak penulisan.

```powershell
Get-FileHash .\Clova-Xiaozhi-v1.2-Windows-x64.zip -Algorithm SHA256
```

SHA-256 ZIP `14c903321391caf77dcd87dc0144d667fd4f06c716b6ea725113f63c025746be`

Klien v1.2.0-rc2 telah lulus uji pengguna di satu Clova ON+. Paket v1.2 memuat binary yang identik. Installer lulus pengujian otomatis dan audit paket. Alur instalasi penuh dari Windows v1.2 ke NAND belum diuji langsung.

[Source v1.2](https://github.com/bapul-droid/clova-genius/tree/v1.2) | [Panduan paket](https://github.com/bapul-droid/clova-genius/blob/v1.2/windows-installer/README-WINDOWS.txt) | [Rilis sebelumnya](https://github.com/bapul-droid/clova-genius/releases)

## Fitur Utama (Core Firmware — 100% Mandiri Tanpa Server Privat)

- **Default Xiaozhi / Tenclass (`xiaozhi.me`)**: Setiap pengguna mengaktivasi perangkat dengan akun Xiaozhi masing-masing dan bebas mengonfigurasi **MCP Endpoint** sendiri di portal `xiaozhi.me`.
- **Provisioning Wi-Fi lewat Captive Portal (v1.1)**: Tahan Mute lima detik membuka hotspot **`Clova-Setup-xxxx`** (tanpa sandi) dengan portal di `192.168.4.1`. Portal juga bisa mengubah **Server OTA** dan **kata pemicu** tanpa mengetik ulang sandi Wi-Fi dan tanpa aktivasi ulang.
- **Pilihan Kata Pemicu Alexa / Jarvis (v1.1)**: Dipilih dari portal **maupun** dari installer, memakai engine `microWakeWord` yang sudah ada di perangkat — tanpa flash ulang. Hanya **satu** model dimuat pada satu waktu; Alexa tetap menjadi bawaan.
- **Suara Dewi (v1.1)**: Dewi memberi notifikasi lokal saat ponsel tersambung atau terputus dan saat mode diubah dengan tombol. Ditambah **chime startup + sapaan** *"Selamat datang. Perangkat siap digunakan."* dan 16 prompt portal berbahasa Indonesia.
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
├── core-firmware/             # Firmware publik Clova Xiaozhi Edition v1.2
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
