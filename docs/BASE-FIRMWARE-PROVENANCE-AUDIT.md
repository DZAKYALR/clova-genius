# Audit Provenance & Hak Redistribusi Firmware Dasar

Tanggal: 2026-12-15. Lingkup: paket dasar yang dipakai `package_release.py`, dan hak
redistribusi komponen firmware di dalam paket rilis v1.2.1 RC.

Ringkas: **paket dasar yang dipakai bukan v1.0, melainkan paket v1.1**; dan paket kita
**mendistribusikan ulang biner proprietary LG/Naver/LinkPlay beserta sebuah kunci privat
vendor**, sementara `LICENSES.md` menyatakan sebaliknya. Ini temuan, bukan perubahan kode.

---

## 1. Klarifikasi provenance paket dasar

| Artefak | SHA-256 | Isi |
|---|---|---|
| `win12/base.zip` (dipakai packaging) | `a28edf966ebc0bf86975dee1b72d54792f7c6c0034f39932fde55ccf21d38392` | **Paket v1.1** |
| `Clova-Xiaozhi-v1.0-Windows-x64.zip` | `cb295f129ef20e9ac1dc0bb3c1138f3ea20e91d5530bed09b82b6c606ebb9b94` | Paket v1.0 |

Bukti bahwa `base.zip` adalah v1.1, bukan v1.0:

- folder puncak di dalam ZIP: `Clova-Xiaozhi-v1.1-Windows-x64`;
- `etc/clova-release` berbunyi `CLOVA_VERSION="1.1.0"`;
- menyertakan `RELEASE-NOTES-v1.1.md`.

**Yang benar-benar identik dengan v1.0 hanyalah rantai boot.** Tiga berkas berikut
byte-identik di v1.0, v1.1, dan v1.2.1 RC:

| Berkas | SHA-256 (sama di ketiga paket) |
|---|---|
| `clova-128m-final.dtb` | `2aaa1af524657165ed3e42602476d94526abfc8d1672699ca28d7b86724e35b9` |
| `vmlinuz-6.12.32-current-meson64` | `7f1447e678b2a2f117e1da25e1307157a7ff4d43b934582fed6b6febb116e59c` |
| `initrd-clova-installer.cpio.gz` | `d67b99789b8ce67c53a49ba7005c5ad081550aa89645b9f76510ebe7222f3713` |

Karena itu audit paket memerlukan folder bernama `Clova-Xiaozhi-v1.0-Windows-x64` sebagai
pembanding rantai boot (di `rc121/` itu sebuah symlink). **Rantai boot memang v1.0; paket
dasarnya v1.1.** Kalimat "base v1.0" pada catatan lama tidak tepat dan diperbaiki di sini.

### Silsilah rootfs

| Langkah | Entri | hanya lama | hanya baru | berubah |
|---|---|---|---|---|
| v1.0 → v1.1 | 2116 → 2137 | 1 (`etc/init.d/S42wifi`) | 22 (`opt/clova-wifi/**`, `opt/mww/model/jarvis.*`) | 4 |
| v1.1 → v1.2.1 RC | 2137 → 2137 | 0 | 0 | **2** (`usr/local/bin/clova-xiaozhi-v2`, `etc/clova-release`) |

---

## 2. Komponen firmware dasar: siapa pemiliknya

### 2a. Kode kita — MIT

`core-firmware/`, `windows-installer/`, `optional-integrations/`. Sudah tercantum benar.

### 2b. Pihak ketiga open source — sudah tercantum

Kernel 6.12.32 (GPL-2.0), BusyBox (GPL-2.0), mtd-utils (GPL-2.0), Dropbear (MIT),
BlueZ (GPL-2.0/LGPL-2.1), BlueALSA (MIT), ALSA (LGPL-2.1/GPL-2.0), microWakeWord +
TFLite (Apache-2.0), libopus (BSD-3), libwdi/Zadig (LGPL-3/GPL-3), Go + `x/crypto` +
`x/sys` (BSD-3), gorilla/websocket (BSD-2). Semua ada di `LICENSES.md`.

### 2c. Biner proprietary vendor — TIDAK tercantum, TIDAK ada lisensinya

Seluruh pohon `system/workdir/` berasal dari firmware asli Clova ON+ dan **tidak**
disebut sama sekali di `LICENSES.md`.

| Item | Jumlah | Ukuran |
|---|---|---|
| `system/workdir/` | 1057 entri | 45,88 MiB |
| `system/workdir/bin/` | 41 biner | 11,49 MiB |

Penanda vendor yang ditemukan di dalam biner tersebut:

| Penanda | Berkas |
|---|---|
| `Linkplay Technology Inc.` | `system/workdir/bin/rootApp` |
| `navercorp.com`, `NAVER_LOG` | `system/workdir/bin/rootApp` |
| `linkplay_20190529` | `system/workdir/bin/bsa_server` |
| `Horizon Robotic` | `system/workdir/lib/license.txt` |

Biner vendor lain di pohon yang sama: `a01controller`, `a01localupdate`,
`a01remoteupdate`, `boa`, `cxdish`, `facto`, `asr_tts`, `apple_remote`, `clova_alert`,
`smplayer`, `dhd_priv`, `stunnel`. Ditambah `system/workdir/misc/Voice-prompt/**`
(prompt suara Korea milik vendor) dan `system/workdir/vendor/capabilities.xml`.

`system/workdir/lib/license.txt` berbunyi **"Horizon Robotic License"** dengan token
autentikasi `Auth to linkplay_naver_test_20190107` yang **kedaluwarsa 2019-07-06** —
yaitu lisensi vendor yang sudah tidak berlaku.

### 2d. Kunci privat vendor ikut terdistribusi — TIDAK tercantum

| Berkas | Ukuran | Isi | SHA-256 |
|---|---|---|---|
| `system/workdir/misc/stunnel.pem` | 3152 B | **`-----BEGIN PRIVATE KEY-----`** | `1cd812cd…` |
| `system/workdir/ble_local_keys` | 64 B | kunci lokal BLE (biner) | `1c4db2df…` |
| `etc/dhcpcd.secret` | 192 B | secret dhcpcd | `5bab22eb…` |

Ketiganya **byte-identik di v1.0, v1.1, v1.2, dan v1.2.1 RC** — diwarisi apa adanya dari
rootfs vendor, bukan dibuat proyek ini. Tetap saja artinya: setiap paket rilis kita
menerbitkan kunci privat milik vendor.

`etc/swupdate-public.pem` aman — itu `-----BEGIN PUBLIC KEY-----`.

### 2e. Klausa di `LICENSES.md` yang bertentangan dengan isi paket

> "Firmware publik tidak menyertakan kunci privat, token layanan pihak ketiga, maupun
> data pribadi pengguna."

Kalimat ini **salah** untuk paket yang benar-benar diterbitkan: `stunnel.pem` adalah
kunci privat, dan token vendor ada di `system/workdir/lib/license.txt`. Klausa ini harus
diperbaiki sebelum publikasi berikutnya.

`build_public_rootfs.py` hanya memblokir data pengguna (`etc/xiaozhi/`, `etc/dropbear/`,
`root/.ssh/`, `var/lib/bluetooth/`); ia tidak memblokir material vendor, jadi ketiganya
lolos ke paket publik.

---

## 3. Penilaian hak redistribusi

| Komponen | Dasar hukum | Status |
|---|---|---|
| Kode proyek ini | MIT (milik sendiri) | Aman |
| Kernel, BusyBox, Dropbear, BlueZ, ALSA, mww/TFLite, opus, libwdi, Go, gorilla | Lisensi OSS masing-masing, kode sumber tersedia | Aman, asal atribusi lengkap |
| `system/workdir/**` (LG/Naver/LinkPlay/Horizon Robotic) | **Tidak ada** — all rights reserved, lisensi vendor kedaluwarsa 2019 | **Risiko: redistribusi tanpa hak** |
| `stunnel.pem`, `ble_local_keys`, `etc/dhcpcd.secret` | Tidak ada; milik vendor | **Risiko: kunci privat vendor diterbitkan** |
| Mozilla CA bundle (`system/workdir/misc/cacert.pem`) | MPL-2.0 | Belum diatribusikan |

Kesimpulan: paket ini pada praktiknya adalah **firmware vendor yang dipatch**, bukan
firmware bersih. Ini wajar untuk proyek hobi/riset pada perangkat yang dimiliki sendiri,
tetapi tidak boleh diklaim sebagai "tanpa kunci privat" dan sebaiknya tidak diterbitkan
luas tanpa menutup butir di bawah.

---

## 4. Rekomendasi (belum dikerjakan; butuh keputusan pemilik)

1. **Perbaiki klaim.** Hapus/ganti klausa "tidak menyertakan kunci privat" di
   `LICENSES.md`; nyatakan bahwa paket memuat pohon firmware vendor apa adanya.
2. **Tambah seksi atribusi vendor** yang menyebut `system/workdir/**` sebagai firmware
   LG/Naver/LinkPlay yang tidak berlisensi, dan bahwa pengguna memakai paket ini untuk
   perangkat miliknya sendiri.
3. **Tambah atribusi Mozilla CA bundle (MPL-2.0).**
4. **Evaluasi menghapus material rahasia dari paket publik**: `stunnel.pem`,
   `ble_local_keys`, `etc/dhcpcd.secret`. Ketiganya dipakai tumpukan cloud LG yang tidak
   kita pakai; perlu diuji apakah perangkat tetap berfungsi tanpanya. Kunci yang sudah
   terbit harus dianggap **bocor** dan tidak boleh diandalkan.
5. **Perluas `build_public_rootfs.py`** dengan daftar blokir material vendor/rahasia,
   supaya audit tidak bergantung pada ingatan.
6. **Jangan publikasikan GitHub Release v1.2.1** sebelum butir 1–3 selesai.

---

## 5. Catatan metode

- Semua pemeriksaan di atas **baca-saja**: ZIP dibuka in-memory, rootfs di-ekstrak ke
  pipe, tidak ada penulisan ke NAND maupun perubahan firmware.
- Digest paket dasar diambil langsung dari byte ZIP (`base.zip`), bukan dari nama berkas.
- Untuk menjalankan ulang: bandingkan `firmware/*-rootfs.tar.gz` antar paket dengan
  `tarfile` + `hashlib`, dan cari penanda vendor dengan pencarian string pada biner.
