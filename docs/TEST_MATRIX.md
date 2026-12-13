# Matriks Pengujian — v1.1

Dokumen ini mencatat **apa yang benar-benar diuji, di perangkat mana, dengan build
mana, dan apa hasilnya** — termasuk yang **belum** diuji. Prinsipnya sama dengan
audit rilis: setiap klaim harus punya bukti.

Aturan: [`SAFETY_RULES.md`](SAFETY_RULES.md) §13 ·
Installer: [`INSTALLER_ARCHITECTURE.md`](INSTALLER_ARCHITECTURE.md) ·
Firmware: [`FIRMWARE_ARCHITECTURE.md`](FIRMWARE_ARCHITECTURE.md)

> **Catatan status:** firmware v1.1 **beku**; kedua perangkat tidak disentuh lagi.
> Baris yang bertanda **belum diuji** tetap belum diuji dan **tidak** akan
> dilengkapi dengan melakukan flash ulang hanya untuk melengkapi laporan.

---

## 1. Legenda

| Tanda | Arti |
| --- | --- |
| ✅ **PASS** | berhasil di hardware, dengan bukti |
| 🐞 **BUG** | gagal di hardware karena bug yang kemudian diperbaiki |
| ⛔ **BELUM DIUJI** | tidak pernah dijalankan di hardware |
| — | tidak berlaku |

Perangkat:

| Unit | Peran | Identitas |
| --- | --- | --- |
| **Clova #1** | pengembangan firmware; semua uji firmware fisik | `dev_serial_num=10000001`, MAC `c0:84:7d:00:00:01`, `nv_ro` `1a2b3c4d…` |
| **Clova #2** | uji installer dari PC Windows | `dev_serial_num=20000002`, MAC `d4:12:43:00:00:02`, `nv_ro` `5e6f7a8b…` |

PC penguji: **`PC-Penguji`** (Windows 10/11 64-bit), folder
`D:\ESP-PROJECTS\Clova-Speaker\Clova-Xiaozhi-v1.1-Windows-x64\`.

---

## 2. Build installer yang pernah ada

Setiap build dikenali dari SHA256-nya. **Hanya build terakhir yang dikirim.**

| # | SHA256 | Ukuran | Commit / tag | Isi |
| --- | --- | --- | --- | --- |
| A | `1646c4bbddc839e5e8599903651d9de83a042e343ce2edf4c3a05f276aa65017` | 7 526 912 B | `30aa504` / `v1.1-clova1-final-20261212` | rilis v1.1 pertama |
| B | `f4796832…` | 7 539 200 B | `4c002fc` / `v1.1-clova1-installer-ramboot-fix-20261212` | Perbaikan 1 |
| C | `c7e6aa80d9acf02e60b5888dc3be5b79aa076bd33d4a88a8dbd1dd8ba71bd253` | 7 547 904 B | `5c37552` / `v1.1-clova1-installer-ecc-gate-20261212` | Perbaikan 2 |
| D | `1fac6e354c0b83fb52aa4107c8081d46554df06168fea22d23995d843f0d78d5` | 7 553 536 B | `34fd369` / `v1.1-clova1-installer-ecc-fingerprint-20261212` | Perbaikan 3 |
| E | `464a8a5aff3c891312e6ec01083ebbc0189c2e7a443c62676ab68f040c7f578a` | 7 556 608 B | `153b473` / `v1.1-clova1-installer-identity-pin-20261212` | Perbaikan 4 — **DIKIRIM** |

Hash penuh build B–D tidak lagi tersedia (binary-nya sudah tidak ada di disk);
hash build E dan A terdokumentasi lengkap. Build C dan D sempat ada di PC Windows
dan **sudah diukur di sana** sebelum ditimpa.

---

## 3. Mode installer di Clova #2 — hasil fisik

Ini inti dokumen: setiap mode, build yang menjalankannya, dan hasilnya.

| Mode | Build | Hasil | Bukti / catatan |
| --- | --- | --- | --- |
| **Test RAM Boot Only** | A `1646c4bb…` | 🐞 **BUG 1** | sesi RAM sehat dilaporkan *"RAM Boot Only gagal"* hanya karena `ec_ecc_err=1` di blok 414 |
| **Test RAM Boot Only** | C `c7e6aa80…` dan sesudahnya | ✅ **PASS** | sesi RAM dinyatakan **siap**; temuan ECC jadi peringatan terpisah yang menyebut blok 414; 0 byte ditulis |
| **Backup Only** | siklus ini | ✅ **PASS** | dua backup lengkap dihasilkan dan **lolos SHA256 10/10** saat diperiksa dengan `certutil` di PC |
| **Configure Only** | B `f4796832…` | 🐞 **BUG 2** | operasi tulis diblokir: gerbang mencari `nand-audit.txt` di akar folder, bukan di subfolder backup |
| **Configure Only** | C `c7e6aa80…` | ✅ **PASS** | konfigurasi tersimpan; perangkat reboot; pengaturan terbaca kembali |
| **Fresh Install** | C `c7e6aa80…` | 🐞 **BUG 3** | ditolak *"pola ECC berbeda dari kondisi perangkat sekarang"* terhadap backup yang sama, hanya karena konfigurasi sudah ditulis |
| **Fresh Install** | D `1fac6e35…` | 🐞 **BUG 4** | ditolak *"backup itu milik perangkat lain"* terhadap backup unit itu sendiri |
| **Fresh Install** | **E `464a8a5a…`** | ✅ **PASS** | **dikonfirmasi pemilik: "Fresh Install v1.1 pada Clova #2 berhasil dan seluruh fungsi normal"** |
| **Update Firmware** | — | ⛔ **BELUM DIUJI** | tidak ada bukti penerimaan di hardware |
| **Restore Original** | — | ⛔ **BELUM DIUJI** | belum pernah dijalankan di hardware |

### 3.1 Kenapa Update Firmware juga ditandai belum diuji

Bukti yang menentukan: sebuah Update Firmware **selalu** membuat folder
`clova-checkpoint-<stamp>` di folder backup. Di
`D:\…\Clova-Xiaozhi-v1.1-Windows-x64\backups\` hanya ada **dua** folder, dan
keduanya `clova-full-backup-*` (hasil **Backup Only**). Tidak ada
`clova-checkpoint-*` di PC mana pun, dan tidak ada catatan pengujiannya di repo.

Release note v1.0 juga secara eksplisit memperingatkan agar mode Update Firmware
paket itu tidak dipakai untuk downgrade bersih — jadi mode ini memang belum pernah
dinyatakan teruji.

> Bila pemilik pernah menjalankan Update Firmware dan hasilnya baik, baris ini
> dapat diperbarui menjadi PASS dengan menyebut build-nya. Sampai itu ada, statusnya
> tetap **BELUM DIUJI** — dan tidak akan dilengkapi dengan flash ulang hanya demi
> laporan.

### 3.2 Rantai bukti bug

Keempat bug terbaca dari layar installer di PC Windows. Installer **tidak menulis
berkas log sama sekali** (tidak ada registry, `.ini`, atau setelan tersimpan —
sudah dipastikan dari sumber), sehingga penyebabnya disimpulkan dari rantai bukti,
bukan dari log:

| Bug | Pesan yang dilaporkan | Sumber di kode | Bukti pendukung |
| --- | --- | --- | --- |
| 1 | *"RAM Boot Only gagal"* | `TestRAMBootReadOnly` (satu nilai kembali) | `mtd1` Clova #2: `good_ec=895`, hanya `ec_ecc_err=1` di blok 414 |
| 2 | operasi tulis diblokir | `historicalBackupCandidates` (mencari di akar) | tidak ada `nand-audit.txt` di akar folder backup |
| 3 | *"pola ECC berbeda dari kondisi perangkat sekarang"* | `damageDifference` (menghitung UBIFS) | kedua backup mencatat blok 414 yang sama; hanya `good_ec` bergeser |
| 4 | *"backup itu milik perangkat lain"* | `backupRecordsSameFault` (pin `mtd0`) | `mtd0` berbeda di kedua backup; `mtd2` byte-identik — lihat [`ECC-NAND-NOTES.md`](ECC-NAND-NOTES.md) §6 |

---

## 4. Firmware di Clova #1 — hasil fisik

Firmware v1.1 (`clova-xiaozhi-v1.1-rootfs.tar.gz` `83b6e6e8…`) dan ketiga
binary-nya. **Ini build yang benar-benar ada di perangkat**, dan satu-satunya yang
hasil fisiknya tercatat di bawah:

| Berkas | SHA256 |
| --- | --- |
| `usr/local/bin/clova-xiaozhi-v2` | `b4a6797bad1a627e29ed6ea84bc5b2ed920b89b1cc5b181e03cc660c96d4bdb6` |
| `opt/clova-wifi/bin/clova-wifi` | `621996736161df6762690ece1b92fdfe3fd6ace93b482709df0c2edfa40660a9` |
| `opt/mww/bin/kws_stdin` | `859a969b8555fe79b729aaa2e2f7e2ad46a33546ab3cbf12cd3e66b169439069` |

| Fitur / perilaku | Status | Bukti |
| --- | --- | --- |
| Banner boot melaporkan **v1.1.0** | ✅ | 4 cold boot berturut-turut membaca `CLOVA_VERSION` dari `/etc/clova-release` |
| Baris log mikrofon menyebut model yang benar | ✅ | `+ ALEXA` / `+ JARVIS` sesuai model yang dimuat |
| Pilihan kata pemicu **bertahan** di NAND | ✅ | boot 1–2 memuat Jarvis dari `/etc/xiaozhi/wakeword.json`; menghapus berkas → kembali Alexa (boot 3) |
| Chime startup + sapaan Dewi | ✅ | terdengar di setiap cold boot |
| Mikrofon aktif, tanpa `panic`/`fatal` | ✅ | log 4 cold boot bersih |
| **Notifikasi suara Dewi mode Bluetooth** | ✅ | 3 cold boot fisik (dikonfirmasi pemilik) |
| **Provisioning Wi-Fi AP (FASE 2)** | ✅ | 11 uji penerimaan fisik + 3 cold boot (dikonfirmasi pemilik) |
| Portal dari **ponsel sungguhan** | ⚠️ sebagian | perbaikan Android sudah diverifikasi lewat HTTP nyata; **satu** pemeriksaan tersisa (lihat §4.1) |
| Server OTA dari portal | ✅ | tombol *Simpan server* menyimpan dan terbaca kembali |
| Kalibrasi Jarvis (`prob=0.934`, 0 false trigger) | ✅ | ~80 detik percakapan normal |

### 4.1 Satu pemeriksaan fisik yang masih tersisa

Listener portal diikat ke `wlan0` (`SO_BINDTODEVICE`), jadi perangkat tidak bisa
mengakses portalnya sendiri — pemeriksaan ini **hanya bisa dilakukan dari
ponsel**. Yang belum dikonfirmasi: tahan Mute → sambung ke hotspot → pilih
**Jarvis** → *Simpan kata pemicu* → kembali ke **Alexa** dan simpan lagi (harus
**tidak** meminta sandi Wi-Fi) → simpan Wi-Fi → ucapkan **"Hey Jarvis"** → buka
portal lagi dan pastikan pilihannya bertahan.

**Ini bukan blocker rilis** dan tidak akan dilengkapi dengan menyentuh perangkat.

### 4.2 Paket RC 2026-12-13 — klien diperkuat, diuji **offline saja**

Paket `1.1.0-rc` mengganti klien dengan build yang tidak lagi menulis token Device
Plane ke log (§ `CHANGELOG.md` 1.1.0-rc). Angka yang berbeda dari §4:

| Berkas | SHA256 |
| --- | --- |
| `clova-xiaozhi-v1.1-rootfs.tar.gz` | `8fff36d6906ca7266a27a894c138cea167e0b02c158f0667c28766ffadc7fe86` |
| `usr/local/bin/clova-xiaozhi-v2` | `29e81dc4e8c8c0328c2592a3443169fb52b87da44c34201abd01e81d4db58fd7` |

`clova-wifi` dan `kws_stdin` tidak berubah; boot chain dan installer tetap
byte-identical. Rootfs RC berbeda dari rootfs di §4 **hanya pada satu member**,
`usr/local/bin/clova-xiaozhi-v2`, dan build ulang menghasilkan hash yang sama.

| Perilaku baru | Status | Bukti |
| --- | --- | --- |
| Token dikirim sebagai `Authorization: Bearer` | ⚠️ offline | 6 unit test baru di `core-firmware/client/device_plane_test.go` |
| Konfigurasi lama `?token=…` tetap didial apa adanya | ⚠️ offline | unit test kompatibilitas; URL tidak diubah |
| Tidak ada URL/token di log sukses maupun log galat | ⚠️ offline | unit test redaksi (`redactURL`, `scrubSecrets`) |
| Device Plane tetap nonaktif tanpa `device_plane_ws_url` | ⚠️ offline | unit test |

**Belum diuji di perangkat fisik.** Clova #1 dan Clova #2 tetap menjalankan build
§4 (`b4a6797b…`). Sebelum dijadikan rilis stabil, jalankan satu siklus di
perangkat: cold boot, Device Plane menyala dengan token header, dan Device Plane
menyala dengan token query legacy.

---

## 5. Uji otomatis

| Lapis | Perintah | Hasil |
| --- | --- | --- |
| Unit test installer | `go test ./...` (dari `windows-installer/`) | ✅ hijau (`landiscover`, `orchestrator`, `ramboot`, `sshflash`) |
| Unit test klien (RC) | `go test ./...` (dari `core-firmware/client/`) | ✅ hijau, termasuk 6 tes keamanan Device Plane baru |
| Analisis statis | `go vet GOOS=windows ./...` | ✅ bersih |
| Analisis statis klien | `go vet ./...` (dari `core-firmware/client/`) | ✅ bersih |
| Reproducibility klien (RC) | build ulang klien dari source yang sama | ✅ byte-identical `29e81dc4…` |
| Reproducibility rootfs (RC) | build ulang rootfs dari base beku + klien RC | ✅ byte-identical `8fff36d6…` |
| Format | `gofmt -l` | ✅ bersih (kecuali `internal/ramboot/amlboot.go` dan `ogg_media.go`, tidak rapi sejak sebelum perubahan ini) |
| Audit paket (folder) | `audit_release_package.py <folder>` | ✅ **39/39 PASS** |
| Audit paket (zip) | `audit_release_package.py <zip>` | ✅ **39/39 PASS** |
| Reproducibility installer | build ulang dari clone bersih tag → bandingkan hash | ✅ byte-identical `464a8a5a…` |
| Reproducibility zip | zip ulang folder dengan recipe deterministik | ✅ byte-identical |
| Verifikasi bundle | `git clone <bundle>` → cek tag | ✅ tag perbaikan 4 ada, tag firmware beku tetap `30aa504` |
| Checksum checkpoint | `sha256sum -c SHA256SUMS` | ✅ seluruh berkas OK |

### 5.1 Tes regresi yang benar-benar menangkap bug lama

Tes ini **gagal** bila aturan lama dipasang kembali, dan **lulus** dengan aturan
sekarang — jadi ia bukan tes yang bisa "diperbaiki" dengan menyamakan fixture.

| Bug | Aturan lama dipasang kembali | Tes yang gagal |
| --- | --- | --- |
| 3 | perbandingan versi `5c37552` | empat tes baru, termasuk yang mereproduksi pesan *"pola ECC berbeda dari kondisi perangkat sekarang"* |
| 4 | pin `mtd0` saja (versi `1fac6e35…`) | `TestECCGateAcceptsTwoBackupsOfOneDeviceWhoseBootloaderDumpsDiffer`, `TestECCGateRefusesABackupFromAnotherDeviceByItsIdentityPartition`, `TestECCGateRetriesTheIdentityReadAFixedNumberOfTimes` |
| Device Plane log (item 4 v1.2) | cetak URL apa adanya, tanpa header | `TestRedactURLKeepsOnlySchemeHostPath`, `TestScrubSecretsMasksTokenEverywhereItCanAppear`, `TestDevicePlaneSendsBearerHeaderAndRedactsLog`, `TestRunLoopLogHidesTokenOnDialFailure` |

### 5.2 Guard audit paket terbukti nyata

Installer lama dipasang kembali ke folder paket, lalu audit dijalankan:

| Installer dipasang kembali | Exit | Pemeriksaan gagal |
| --- | --- | --- |
| `1fac6e35…` (Perbaikan 3) | 1 | 2 (termasuk pemeriksaan penanda identitas) |
| installer v1.0 | 1 | 7 |
| installer RC `startup-audio-rc-r3` | 1 | 7 |

---

## 6. Yang belum diuji — ringkas

| Item | Alasan |
| --- | --- |
| **Restore Original** (installer) | belum pernah dijalankan di hardware |
| **Update Firmware** (installer) | tidak ada bukti penerimaan di hardware (tidak ada folder `clova-checkpoint-*`) |
| Portal dari ponsel — satu alur pergantian kata pemicu | listener diikat ke `wlan0`; hanya bisa diuji dari ponsel |
| Cold boot dengan cabut-colok daya (Clova #1) | hanya `reboot` lewat SSH yang tersedia; cabut-colok fisik terakhir dilakukan pemilik pada FASE 2 |
| **Klien RC (token Device Plane)** — seluruh perilaku baru di §4.2 | paket RC belum pernah di-flash; klaimnya bertumpu pada unit test, build reproducibel, dan audit paket |

**Tidak ada** dari item di atas yang akan dilengkapi dengan melakukan flash ulang
atau menyentuh perangkat hanya demi kelengkapan laporan.

---

## 7. Cara mereproduksi

```sh
# dari source/windows-installer
export GOROOT=<toolchain go lokal>
export GOFLAGS="-mod=mod -buildvcs=false"

go test ./...
GOOS=windows GOARCH=amd64 go vet ./...
./scripts/build_windows.sh /keluaran/ClovaXiaozhiInstaller.exe
python3 scripts/audit_release_package.py /folder/paket
python3 scripts/audit_release_package.py /folder/paket.zip
```

Urutan pengujian di perangkat (untuk rilis berikutnya), **hanya dengan izin
pemilik**:

1. **Test RAM Boot Only** — pastikan sesi RAM dinyatakan **siap** dan 0 byte
   ditulis, terlepas dari peringatan ECC.
2. **Fresh Install** atau **Update Firmware** ke folder backup yang sama **tanpa**
   membuat backup baru.
3. Bila ditolak, kirimkan kalimat penolakannya **apa adanya** — pesannya menyebut
   bukti mana yang berbeda (termasuk digest `mtd2` yang terbaca).
