# Blueprint Arsitektur — Clova Xiaozhi Edition v1.1

Dokumen ini adalah **peta besar** sistem: apa saja yang ada di dalam repo ini,
bagaimana bagian-bagiannya tersambung, dan di mana batas kepercayaannya.
Blueprint yang lebih dalam ada di:

| Dokumen | Isi |
| --- | --- |
| [`INSTALLER_ARCHITECTURE.md`](INSTALLER_ARCHITECTURE.md) | Windows Installer: mode operasi, pipeline, gerbang ECC NAND |
| [`FIRMWARE_ARCHITECTURE.md`](FIRMWARE_ARCHITECTURE.md) | Firmware di perangkat: klien, portal Wi-Fi, Bluetooth, wake word, init |
| [`SAFETY_RULES.md`](SAFETY_RULES.md) | Aturan keselamatan yang **tidak boleh** dilanggar |
| [`TEST_MATRIX.md`](TEST_MATRIX.md) | Apa yang sudah diuji di hardware, dengan build mana |
| [`ECC-NAND-NOTES.md`](ECC-NAND-NOTES.md) | Temuan ECC, sidik jari kerusakan, penanda identitas `mtd2`, validasi NAND |
| [`ROADMAP.md`](ROADMAP.md) | Yang ditunda ke v1.2 |

Status rilis: **v1.1.0**, beku. Firmware tidak berubah lagi; hanya installer yang
masih menerima perbaikan pada siklus ini.

---

## 1. Lingkup

- **Target perangkat:** LINE Clova ON+ `NL-S300KRL`, SoC Amlogic A113X
  (`compatible` = `axg_s420_v03`), NAND + kernel vendor `4.9.68`, RAM 128 MiB.
- **Dua unit nyata yang dipakai sepanjang proyek:**

  | Unit | Peran | Identitas |
  | --- | --- | --- |
  | **Clova #1** | perangkat pengembangan; semua uji firmware fisik | `dev_serial_num=10000001`, MAC `c0:84:7d:00:00:01`, `nv_ro` `1a2b3c4d…` |
  | **Clova #2** | perangkat uji installer; **tidak** dipakai untuk membangun | `dev_serial_num=20000002`, MAC `d4:12:43:00:00:02`, `nv_ro` `5e6f7a8b…` |

- **Backend default:** Xiaozhi / Tenclass (`https://api.tenclass.net/xiaozhi/ota/`).
  Tidak ada server privat, tidak ada kredensial tertanam.
- **Sifat paket rilis:** mandiri (offline) — satu `.exe` + satu folder `firmware/`,
  tanpa Python, WSL, `libusb`, atau OpenSSH eksternal.

---

## 2. Peta komponen

```text
clova1-wifi-ap-20261212/source/
├── core-firmware/                 # semua yang berjalan DI PERANGKAT
│   ├── client/                    # clova-xiaozhi-v2 (Go, static arm64)
│   │   ├── main.go                # state machine percakapan, tombol, LED, VAD
│   │   ├── device_mcp.go          # 7 tool fisik yang diekspos ke Tenclass
│   │   ├── device_plane.go        # opsional: WebSocket Device Plane
│   │   ├── ogg_media.go           # Ogg/Opus → PCM + AudioMixer (ducking ala speaker pintar)
│   │   ├── bt_voice.go            # notifikasi suara Dewi untuk mode Bluetooth
│   │   ├── startup_chime.go       # chime original + sapaan Dewi
│   │   └── cmd/clova-wifi/        # manager Wi-Fi + captive portal (Go, arm64)
│   ├── bluetooth/                 # BlueZ/BlueALSA, LADSPA EQ (C), clova-bt-ctl, HCI attach
│   ├── kws/                       # wrapper microWakeWord (kws_stdin.cpp) + model .tflite
│   ├── system/                    # S42wifi, S55dropbear, S99xiaozhi, clova-led, config contoh
│   ├── tools/clova_nand_tool.c    # audit + dump ECC/RAW+OOB NAND (O_RDONLY, static arm64)
│   ├── builder/                   # build_public_rootfs.py (DLP), build_windows_rndis_initrd.py
│   └── wifi-voice/                # 16 prompt portal (48 kHz stereo S16_LE)
├── windows-installer/             # semua yang berjalan DI PC WINDOWS
│   ├── cmd/installer/             # entry point + manifest UAC/ComCtl32/DPI
│   ├── internal/usb/              # winusb.dll + setupapi.dll (native, tanpa libusb)
│   ├── internal/ramboot/          # uploader U-Boot Amlogic AXG
│   ├── internal/netcfg/           # adapter RNDIS Windows → 192.168.77.2/30
│   ├── internal/sshflash/         # SSH native: verifikasi HW, backup, flash, audit ECC
│   ├── internal/orchestrator/     # urutan langkah seluruh mode operasi
│   ├── internal/gui/              # GUI Win32 native 64-bit
│   ├── internal/edition/          # SATU-SATUNYA sumber nama & versi produk
│   └── scripts/                   # build_windows.sh, audit_release_package.py, make_win_syso.py
├── optional-integrations/genius-v3/   # modul opsional, terpisah dari firmware publik
└── docs/                          # dokumen ini
```

---

## 3. Dua jalur runtime

Sistem ini punya **dua jalur eksekusi yang terpisah total** dan hanya bertemu di
satu tempat: proses menulis `mtd1`.

### 3.1 Jalur perangkat (firmware)

```text
power-on
  └─ U-Boot → kernel 4.9.68 vendor → init
       ├─ S42wifi            → wlan0 siap (station)
       ├─ S55dropbear        → SSH hanya jika diaktifkan pengguna
       └─ S99xiaozhi         → supervisor
            ├─ clova-wifi            (manager Wi-Fi + portal captive)
            ├─ clova-xiaozhi-v2      (klien percakapan + MCP + media + BT)
            └─ kws_stdin             (engine microWakeWord, satu model)
```

### 3.2 Jalur PC (installer)

```text
ClovaXiaozhiInstaller.exe
  └─ GUI (gui)  →  orchestrator.Run()
       ├─ verifikasi SHA256SUMS.txt paket firmware
       ├─ deteksi USB (winusb) / U-Boot 1B8E:C003
       ├─ RAM boot (ramboot) → kernel+initrd di RAM Clova
       ├─ RNDIS (netcfg) → 192.168.77.2/30 di PC
       ├─ SSH native (sshflash) → 192.168.77.1:22
       ├─ VerifyHardware()  → compatible AXG + tabel /proc/mtd eksak
       ├─ [gerbang ECC] CheckNANDWriteHealth()   ← hanya mode tulis
       └─ operasi: Backup / Fresh / Update / Configure / Restore / TestRAMBoot
```

**Titik temu:** `sshflash.FreshInstall/UpdateFirmware/ConfigureOnly/RestoreOriginalFirmware`
menulis `mtd1` (`/dev/ubi0_0`, UBIFS) setelah `mount /mnt/sys`. Tidak ada jalur lain
yang menyentuh NAND.

---

## 4. Batas kepercayaan

| Zona | Isi | Aturan |
| --- | --- | --- |
| **NAND `mtd0`/`mtd2`/`mtd3`** | bootloader, identitas unit, partisi cadangan pabrik | **tidak pernah ditulis** oleh kode apa pun di repo ini |
| **NAND `mtd1` (`system`)** | rootfs UBIFS | ditulis hanya oleh 4 mode tulis installer, selalu setelah guard |
| **RAM Clova** (sesi installer) | `/tmp/clova-nand-tool`, `/mnt/sys` | hanya hidup selama sesi RAM; hilang saat reboot |
| **Disk PC** | folder `backups/` | sumber tunggal backup terverifikasi SHA256 |
| **`/etc/xiaozhi/*`** | identitas, aktivasi, Wi-Fi, kata pemicu, server | pemiliknya jelas per berkas (lihat `FIRMWARE_ARCHITECTURE.md` §7) |
| **Rootfs publik** | image yang dibagikan | wajib lolos DLP builder: nol kredensial, nol data pribadi |

---

## 5. Sumber tunggal untuk setiap nilai penting

Prinsip yang dipakai berulang di repo ini: **satu nilai, satu tempat**.

| Nilai | Sumber tunggal | Yang membacanya |
| --- | --- | --- |
| Nama & versi produk | `windows-installer/internal/edition/edition.go` | judul jendela, header log, metadata backup, manifest UAC |
| Versi yang dilaporkan perangkat | `/etc/clova-release` (`CLOVA_VERSION`) | banner boot klien, audit rilis |
| Versi firmware di paket | nama berkas `clova-xiaozhi-<versi>-rootfs.tar.gz` | `orchestrator.findRootfs()` (pencocokan pola) |
| Cutoff kata pemicu | `/opt/mww/model/<nama>.json` | `kws_stdin` saat koneksi |
| Model kata pemicu | `/etc/xiaozhi/wakeword.json` (default = berkas tidak ada) | `clova-wifi`, klien, installer |
| Preset EQ Bluetooth | `/opt/bt/etc/alsa-bt.conf` | LADSPA `clova_bt_eq.so` |
| Pola ECC historis | `nand-audit.txt` di dalam backup terverifikasi | gerbang tulis installer |

---

## 6. Tata letak NAND yang diverifikasi

Installer menolak berjalan bila tabel `/proc/mtd` tidak persis sama dengan ini
(`sshflash.ParseAndValidateMTD`):

| Partisi | Nama | Ukuran | Peran |
| --- | --- | --- | --- |
| `mtd0` | `bootloader_boot_ro` | `0x01400000` | bootloader + environment U-Boot — **tidak pernah ditulis** |
| `mtd1` | `system` | `0x07000000` | rootfs UBIFS — satu-satunya target tulis |
| `mtd2` | `nv_ro` | `0x00100000` | identitas unit (`dev_serial_num`, `dev_ruid`, `hobot_id`) — **tidak pernah ditulis** |
| `mtd3` | `bkupgrade_ro` | `0x07b00000` | partisi cadangan pabrik — **tidak pernah ditulis** |

Ukuran erase `0x20000` (128 KiB), halaman tulis 2048 B, 64 halaman per blok.
Inilah sebabnya satu blok = 131 072 B dan `mtd1` = 896 blok.

---

## 7. Reproducibility & artefak rilis

Semua artefak yang dibagikan harus **byte-reproducible**: build ulang dari commit
yang sama menghasilkan hash yang sama.

| Artefak | Ukuran | SHA256 |
| --- | --- | --- |
| `firmware/clova-xiaozhi-v1.1-rootfs.tar.gz` | 74 981 862 B | `83b6e6e8544bc280ef66e0342bcb13c64073e9574d04f1d046842fa934bfdbe1` |
| `ClovaXiaozhiInstaller.exe` | 7 556 608 B | `464a8a5aff3c891312e6ec01083ebbc0189c2e7a443c62676ab68f040c7f578a` |
| `Clova-Xiaozhi-v1.1-Windows-x64.zip` | 102 895 007 B | `e53e1cfd0f67d9982b23deac6ef3aff15edbf77db0d27c7a8dcb2fc05c138d90` |

Boot chain (`clova-128m-final.dtb`, `vmlinuz-6.12.32-current-meson64`,
`initrd-clova-installer.cpio.gz`) **byte-identical** dengan v1.0 yang sudah teruji
di hardware — jadi boot chain tidak ikut berubah saat rootfs berubah.

Recipe zip deterministik (dipakai untuk membuktikan reproducibility paket):

- Python `zipfile`, nama relatif diurutkan, `date_time=(1980,1,1,0,0,0)`,
  `ZIP_DEFLATED` level 9, `external_attr = (0o644 & 0xFFFF) << 16`,
  folder tingkat atas dipertahankan, 10 anggota.

---

## 8. Gerbang mutu

Sebelum paket boleh disebut "rilis", dua hal harus lulus:

1. **`go test ./...` + `go vet GOOS=windows` + `gofmt`** di `windows-installer/`.
2. **`scripts/audit_release_package.py <folder|zip>`** — 39 pemeriksaan yang
   menurunkan setiap klaim release note dari byte yang benar-benar ada di paket,
   dan `exit 1` bila ada satu pun yang tidak cocok. Skrip ini juga **mem-pin hash
   installer**, sehingga build lama tidak bisa lolos.

Audit itu terbukti menangkap paket yang sengaja dirusak: cutoff dikembalikan ke
0.97, installer diberi label v1.0, berkas pribadi diselipkan, manager Wi-Fi versi
lama dipasang kembali, dan **setiap installer versi lama** dipasang kembali.

---

## 9. Rujukan cepat

- Aturan yang tidak boleh dilanggar: [`SAFETY_RULES.md`](SAFETY_RULES.md)
- Apa yang sudah diuji dan dengan build mana: [`TEST_MATRIX.md`](TEST_MATRIX.md)
- Riwayat lengkap perubahan: [`../CHANGELOG.md`](../CHANGELOG.md)
- Cara membangun: [`BUILD-WINDOWS-INSTALLER.md`](BUILD-WINDOWS-INSTALLER.md)
- Pemulihan darurat: [`RECOVERY-GUIDE.md`](RECOVERY-GUIDE.md)
