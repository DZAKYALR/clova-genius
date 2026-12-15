# Third-Party Components & Licenses

**Clova Xiaozhi Edition v1.2.1** dan **Windows 64-bit Installer** menggabungkan kode sumber proyek ini dengan komponen sumber terbuka pihak ketiga, serta mem-patch firmware bawaan perangkat. Berikut daftar lisensi dan atribusinya:

| Komponen | Peran | Lisensi | Sumber / Referensi |
|---|---|---|---|
| **Clova Xiaozhi Edition (`core-firmware/`, `windows-installer/`, `optional-integrations/`)** | Go voice client, LADSPA EQ, skrip sistem, Windows GUI Installer | MIT License | Repository ini |
| **Linux Kernel (`6.12.32-current-meson64`, Armbian Meson64)** | Kernel RAM-boot sementara untuk backup/flashing NAND & RNDIS gadget | GPL-2.0-only | https://kernel.org / https://armbian.com |
| **BusyBox** | Utilitas shell minimal pada RAM-boot initrd | GPL-2.0-only | https://busybox.net |
| **mtd-utils (`ubiattach`, `ubidetach`, `ubinfo`)** | Pengelolaan UBI/UBIFS NAND pada RAM-boot | GPL-2.0-only | https://linux-mtd.infradead.org |
| **Dropbear SSH** | Server SSH ringan (RAM-boot & opsional maintenance key-only) | MIT License | https://matt.ucc.asn.au/dropbear/ |
| **BlueZ (`5.66`)** | Bluetooth host stack untuk mode Bluetooth A2DP Speaker | GPL-2.0-or-later / LGPL-2.1-or-later | https://www.bluez.org |
| **BlueALSA (`4.0.0`)** | Bridge Bluetooth A2DP ke ALSA PCM | MIT License | https://github.com/arkq/bluez-alsa |
| **ALSA (`alsa-lib`, `aplay`, `arecord`)** | Subsistem audio Linux & LADSPA plugin host | LGPL-2.1-or-later / GPL-2.0-or-later | https://www.alsa-project.org |
| **microWakeWord & TensorFlow Lite C** | Deteksi wake word lokal ("Alexa") pada perangkat | Apache-2.0 | https://github.com/kahrendt/microWakeWord / https://www.tensorflow.org/lite |
| **libopus** | Codec audio Opus 16 kHz / 24 kHz | BSD-3-Clause | https://opus-codec.org |
| **libwdi / Zadig (`v1.5.1` / `zadig-2.9.exe`)** | Instalasi driver Microsoft WinUSB resmi untuk `1B8E:C003` di Windows 10/11 | LGPL-3.0 / GPL-3.0 | https://github.com/pbatard/libwdi |
| **Go Standard Library, `golang.org/x/crypto`, `golang.org/x/sys`** | Runtime Windows `.exe`, SSH client native, Win32/WinUSB syscalls | BSD-3-Clause | https://go.dev |
| **gorilla/websocket** | Klien WebSocket Xiaozhi / Tenclass | BSD-2-Clause | https://github.com/gorilla/websocket |
| **Mozilla CA bundle (`system/workdir/misc/cacert.pem`)** | Daftar sertifikat CA bawaan firmware vendor | MPL-2.0 | https://www.mozilla.org/en-US/about/governance/policies/security-group/certs/ |

## Firmware Vendor Bawaan (tidak berlisensi)

Paket rilis ini **bukan firmware bersih**: ia adalah **firmware bawaan LINE Clova ON+ yang di-patch**. Pohon `system/workdir/**` (± 45 MiB, ± 1.050 entri, 41 biner) berasal dari firmware asli perangkat dan **tidak memiliki lisensi atau hibah hak apa pun** dari pemiliknya (LG Electronics / Naver / LinkPlay Technology Inc. / Horizon Robotic). Penanda yang ditemukan di dalamnya antara lain `Linkplay Technology Inc.`, `navercorp.com`, dan sebuah berkas lisensi vendor (`system/workdir/lib/license.txt`) yang **kedaluwarsa 2019-07-06**.

Paket ini hanya ditujukan untuk **perangkat milik pengguna sendiri**, sebagai cara memperbarui firmware perangkat tersebut. Paket tidak boleh dijual, didistribusikan ulang secara komersial, atau diklaim sebagai firmware legal independen. Pengguna yang menginginkan paket bebas material vendor dapat mengambil pohon firmware tersebut dari perangkatnya sendiri (lihat `docs/SANITIZATION-AUDIT.md`).

## Catatan Kepatuhan

- Seluruh komponen GPL/LGPL yang didistribusikan secara biner dalam paket rilis (kernel Linux 6.12.32, BusyBox, Dropbear, BlueZ, Zadig/libwdi) digunakan tanpa perubahan tertutup; kode sumber upstream tersedia melalui tautan resmi di atas.
- **Sejak v1.2.1**, builder rilis membuang material rahasia vendor dari firmware publik: `system/workdir/misc/stunnel.pem` (kunci privat), `system/workdir/ble_local_keys`, dan `etc/dhcpcd.secret`. Ketiganya hanya dibaca oleh biner vendor yang **tidak pernah dijalankan** oleh proyek ini (stunnel, bsa_server, dhcpcd), sehingga perangkat tetap berfungsi tanpanya. Gerbang rilis (`windows-installer/scripts/audit_release_package.py`) menolak paket yang masih memuatnya.
- **Rilis v1.0 sampai v1.2 sudah menerbitkan ketiga berkas rahasia tersebut.** Kunci-kunci itu harus dianggap **bocor** dan tidak boleh dipakai ulang dalam bentuk apa pun. Lihat `docs/GITHUB-RELEASES-REMEDIATION.md`.
- Firmware publik **tidak** menyertakan data pribadi pengguna (kredensial Wi-Fi, token aktivasi Xiaozhi, kunci SSH, pasangan Bluetooth). Ini ditegakkan oleh `build_public_rootfs.py` dan diaudit ulang pada setiap paket rilis.

## Atribusi & Referensi

- **MNIROY-Clova-Xiaozhi** (https://github.com/mniroy/MNIROY-Clova-Xiaozhi) adalah proyek komunitas yang membawa Xiaozhi ke Clova ON+ dan disebut sebagai **referensi** untuk pola bring-up perangkat (mic `plughw:0,2`, `pcm2opus` 16 kHz, OTA Tenclass `api.tenclass.net`) dan konsep captive portal AP. Repositori dan aset rilisnya **tidak memiliki lisensi apa pun**, sehingga berstatus *all rights reserved*. Paket Clova Xiaozhi Edition **tidak mendistribusikan ulang** kode, biner, atau aset audio MNIROY; mesin wake word, captive portal, installer, Bluetooth, dan audio proyek ini ditulis sendiri. Perbandingan lengkap ada di `docs/MNIROY-UPSTREAM-AUDIT.md`.
- **Xiaozhi / Tenclass** menyediakan layanan OTA dan backend suara di `api.tenclass.net`; klien ini hanya berbicara lewat protokol publiknya.
