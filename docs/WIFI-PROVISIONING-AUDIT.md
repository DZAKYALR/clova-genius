# Audit dan rancangan provisioning Wi-Fi Clova ON+

Audit offline untuk Clova ON+ NL-S300KRL, referensi S420 v03, dan firmware Clova Xiaozhi. Branch `feat/wifi-provisioning` dibuat pada worktree terpisah. Audit mencakup source dari worktree `feat/custom-wakeword` yang dipakai untuk build uji harian. Integrasi firmware harus mengambil versi wake-word yang sudah diuji dari sana.

Spesifikasi yang disetujui dan status implementasi ada di [Wi-Fi provisioning eksperimental](WIFI-PROVISIONING.md).

## Provisioning yang sudah tersedia

| Bukti | Temuan | Pemakaian |
|---|---|---|
| README paket MNIROY, bagian *First-Time Setup* | Setelah boot, HP bisa masuk AP MNIROY dan membuka `http://192.168.4.1/`. Pengguna mengetik SSID dan sandi, lalu menekan *Save & Connect*. Dokumentasi mencatat reboot, satu bunyi saat berhasil, dan dua bunyi serta AP kembali saat gagal. | Gunakan urutan onboarding ini sebagai referensi UX. |
| `firmware/rootfs-xiaozhi-clova.tar.gz` dari paket MNIROY | Berisi `hostapd`, `dnsmasq`, `wpa_supplicant`, driver loader vendor, dan binary Go ARM 32-bit `xiaozhi-clova`. Analisis statis binary menemukan `main.runCaptivePortal`, `main.stopWifiDaemons`, `main.saveConfig` dan formulir `POST /save`. Template menyediakan SSID manual, parameter OTA yang dapat diedit, dan nilai template untuk mengisi kolom sandi. | Pakai ulang daemon, driver, dan pola AP. Sediakan formulir Wi-Fi baru dengan ruang lingkup yang sempit. |
| Template dan dokumentasi MNIROY | Daftar SSID dinamis, login portal otomatis di iOS/Android, tombol tekan 5 detik, dan penyimpanan banyak profil belum terverifikasi. | Tetapkan semua itu sebagai kriteria penerimaan. |
| Firmware Clova Xiaozhi saat ini | `S99xiaozhi` menjalankan `wpa_supplicant` dan DHCP dari `/etc/xiaozhi/wpa_clova.conf`. Proses pemulihan STA dapat menghentikan `hostapd` dan `dnsmasq`. Listener tombol aplikasi mulai sesudah OTA, sehingga saat jaringan putus tombol provisioning perlu jalur yang tetap berjalan offline. | Pertahankan `wpa_supplicant` sebagai backend. Pindahkan kepemilikan daemon Wi-Fi dan DHCP ke satu pengelola saat fitur diintegrasikan. |
| Rootfs staging | Salinan `hostapd`, `dnsmasq`, dan `wpa_supplicant` adalah aarch64. `wpa_cli` memakai wrapper vendor armhf. | Uji kapabilitas control socket, scan, AP dan DHCP dengan versi driver dan daemon yang sama dengan target. |

Binary MNIROY yang diperiksa memiliki SHA256 `aa2025a3e42ed2165575e1bff99dc39c523746cad50e4b5eeab11b66745df7ce`. Paket lokal berisi installer dan image, dengan portal yang dapat diperiksa melalui binary. Pola hotspot Xiaozhi ESP32 juga menampilkan status dan petunjuk suara, menggunakan API ESP-IDF. [Source Xiaozhi ESP32](https://github.com/78/xiaozhi-esp32/blob/main/main/boards/common/wifi_board.cc)

## Tombol fisik

Referensi GPL S420 v03 mencantumkan enam entri SARADC kanal 0. Label `power`, `vol-`, `vol+`, `wifi`, `<<`, dan `>>` berpasangan dengan kode 116, 114, 115, 139, 105, dan 106. GPIO keymap dalam rootfs vendor dan hasil kalibrasi unit Clova memakai kode lain. Naver mencantumkan model NL-S300KRL. LG mendokumentasikan kombinasi mute dan Bluetooth sebagai reset pabrik pada firmware vendor. [Source vendor](https://github.com/clovadevice/onplus) · [Spesifikasi Naver](https://www.clova.ai/ko/products/on-plus.html) · [Petunjuk LG U+](https://www.lguplus.com/smart-home/device/IOT1000114)

| Kontrol | Bukti Clova | Perilaku firmware saat ini |
|---|---|---|
| `O` / percakapan | EV_KEY 114, plateau 151 mV | Klik tunggal memulai atau melanjutkan percakapan, menginterupsi TTS, atau menghentikan perekaman sesuai state. Klik ganda dalam jendela 350 ms menghentikan media dan meminta giliran bicara. |
| Volume − | EV_KEY 107, 435 mV | Turun 10 poin persentase. Pengaturan volume diteruskan ke Bluetooth ketika aktif. |
| Volume + | EV_KEY 109, 1238 mV | Naik 10 poin persentase. Pengaturan volume diteruskan ke Bluetooth ketika aktif. |
| Mute | EV_KEY 112, 1649 mV | Toggle mic mute dalam mode Xiaozhi, dengan LED merah saat mute. Dalam mode Bluetooth, toggle audio Bluetooth. |
| Bluetooth | EV_KEY 111 menurut log/checkpoint NAND dan listener | Tahan minimal 500 ms untuk toggle Bluetooth, dengan guard 600 ms setelah tombol lain untuk menghindari pantulan ADC. |
| Wi-Fi | Kode 139 pada DTS vendor. DTB final hasil kalibrasi hanya memiliki empat entri ADC. DTB kandidat lama memakai kode 238 untuk label Wi-Fi. | Belum ada fungsi Wi-Fi 5 detik. Tombol fisik dan event tekan/lepas khusus Wi-Fi pada unit target belum terbukti. |

Sumber lokal ialah `dot-audit-20261209/official-onplus/compiled-reference/axg_s420_v03.pp.dts`, `dot-audit-20261209/nfs-ramboot/FINAL-CLOVA-NFS-REPORT.md`, checkpoint Bluetooth, dan `core-firmware/client/main.go`. Kalibrasi ADC berasal dari RAM boot 6.12.32. Firmware harian menggunakan jalur NAND vendor, sehingga pemetaan Wi-Fi dan urutan tekan/lepas perlu diverifikasi pada kernel target di unit lab. Sebelum memilih binding, identifikasi nama perangkat evdev dan rekam satu tekan pendek per tombol. Ukur hold 5 detik pada binding yang sudah teridentifikasi. Jika perangkat ternyata memiliki lima kontrol saja, opsi tahan `O` memerlukan keputusan pengguna. Desain opsi itu mempertahankan klik tunggal/ganda dan menunda aksi klik sampai pelepasan agar tahan panjang tidak memulai percakapan.

## Rancangan

### Tombol dan status

Pengelola Wi-Fi berjalan sejak boot dan mendengarkan event berdasarkan identitas perangkat input, dengan timer monotonik 5 detik untuk kode yang sudah terukur. Timer batal ketika dilepas sebelum waktunya, terjadi putus/sinkronisasi ulang event, atau tombol lain ditekan. Abaikan autorepeat dan aktifkan sekali per hold. Saat masuk sesi, hentikan sesi suara/media secara tertib dan beri pengelola provisioning kepemilikan LED serta speaker. Gunakan helper `clova-led` yang sudah ada dan klip suara lokal agar petunjuk berfungsi saat offline.

| Keadaan | LED yang diusulkan | Suara |
|---|---|---|
| Portal siap | Magenta berkedip | Petunjuk sambung ke AP dan buka portal |
| Menguji koneksi | Kuning berkedip | Petunjuk bahwa AP dapat putus sebentar |
| Berhasil | Hijau singkat, lalu status aplikasi | Nada sukses dan konfirmasi |
| Gagal | Kuning dua kali, lalu kembali ke indikator portal | Dua nada dan petunjuk untuk mencoba lagi |

### Portal dari HP

Gunakan `hostapd` dan `dnsmasq` untuk AP, DHCP, dan DNS captive lokal. AP 2,4 GHz diberi nama `Clova-Setup-<kode-sesi>`. HP menerima halaman lokal melalui deteksi captive Android/iOS atau membuka `http://192.168.4.1/` langsung. Portal menyajikan hasil scan SSID beserta keamanan dan kekuatan sinyal, input SSID manual untuk jaringan tersembunyi, kolom sandi kosong, tombol **Simpan dan sambungkan**, dan **Batal**. Scan dilakukan sebelum berpindah ke AP. Refresh scan saat AP aktif memerlukan dukungan driver yang sudah diuji; jalur dasar tetap memakai hasil scan awal plus SSID manual.

Gunakan AP WPA2-CCMP dengan passphrase acak per sesi dan batas waktu awal 5 menit. Karena perangkat tanpa layar, pengumuman lokal memberikan kode AP sementara saat tombol ditekan secara fisik. Tidak ada pembacaan sandi jaringan atau informasi aktivasi. Portal dan DNS/DHCP diikat ke alamat antarmuka provision. AP tidak dirutekan ke LAN atau internet. Hanya layanan provisioning yang boleh dijangkau dari AP. Periksa secara eksplisit bahwa SSH, OTA, API Genius dan layanan perangkat lainnya tidak dapat diakses lewat AP, termasuk IPv6.

Batasi satu klien konfigurasi pada satu waktu. Proses web berjalan tanpa hak administratif dengan kontrol IPC yang hanya mengizinkan scan, status, simpan kandidat, dan batal. Simpan melalui POST dengan validasi host/origin dan nonce per sesi. Validasi panjang dan jenis input, escape SSID dari scan, gunakan batas ukuran body serta timeout, dan matikan cache. Kirim kredensial melalui IPC atau file mode `0600`, dengan input SSID dikodekan dan PSK WPA2 disimpan dalam bentuk turunan yang sesuai. PSK turunan diperlakukan sebagai rahasia. Portal hanya memakai aset lokal, hanya menayangkan status umum, dan mencatat hasil serta kode kesalahan tanpa SSID atau sandi. Password jaringan dan kunci AP tidak dimasukkan ke URL, argv, respons HTTP, atau log. Provisioning tidak menyediakan API untuk membaca/mengubah OTA, token, identitas, atau konfigurasi aplikasi.

### Banyak jaringan dan pemulihan

Gunakan satu konfigurasi `wpa_supplicant` dengan beberapa blok `network` dan prioritas. Impor blok yang sudah ada saat fitur pertama diaktifkan. Pertahankan izin `0600`, batasi jumlah profil, dan perlakukan penggantian SSID yang sama sebagai pengujian kandidat terpisah. Setelah hotspot hilang, supplicant dapat memilih profil lain. Hook perubahan asosiasi memperbarui DHCP, route, dan DNS untuk jaringan yang baru. [Dokumentasi prioritas wpa_supplicant](https://w1.fi/wpa_supplicant/devel/config_8h.html)

1. Saat simpan, tulis kandidat ke penyimpanan sementara. Simpan profil lama sebagai konfigurasi aktif sampai koneksi baru lolos.
2. Gunakan mode satu radio secara berurutan. Beri tahu pengguna sebelum menghentikan AP, sambungkan hanya ke kandidat, lalu verifikasi SSID hasil asosiasi dan lease DHCP beserta rute/DNS baru. Pemeriksaan keterjangkauan Xiaozhi menggunakan endpoint OTA yang sudah dikonfigurasi dan membedakan kegagalan jaringan dari gangguan layanan. Koeksistensi AP+STA merupakan optimasi setelah pembuktian driver.
3. Setelah lolos, gabungkan profil dengan profil yang ada. Tulis file baru pada filesystem yang sama, lakukan flush dan rename atomik, lalu jalankan mode STA normal.
4. Jika autentikasi, DHCP, atau verifikasi konektivitas gagal, hapus kandidat, buka kembali AP yang sama selama jendela sesi, dan mainkan petunjuk gagal. Saat sesi batal atau habis, pulihkan STA dari profil lama. Tombol 5 detik dapat memulai sesi lagi, termasuk ketika semua profil berada di luar jangkauan. Daya terputus sebelum commit meninggalkan profil sebelumnya sebagai sumber boot.

Satu pemilik state AP/STA mengelola PID daemon dan proses DHCP agar tidak bentrok dengan `S42wifi`/supervisor Xiaozhi. Integrasi hanya menulis profil Wi-Fi dan state provisioning. File konfigurasi Xiaozhi, data aktivasi dan identitas, pengaturan Genius MCP, model/cutoff/window wake word, pairing Bluetooth, dan pengaturan volume terkunci di luar jalur tulis provisioning.

## Validasi sebelum deployment

- **Pemetaan fisik.** Verifikasi lima kontrol yang tercatat dan cari event fisik khusus Wi-Fi. Uji hold 4,9 dan 5,1 detik, autorepeat, bounce, tombol bersamaan, serta perilaku tiap kontrol sebelum/sesudah provisioning.
- **Wi-Fi lab.** Uji boot tanpa SSID yang tersedia, captive pop-up dan akses manual pada Android/iOS, salah sandi, SSID tersembunyi, DHCP gagal, timer habis, batal, listrik putus saat pengujian, dan pindah otomatis di antara dua AP. Verifikasi batas kanal/keamanan sesuai kapabilitas driver. Uji isolasi dari AP dan dari LAN.
- **Regresi aplikasi.** Verifikasi file dan nilai selain profil Wi-Fi tetap sama tanpa membaca nilainya ke log. Sesudah pergantian jaringan, cek koneksi OTA, jalur MCP Genius yang sudah digunakan perangkat, wake word yang dipilih, PDM, speaker, input tombol, dan Bluetooth.

Audit ini tidak memakai unit harian. Pemetaan tombol khusus Wi-Fi dan kemampuan AP/scan pada kombinasi kernel, driver, dan board target masih menjadi syarat sebelum uji fisik. Perubahan antarmuka atau routing hanya dilakukan pada tahap lab dengan konfirmasi sesuai AGENTS.md.

## Hasil uji fisik pertama (2026-12-12) dan perbaikannya

Uji fisik pertama memakai HP Android. Empat temuan, semuanya sudah diperbaiki dan dibuktikan ulang di perangkat.

1. **Portal menolak HP.** POST dari WebView captive portal Android memakai `Origin: null` dan `Sec-Fetch-Site: cross-site`. Keduanya dulu ditolak sehingga tidak ada HP yang bisa menyimpan jaringan dan perangkat tidak pernah mencoba kredensialnya. Sekarang hanya origin asing eksplisit yang ditolak; nonce sekali pakai tetap menjadi proteksi CSRF. Diuji lewat HTTP nyata di perangkat: biner lama membalas 403, biner baru 200 lalu menyerahkan kredensial.
2. **Daftar jaringan tidak bisa diketuk.** Daftar berupa teks di dalam `<details>` plus `<datalist>` yang tidak dimunculkan WebView Android, jadi SSID harus diketik manual. Sekarang setiap jaringan adalah tombol yang mengisi kolom SSID, mencentang "jaringan terbuka" bila perlu, dan memindahkan fokus ke kolom sandi. Skrip halaman memakai CSP `script-src 'nonce-…'`, bukan `unsafe-inline`.
3. **Suara panduan seperti chipmunk.** WAV panduan 16 kHz mono. `plughw:0,0` tidak melakukan resample, sehingga panduan 8,64 detik selesai dalam 5,25 detik. Semua panduan dikodekan ulang ke **48 kHz stereo S16_LE** — format yang sama dengan chime startup dan notifikasi Bluetooth — dengan durasi tetap, dan diputar memakai argumen `aplay` milik klien. `clova-wifi check` sekarang menolak format lain.
4. **Kandidat ditolak terlalu cepat.** Blok supplicant yang dihasilkan memaksa `proto=RSN`/`pairwise=CCMP`, yang hanya mempersempit jaringan yang bisa disambung. Sekarang blok tersebut sama persis dengan profil vendor yang sudah terbukti (`key_mgmt=WPA-PSK`). Kegagalan kandidat kini mencatat `station test failed (wpa_state=…)` beserta alasan dari supplicant, bukan diam-diam membuka AP lagi.

Selain itu, `S99xiaozhi stop` tidak menunggu supervisor lama, yang masih memegang pengelola Wi-Fi-nya sendiri selama sekitar 17 detik; AP pengaturan bisa dibongkar di tengah sesi. Sekarang `stop` menunggu (maksimal 25 detik), mematikan sisa proses, membersihkan aturan firewall provisioning, dan `cleanup_children` tidak lagi cocok dengan hostapd/dnsmasq.

Pelajaran untuk tahap berikutnya: uji portal wajib memakai HP nyata sejak awal, dan setiap aset audio harus diverifikasi terhadap format yang benar-benar diputar perangkat, bukan hanya format yang dianggap benar.
