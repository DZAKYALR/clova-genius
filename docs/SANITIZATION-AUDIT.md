# Audit Sanitasi Firmware Publik & Dependensi Runtime

Tanggal: 2026-12-15. Lingkup: menentukan komponen mana di dalam paket rilis yang
**boleh didistribusikan**, mana yang **harus dibuang**, mana yang **wajib
dipertahankan demi hardware**, dan mana yang sebaiknya **diambil dari perangkat
pengguna sendiri**. Semua pemeriksaan **baca-saja** terhadap rootfs paket dan
kode sumber; tidak ada penulisan NAND.

Rujukan temuan awal: [`BASE-FIRMWARE-PROVENANCE-AUDIT.md`](BASE-FIRMWARE-PROVENANCE-AUDIT.md).

---

## 1. Metode

1. Rootfs dari `Clova-Xiaozhi-v1.2.1-Windows-x64.zip` diekstrak ke disk.
2. Rantai boot dibaca dari `/etc/inittab` → `/etc/init.d/rcS` → setiap `S??*`.
3. Untuk setiap biner vendor dicari siapa yang menjalankannya: `grep` pada
   `/etc/init.d/*` dan skrip proyek, lalu dicek apakah prosesnya hidup.
4. Untuk setiap berkas rahasia dicari pembacanya.
5. Setiap biner yang memuat penanda `BEGIN ... PRIVATE KEY` diperiksa konteks
   byte-nya, supaya konstanta header OpenSSL tidak salah dilaporkan sebagai kunci.

---

## 2. Rantai boot (fakta)

`/etc/inittab` menjalankan `/etc/init.d/rcS`, yang menjalankan **setiap**
`/etc/init.d/S??*` berurutan. Yang relevan:

| Skrip | Isi | Milik |
|---|---|---|
| `S01logging` | syslog ke `/var/log` | vendor |
| `S03datamount` | handler `data_ubi_handle`/`data_ext4_handle` **dikomentari** → tidak melakukan apa pun | vendor |
| `S05linkplay.sh` | `mknod /dev/nvram c 211 0`; `ubiattach -m 5` + mount `/bkupgrade`; salin `dmixer_48k.conf`; `source /system/workdir/evn_amlogic.sh`; `ifconfig lo up`; symlink i2c; `mkdir /vendor/bsa`. `boa &` dan `rootApp &` **dikomentari** | vendor |
| `S10mdev`, `S20urandom` | standar | vendor |
| `S40network` | `ifup -a` | vendor |
| `S41inetd` | `inetd -f` | vendor |
| `S45asound` | `sed` `/etc/asound.conf` (`hw:0,1` ↔ `hw:0,2` menurut device-tree) | vendor |
| `S55dropbear` | SSH key-only, **mati kecuali** `enable_ssh` + `authorized_keys` | **kita** |
| `S60input` | `/usr/bin/input_eventd &` | vendor |
| `S80dnsmasq` | dnsmasq | vendor |
| `S81spotify` | librespot | vendor |
| `S99xiaozhi` | supervisor klien + Wi-Fi terkelola + LED + amp | **kita** |

**Temuan kunci:** `S99xiaozhi` (milik kita) secara eksplisit menjalankan
`killall -9 rootApp` sebelum mengambil alih ALSA dan `wlan0`. Aplikasi utama
vendor **tidak dipakai**.

---

## 3. Dependensi runtime proyek ini (fakta)

| Kebutuhan | Disediakan oleh | Apakah menyentuh pohon vendor? |
|---|---|---|
| Klien suara | `/usr/local/bin/clova-xiaozhi-v2` (Go statis, kita) | tidak |
| Tombol fisik (O, dll.) | klien membuka **`/dev/input/event0` langsung** | tidak |
| Speaker | `/usr/bin/aplay` → wrapper → `/opt/xiaozhi/bin/aplay` + `/opt/xiaozhi/lib` + `/opt/xiaozhi/share/alsa` | **tidak** |
| Mikrofon | `/usr/bin/arecord` → wrapper → `/opt/xiaozhi/bin/arecord` | **tidak** |
| Wi-Fi | `wpa_supplicant` + `udhcpc` + `/opt/clova-wifi/bin/clova-wifi` | tidak |
| Bluetooth A2DP | `/opt/bt/**` (BlueZ + BlueALSA + LADSPA EQ) | tidak |
| Wake word | `/opt/mww/**` (microWakeWord + TFLite) | tidak |
| SSH maintenance | `/opt/ssh/**` | tidak |
| LED | `/usr/local/bin/clova-led` (kita) | tidak |

Bukti penting: `/usr/bin/aplay` dan `/usr/bin/arecord` hanyalah skrip 204/323
byte yang `exec /lib/ld-musl-armhf.so.1 --library-path /opt/xiaozhi/lib
/opt/xiaozhi/bin/aplay`. Jadi **seluruh tumpukan audio kita mandiri di
`/opt/xiaozhi/`**; `/system/workdir/lib/alsa/**` dan
`/system/workdir/bin/aplay` vendor **tidak dipakai**.

---

## 4. Klasifikasi komponen

### Tier 1 — DIBUANG sekarang (aman, tanpa uji hardware) ✅ selesai di v1.2.1

Ketiganya adalah **rahasia vendor**, dan masing-masing hanya dibaca oleh biner
yang **tidak pernah dijalankan** oleh proyek ini:

| Berkas | Pembaca satu-satunya | Status pembaca | Keputusan |
|---|---|---|---|
| `system/workdir/misc/stunnel.pem` | biner `stunnel` | tidak pernah dijalankan (tidak ada skrip init) | **dibuang** |
| `system/workdir/ble_local_keys` | `bsa_server` | tidak pernah dijalankan (tidak ada skrip init) | **dibuang** |
| `etc/dhcpcd.secret` | `/usr/sbin/dhcpcd` | tidak pernah dijalankan (gambar ini memakai `udhcpc`) | **dibuang** |

Konsekuensi: paket rilis v1.2.1 berbeda dari v1.2 **hanya** pada tiga berkas ini
(terverifikasi: 1.286 → 1.283 berkas, tidak ada berkas lain yang berubah isi).

> **Kunci yang sudah terbit dianggap bocor.** Ketiganya sudah ada di rilis v1.0,
> v1.1.0-rc2, dan v1.2. Lihat
> [`GITHUB-RELEASES-REMEDIATION.md`](GITHUB-RELEASES-REMEDIATION.md).

### Tier 2 — DAPAT dibuang, **tetapi butuh uji perangkat dulu** (belum dikerjakan)

Biner dan data vendor yang tidak punya pemanggil, tetapi belum pernah diuji
hilang di perangkat nyata. Total ± **45 MiB** dari 48 MiB pohon vendor.

| Kelompok | Contoh | Ukuran | Alasan belum dibuang |
|---|---|---|---|
| Aplikasi utama vendor | `rootApp`, `boa`, `smplayer`, `cxdish`, `asr_tts` | — | `rootApp` di-`kill` oleh supervisor kita, tetapi bisa jadi ia melakukan inisialisasi hardware (amp/DSP/LED) sebelum dibunuh |
| Tumpukan cloud LG | `stunnel`, `stunnel.conf`, `ca.pem`, `a01*update`, `iptvagent`, `intercom` | — | tidak dipanggil; perlu dipastikan tidak ada efek samping boot |
| Tumpukan BLE/Alexa | `bsa_server`, `apple_remote`, `clova_alert` | — | tidak dipanggil |
| Pustaka vendor | `lib/libhrsc.so`, `libiptv.so`, `libmvmsg.so`, `lib/libasound.so.2.0.0` | 9,6 MiB | milik siapa pun yang memanggil biner di atas |
| Prompt suara Korea | `misc/Voice-prompt/kr/**` | — | milik tumpukan cloud LG |
| Aset pabrik | `misc/mcu.bin`, `jffs2.img`, `factory_fat32.img`, `misc/rftest/**`, `script/burnrootImage.sh` | — | hanya untuk produksi/pabrik |
| Berkas lisensi vendor | `lib/license.txt` (token `Auth to linkplay_naver_test_20190107`, **kedaluwarsa 2019-07-06**) | 4 KiB | dibaca hanya oleh `asr_tts` |
| Alat diagnostik | `bin/iperf`, `httping`, `ntpdate`, `i2c*`, `uart_test`, `logtool`, `nvram_*`, `fnvram_*`, `mtd_write`, `iwpriv`, `dhd_priv` | — | tidak dipanggil |

**Uji minimum sebelum membuang Tier 2:** boot perangkat, wake word, tombol O,
volume/power, speaker, mikrofon, Bluetooth, Wi-Fi, LED, dan pemutaran media.

### Tier 3 — WAJIB dipertahankan (menyentuh hardware langsung)

| Berkas | Alasan |
|---|---|
| `/etc/init.d/S05linkplay.sh` | `mknod /dev/nvram`; mount `/bkupgrade`; symlink i2c |
| `/system/workdir/evn_amlogic.sh` | di-`source` saat boot |
| `/etc/init.d/S60input` + `/usr/bin/input_eventd` + `/etc/adckey/**` | menangani tombol ADC (volume, power, WiFi-config) di level hardware |
| `/etc/init.d/S45asound` + `/etc/asound.conf` | pemilihan kartu ALSA menurut device-tree |
| `/etc/avskey/avs_key.kl` | tabel keymap, bukan rahasia |
| `/lib/modules/**` | driver kernel (Wi-Fi, audio, NAND) |
| `/system/workdir/misc/config` | disalin ke `/tmp` oleh `evn_amlogic.sh` |

### Tier 4 — Solusi sebenarnya: **ambil dari perangkat pengguna** (desain, belum dikerjakan)

Paket publik idealnya **tidak** membawa pohon vendor sama sekali. Ini
memungkinkan karena installer **sudah** mem-backup partisi system perangkat
lewat SSH (`tar -czf - -C /mnt/sys .`) sebelum menulis NAND.

Desain: paket publik hanya berisi overlay milik kita + komponen open source;
installer membaca pohon vendor dari perangkat (atau dari arsip backup
pengguna), menggabungkannya dengan overlay, lalu menulis hasil gabungan.

Ini menghapus seluruh masalah redistribusi tanpa perlu membuang satu berkas pun
dari perangkat, dan otomatis benar untuk setiap revisi firmware vendor.
**Butuh perubahan installer + uji hardware**, jadi belum dikerjakan.

---

## 5. Yang sudah dikerjakan di v1.2.1

1. **Tier 1 dibuang** dari jalur rilis. Implementasi di dua tempat dengan satu
   sumber kebijakan (`VENDOR_SECRETS` di `audit_release_package.py`):
   - `windows-installer/scripts/package_release.py` — membuang saat repackage;
     gagal bila berkas rahasia tidak ada di base (agar tidak diam-diam lolos).
   - `core-firmware/builder/build_public_rootfs.py` — `should_skip()` membuang,
     `verify_output()` menolak, `--self-test` membuktikan guard-nya menyala.
2. **Gerbang rilis permanen** di `audit_release_package.py`:
   - `vendor secret dropped:` untuk tiap berkas Tier 1;
   - `no private key material in any shipped text file` — memindai setiap berkas
     non-ELF < 256 KB untuk header kunci privat (ELF dilewati agar konstanta
     OpenSSL di `libhrsc.so` tidak jadi positif palsu);
   - `carries the stock vendor firmware tree it patches` — jumlah entri
     `system/workdir/` dipatok, sehingga penukaran/pengeditan biner vendor
     tertangkap di sini, bukan di perangkat.
3. **`LICENSES.md` diperbaiki**: klaim lama yang salah ("Firmware publik tidak
   menyertakan kunci privat") dihapus; ditambah bagian firmware vendor tak
   berlisensi, atribusi Mozilla CA bundle (MPL-2.0), dan catatan bahwa kunci
   v1.0–v1.2 bocor.

**Bukti gerbang bekerja:** paket v1.2 tersanitasi **lulus 52 pemeriksaan**;
paket RC1 lama **ditolak dengan 5 kegagalan** (tiga berkas rahasia + pemindaian
kunci + jumlah entri pohon vendor).

---

## 6. Rekomendasi

| # | Rekomendasi | Butuh |
|---|---|---|
| 1 | Uji Tier 2 (buang biner vendor mati) di perangkat, lalu perbarui `EXPECTED_VENDOR_TREE_ENTRIES` | uji hardware |
| 2 | Implementasikan desain Tier 4 (ambil pohon vendor dari perangkat) | perubahan installer + uji hardware |
| 3 | Jangan publikasikan rilis apa pun yang gagal `audit_release_package.py` | kebijakan |
| 4 | Perlakukan `stunnel.pem`/`ble_local_keys`/`dhcpcd.secret` sebagai bocor: jangan pakai ulang, jangan pernah ditambahkan kembali | kebijakan |
| 5 | Jalankan `--self-test` pada kedua builder sebagai bagian CI | kebijakan |

---

## 7. Catatan metode (kontrol positif palsu)

`grep` awal menemukan penanda `BEGIN RSA PRIVATE KEY` di tiga berkas biner:
`system/workdir/lib/libhrsc.so`, `bin/a01remoteupdate`, `bin/iptvagent`.
Pemeriksaan konteks byte menunjukkan semuanya adalah **konstanta string header
PEM milik OpenSSL** yang ter-link ke pustaka tersebut:

```
\x00-----END PRIVATE KEY-----\x00-----BEGIN PRIVATE KEY-----\x00-----END RSA PRIVATE KEY-----\x00-----BEGIN RSA PRIVATE KEY-----\x00-----END X509
```

Bukan kunci yang tertanam. Karena itu pemindai gerbang rilis hanya memeriksa
berkas non-ELF berukuran kecil. Satu-satunya berkas kunci privat yang nyata
adalah `system/workdir/misc/stunnel.pem`.
