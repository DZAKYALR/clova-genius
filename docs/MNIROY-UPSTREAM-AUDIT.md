# Audit Upstream: MNIROY-Clova-Xiaozhi vs Clova Genius v1.2

Status: **laporan perbandingan, tidak ada merge atau penggantian komponen**
Tanggal: 2026-12-15
Baseline pembanding: Clova Genius `v1.2` (`96916c8`)
Upstream: https://github.com/mniroy/MNIROY-Clova-Xiaozhi

## 1. Bentuk upstream

| Hal | Nilai |
|---|---|
| Repo git | **Hanya `README.md`** (2 KB). Tidak ada source code di git. |
| Lisensi repo | **Tidak ada** (`license: null` → hak cipta default, all rights reserved) |
| Commit | 2 commit: `797c2215` (2026-11-29), `bccff792` (2026-11-30) |
| Rilis terakhir | **`v2.0.2`** 2026-12-05, "Xiaozhi Wi-Fi Persistence Fix", ZIP 159.880.866 B, `sha256:c6fcc042…` |
| Rilis sebelumnya | `v2.0.1` (2026-12-03), `v2.0.0` (2026-11-30), `v1.0.0` (2026-11-29) |
| Distribusi kode | Hanya di dalam aset ZIP rilis: `firmware/install_clova.py`, `firmware/ramboot_genius.py`, `rootfs-xiaozhi-clova.tar.gz`, `rootfs-havoice-clova.tar.gz` |
| Referensi lokal | `minji@192.168.1.89:~/MNIROY-ClovaON` (paket terekstrak, 185 MB, era v2.0.x) |
| Repo terkait | `mniroy/clova-on-ha` (Python, HA Voice; juga tanpa lisensi) |

Catatan penting: **tidak ada satu pun lisensi** pada repo, aset rilis, maupun paket terekstrak. Ini titik kepatuhan utama (bagian 6).

## 2. Klasifikasi komponen

### 2.1 Komponen MNIROY yang masih kita gunakan

| Komponen | Bukti | Bentuk pemakaian |
|---|---|---|
| Pendekatan bring-up perangkat A113X (mic `plughw:0,2`, `pcm2opus` 16 kHz, input `/dev/input/event0`, `-iface wlan0`, OTA `api.tenclass.net`) | String identik pada binary MNIROY dan klien kita | Pola dan protokol, bukan file |
| Protokol OTA Tenclass (header `Device-Id`, `Client-Id`, `Activation-Version`, payload `activation`) | `main.go` kita vs string binary MNIROY | Pola/protokol |
| Konsep captive portal AP di `192.168.4.1` + DHCP `192.168.4.10-50` | `README.md` MNIROY *First-Time Setup*, `runCaptivePortal` | Referensi UX; implementasi kita sendiri |
| Audio boot dari NAND vendor | `mniroy-*.mp3` dan `nand-*.mp3` di workspace berukuran sama → sumbernya audio NAND perangkat, bukan kreasi MNIROY | Tidak ada aset MNIROY yang dikirim |

### 2.2 Komponen yang sudah kita modifikasi besar

| Area | MNIROY | Clova Genius v1.2 |
|---|---|---|
| Klien ARM | `xiaozhi-clova` (ARM 32-bit, Go 1.25.6, 8,98 MB, `aa2025a3…`), statis | `clova-xiaozhi-v2` (ARM64, Go 1.23.6), hasil bangun reprodusibel |
| Wake word | `sherpa-onnx` (`/opt/kws`, model ONNX) | `microWakeWord` (`/opt/mww`, `alexa.tflite`/`jarvis.tflite`) |
| Wi-Fi AP | `hostapd`/`dnsmasq`, SSID `MNIROY-Clova-Xiaozhi_ID`, **sandi tetap `12345678`** | `Clova-Setup-xxxx` (terbuka), portal dengan nonce, daftar SSID, validasi kandidat |
| Installer | Python + `pyusb` + `libusb-1.0.dll` + **`ssh.exe`/`ssh` eksternal** + Zadig | Satu `.exe` Go native (`winusb.dll`, `golang.org/x/crypto/ssh`) |
| RAM boot | `install_clova.py` / `ramboot_genius.py`, window 1 MiB, slice 64 KiB | `internal/ramboot`, window 256 KiB, slice 16 KiB, retry, verifikasi readback |
| Initrd | `initrd.cpio.gz` 11,35 MiB, CDC-ECM `18d1:4e26` | `initrd` ~5,20 MiB, `usb_f_rndis` + MS OS Descriptors |

### 2.3 Komponen yang kita buat sendiri (tidak ada di MNIROY)

| Fitur | Bukti |
|---|---|
| **Bluetooth A2DP Speaker + LADSPA EQ** (`clova_bt_eq.so`, low-shelf 125 Hz +9,5 dB, kick 80 Hz, treble 7,5 kHz) | Binary MNIROY: 0 kemunculan `bluetooth`, `bluealsa`, `a2dp`, `BlueZ` |
| **Media player** (Genius V3 playlist, `play_url`, auto-advance) | Tidak ada di MNIROY |
| **VAD tahan hujan** (`vad.go`, klasifikasi speech vs noise) | Tidak ada di MNIROY |
| **FOLLOWUP conversation** (pre-roll 600 ms, gate 180 ms) | Tidak ada di MNIROY |
| **Device Plane / Genius V3 MCP**, Bearer + redaksi token | Tidak ada di MNIROY |
| **Suara Dewi** (welcome, notifikasi Bluetooth, 16 prompt portal, digit aktivasi) | MNIROY memakai suara TTS lain |
| **Installer GUI Win32 native** + audit paket 41 pemeriksaan + audit ECC NAND | Tidak ada di MNIROY |
| **Sistem lampu LED RGB** dan pemetaan tombol terkalibrasi | MNIROY: `[BTN] Tombol 'o'` saja |

### 2.4 Fitur/perbaikan upstream yang belum kita adopsi

| # | Upstream | Status kita | Penilaian |
|---|---|---|---|
| 1 | **Pengumuman kode aktivasi 6 digit dengan aset lokal** (`digits/intro.pcm` + `digits/0..9.pcm`, fungsi `PlayActivationCode`, dibacakan **dua kali**) | **Baru diadopsi di v1.2.1** (Dewi: `actvoice/lead.pcm` + `d0..d9.pcm`) | Setara; suara kita (Dewi) diminta pemilik |
| 2 | **Putar ulang kode lewat tombol `o`** saat belum teraktivasi | **Diadopsi di v1.2.1** | Setara |
| 3 | `v2.0.2` — kredensial Wi-Fi di `/etc/xiaozhi/config.json` **tidak dihapus** saat Wi-Fi/OTA gagal sesaat; STA retry 3×25 s sebelum jatuh ke AP | Perlu verifikasi; desain kita menulis kandidat lalu commit hanya bila lolos, jadi bug destruktifnya tidak ada, tetapi kita belum punya retry/backoff terukur | **Verifikasi + kemungkinan adopsi sebagian** |
| 4 | `v2.0.2` — OTA retry dengan backoff hingga 30 s + resync jam HTTP | Kita: 5 percobaan × 3 s, lalu `os.Exit(1)` dan supervisor restart | Adopsi sebagian layak |
| 5 | `v2.0.1` — pemasangan driver WinUSB otomatis via `wdi-simple.exe` | Kita memakai libwdi/Zadig (`LaunchDriverInstaller`) | Setara |
| 6 | Firmware HA Voice (ESPHome Native API) sebagai opsi kedua | Tidak kita dukung; di luar lingkup | Bukan target |
| 7 | Konsep installer multi-OS (macOS/Linux/Windows) | Kita Windows-only (keputusan produk) | Bukan target |

## 3. Perbandingan per area yang diminta

| Area | MNIROY | Clova Genius v1.2 | Kesimpulan |
|---|---|---|---|
| **Wi-Fi AP** | Sudah ada sejak `v1.0.0` (2026-11-29), sebelum pekerjaan kita (branch `feat/wifi-provisioning`, 2026-12-10). `hostapd`+`dnsmasq`, `hostapd_temp.conf` bersandi tetap `12345678`, portal `192.168.4.1`, `POST /save` | AP terbuka per sesi, nonce sekali pakai, daftar SSID yang bisa diketuk, validasi kandidat lalu commit atomik, uji HP nyata | **Ya, MNIROY lebih dulu.** Implementasi kita lebih ketat dan sudah diuji di perangkat; tidak perlu mundur ke upstream |
| **Aktivasi** | Membaca `activation` dari OTA, mencetak `KODE AKTIVASI XIAOZHI : %s`, dan **membacakan digit dua kali** dari aset tertanam; bisa diputar ulang dengan `o` | Sama polanya, plus cek OTA langsung dari installer (kode muncul di GUI tanpa perlu speaker) | Kita setara dan menambah jalur GUI |
| **USB Boot** | Python/pyusb/libusb, window 1 MiB, slice 64 KiB, tanpa verifikasi readback; Zadig manual (lalu `wdi-simple.exe` di v2.0.1) | Go native winusb.dll, window 256 KiB, retry + reset pipe, verifikasi head/tail tiap segmen, audit ECC read-only | **Kita lebih matang** |
| **SSH** | Memanggil `ssh` eksternal (`install_clova.py:425`), wajib OpenSSH di ketiga OS | `golang.org/x/crypto/ssh` in-process, verifikasi identitas perangkat via MAC | **Kita lebih matang**, ini persis perbaikan yang diminta v1.2.1 |
| **Bluetooth** | Tidak ada | A2DP Speaker + EQ terkunci + notifikasi Dewi | **Hanya kita** |
| **Audio** | `aplay`/`pcm2opus`/`opus2pcm`, 4-nada chime, satu pesan TTS | Chime vendor + welcome Dewi, DSP VAD, mixer arbitrase, LADSPA EQ, 48 kHz stereo konsisten | **Kita lebih matang** |

## 4. Apakah Wi-Fi AP MNIROY sudah ada sebelum pengembangan kita?

**Ya.** MNIROY `v1.0.0` dirilis 2026-11-29 dengan captive portal AP. Pekerjaan AP kita dimulai 2026-12-10 (`feat/wifi-provisioning`). Audit internal kita sendiri (`docs/WIFI-PROVISIONING-AUDIT.md`) sudah mencatatnya sebagai referensi UX. Yang belum tersedia di upstream: AP terbuka tanpa sandi tetap, nonce per sesi, daftar SSID interaktif, dan commit kandidat — semuanya hasil pengembangan kita sendiri.

## 5. Rekomendasi adopsi

1. **Sudah diadopsi (v1.2.1):** pengumuman kode aktivasi dengan aset digit lokal, dan putar ulang lewat tombol `o`.
2. **Layak diadopsi sebagian:** retry STA berjenjang dan backoff OTA + resync jam (item 3–4). Bukan salin kode, tetapi samakan perilaku. Perlu uji perangkat.
3. **Jangan diadopsi:** Wi-Fi AP upstream (sandi tetap `12345678`, tanpa nonce) — implementasi kita lebih ketat.
4. **Jangan diadopsi:** rantai Python/libusb/OpenSSH upstream — kita sudah menghapusnya.
5. **Verifikasi dulu:** apakah klien kita pernah menghapus kredensial Wi-Fi saat OTA gagal. Bila ya, itu bug prioritas.

## 6. Lisensi dan atribusi

| Temuan | Dampak |
|---|---|
| Repo, aset rilis, dan paket MNIROY **tanpa lisensi apa pun** | Kode dan aset MNIROY berstatus *all rights reserved*. Tidak boleh disalin, diubah, atau didistribusikan ulang tanpa izin tertulis. |
| `LICENSES.md` kita **tidak menyebut MNIROY** | Atribusi tidak lengkap bila kita memakai turunan karyanya. |
| Tidak ada source MNIROY yang dikirim di paket kita | Saat ini tidak ada pelanggaran distribusi kode. |
| Audio boot kita berasal dari NAND vendor (bukan mp3 MNIROY) | Aman dari sisi audio. |
| Klien kita berbagi string/protokol dengan klien MNIROY, tetapi mesin wake word, portal, installer, dan Bluetooth ditulis ulang | Risiko turunan kode perlu dikonfirmasi, bukan diasumsikan bersih. |

**Tindakan yang disarankan (butuh keputusan pemilik):**

1. Hubungi `mniroy` (royyanwicaksono@gmail.com) untuk izin tertulis dan/atau lisensi eksplisit, atau minta repo diberi lisensi.
2. Tambahkan bagian **Atribusi & Referensi** di `LICENSES.md` yang menyebut MNIROY sebagai referensi bring-up perangkat dan menyatakan bahwa tidak ada kode/aset MNIROY yang didistribusikan ulang.
3. Simpan catatan ini sebagai bukti audit bila kelak diminta.

Tidak ada merge, penyalinan kode, atau penggantian komponen stabil yang dilakukan sebagai hasil audit ini.
