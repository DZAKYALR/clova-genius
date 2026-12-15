# Catatan ECC NAND, Sidik Jari Kerusakan, dan Validasi Backup — v1.1 / v1.2.1

Dokumen ini mengumpulkan **seluruh temuan dan perbaikan** seputar ECC NAND pada
siklus v1.1: cara membaca laporan audit, apa arti setiap angka, temuan nyata di
Clova #2, empat bug yang ditemukan karenanya, dan bagaimana backup divalidasi.

**§9 adalah koreksi v1.2.1:** `mtd2` tetap penanda identitas yang benar, tetapi
hash mentahnya tidak stabil karena UBI menulis ulang penghitung erase di header
EC-nya. Perbandingannya kini memakai isi identitas, bukan hash seluruh partisi.

Implementasi: `windows-installer/internal/sshflash/nand_audit.go` ·
Alat NAND: `core-firmware/tools/clova_nand_tool.c` ·
Aturan: [`SAFETY_RULES.md`](SAFETY_RULES.md) §3 ·
Pengujian: [`TEST_MATRIX.md`](TEST_MATRIX.md)

---

## 1. Anatomi laporan audit

`clova-nand-tool audit` mencetak, antara lain:

```
MTD0 ... blocks=160 ecc_corrected=0 ecc_failed=0 badblocks=0
MTD1_UBI_SCAN good_ec=895 good_vid=697 empty_ec=0 ec_ecc_err=1 ecc_failed_before=8 ecc_failed_after=12 ecc_corrected_delta=0
MTD1_EC_ECC_ERR block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=4
MTD2 ... blocks=8 ...
MTD3 ... blocks=...
NAND_AUDIT_RO_OK
```

### 1.1 Angka yang **bukan** kesehatan

| Field | Artinya sebenarnya |
| --- | --- |
| `good_ec` | berapa blok `mtd1` yang header `UBI#`-nya utuh — **status alokasi UBIFS** |
| `empty_ec` | berapa blok `mtd1` yang terhapus — **status alokasi UBIFS** |
| `good_vid` | berapa blok dengan volume id UBIFS valid — **status alokasi UBIFS** |

Angka-angka ini menunjukkan **di mana sistem berkas menaruh datanya**, bukan
sehat atau tidaknya flash. Setiap penulisan ke `/mnt/sys` (UBIFS di
`/dev/ubi0_0` = `mtd1`) menghapus dan menulis ulang blok, jadi angkanya memang
berubah. **Tidak pernah** dipakai untuk menilai kerusakan.

### 1.2 Angka yang **memang** bukti kerusakan

| Field | Artinya |
| --- | --- |
| `ec_ecc_err` | berapa blok `mtd1` yang **header EC-nya gagal dibaca ECC** |
| `MTD1_EC_ECC_ERR block= offset= r= errno= failed_delta=` | blok mana, di offset mana, berapa byte terbaca, kode error, dan berapa kegagalan ECC yang dihasilkan |
| `ecc_failed_before/after` | penghitung kumulatif `ECCGETSTATS` **sejak boot** |
| `ecc_corrected_delta` | berapa koreksi ECC terjadi selama pemindaian |

`failed_delta` adalah kenaikan penghitung di sekitar satu pembacaan halaman 0.
Karena penghitungnya **per-boot**, `failed_delta` stabil antar sesi RAM — sehingga
backup yang dibuat di sesi yang sama pasti mencatat nilai yang sama.

---

## 2. Temuan nyata di Clova #2

Dari `mtd1-ecc.bin` milik Clova #2 (117 440 512 B = 896 blok × 131 072 B):

| | Nilai |
| --- | --- |
| `good_ec` (header `UBI#` utuh) | **895** |
| `empty_ec` (terhapus) | 0 |
| blok dengan header EC rusak | **1 — `block=414`, `offset=0x033c0000`** |
| 4 byte pertama di blok itu | `00 00 00 00` |
| `failed_delta` | 4 |

Jadi `good_ec` lulus; yang menjatuhkan uji lama hanyalah `ec_ecc_err=1` pada satu
blok. Bukti mentah: `checkpoints/20261212-installer-ramboot-fix/evidence/clova2-mtd1-block414.txt`.

**Kerusakan ini historis.** Ia terbaca identik di kedua backup Clova #2 yang
berbeda (dibuat berjam-jam terpisah, dengan reboot di antaranya):

```
MTD1_EC_ECC_ERR block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=4
```

---

## 3. Empat bug yang ditemukan karena temuan ini

Keempatnya **hanya di installer**. Firmware tidak disentuh.

### Bug 1 — sesi RAM sehat dilaporkan "RAM Boot Only gagal"

`TestRAMBootReadOnly` menyatukan tiga putusan (RAM Linux hidup? SSH tersambung?
bagaimana ECC `mtd1`?) menjadi satu nilai kembali, dan mengembalikan error keras
begitu `ec_ecc_err > 0`. GUI menampilkannya sebagai *"RAM Boot Only gagal"*
padahal RAM Linux, RNDIS, dan SSH semuanya sudah siap.

**Perbaikan (`4c002fc`):** tiga putusan dipisah. Sesi RAM berdiri sendiri dan
dilaporkan **siap**; temuan ECC menjadi peringatan tersendiri yang menyebut
bloknya; proteksi ECC pindah ke gerbang operasi **tulis**.

### Bug 2 — gerbang ECC tidak menemukan backup yang seharusnya diterima

Perbandingan historis membaca `nand-audit.txt` **langsung** dari folder yang
dipilih operator — padahal folder itu **akar** backup, dan setiap backup masuk ke
subfolder bertanggal. Jadi laporan audit tidak pernah berada di tempat yang
dicari, dan **tidak ada** backup terverifikasi yang bisa membuka temuan — termasuk
backup yang dibuat installer sendiri. Ini yang membuat *Configure Only* gagal.

**Perbaikan (`5c37552`):** `historicalBackupCandidates()` mencari folder yang
dipilih **beserta setiap subfolder** di dalamnya yang memuat `nand-audit.txt`,
nama terbaru lebih dulu. Ditambah `NANDAuditError.Guidance()` supaya penolakan
tidak pernah jadi jalan buntu, dan `writesNAND()` sebagai daftar mode bernama yang
diuji.

### Bug 3 — penulisan konfigurasi membatalkan backup yang sah

Urutan di Clova #2:

| Waktu (WIB) | Kejadian |
| --- | --- |
| 15:52:31 | **Backup Only** selesai — `clova-full-backup-20261212-155231` mencatat 1 blok rusak |
| ~15:56 | **Configure Only** berhasil; gerbang menerima backup itu |
| setelah reboot | **Fresh Install** ditolak: *"pola ECC berbeda dari kondisi perangkat sekarang"* |

Perbandingan ikut menghitung `good_ec` / `empty_ec` / `good_vid` sebagai bagian
dari sidik jari ECC. Menyimpan konfigurasi menggeser angka itu, sementara blok 414
yang rusak secara fisik **tidak tersentuh**. Kerusakannya sama persis; hanya tata
letak sistem berkasnya yang bergeser.

**Perbaikan (`34fd369`):** `damageDifference()` membandingkan **hanya** bukti
kerusakan (`eccBlocks`, `errorLocations` terurut, `failedDelta`).

### Bug 4 — backup unit sendiri ditolak sebagai "milik perangkat lain"

Lihat §6. Ini yang paling halus, dan penyebabnya adalah **dump `mtd0` yang tidak
reproducible**.

---

## 4. Sidik jari kerusakan (`damageDifference`)

Yang dibandingkan:

```go
if previous.eccBlocks == current.eccBlocks &&
   previous.failedDelta == current.failedDelta &&
   slices.Equal(sorted(previous.errorLocations), sorted(current.errorLocations)) {
    return "" // kerusakan sama
}
```

Yang **tidak** dibandingkan: `good_ec`, `empty_ec`, `good_vid`.

| Kasus | Perilaku |
| --- | --- |
| tata letak UBIFS bergeser (menyimpan konfigurasi) | **diizinkan** dengan peringatan |
| blok rusak **baru** yang belum tercatat | **diblokir**, pesan menyebut bloknya |
| blok tercatat yang **kini gagal lebih banyak** | **diblokir**, pesan menyebut perubahan angkanya |
| blok tercatat yang **tidak lagi terdeteksi** | **diblokir** (temuan yang hilang itu mencurigakan) |
| jumlah blok rusak berubah | **diblokir** |
| total kegagalan ECC berubah | **diblokir** |

Perbandingan yang sama dipakai diagnostik RAM Boot dan gerbang operasi tulis
(`proveHistoricalECC`), dan sebuah tes tabel menjalankan keduanya dengan fixture
yang sama.

---

## 5. Validasi backup

Sebuah backup hanya bukti tentang **perangkat ini**, dan harus:

1. **lolos integritas** — `SHA256SUMS.txt` cocok dengan isi folder (10 berkas);
2. **mencatat kerusakan yang sama** — `damageDifference` = "" ;
3. **tertanam ke unit yang benar** — **isi** partisi identitas yang di-pin manifest
   masih dibaca sama oleh perangkat yang sedang diuji. Yang diabaikan hanya
   metadata UBI yang memang bergerak sendiri (lihat §9); isi identitas dan header
   yang rusak tetap dibandingkan.

Semua backup yang ditulis installer menyertakan `nand-audit.txt`, `SHA256SUMS.txt`,
dump `mtd0..mtd3` (ECC + RAW+OOB), `mtd1-system-backup.tar.gz`, dan
`user-config-checkpoint.tar.gz`. `metadata.json` ditulis **setelah** manifest dan
**tidak** ikut dilindungi — ia hanya keterangan.

---

## 6. Penanda identitas: kenapa `mtd2`, bukan `mtd0`

### 6.1 Bukti dari dua backup Clova #2

Kedua backup ada di PC Windows
(`D:\ESP-PROJECTS\Clova-Speaker\Clova-Xiaozhi-v1.1-Windows-x64\backups\`), dan
**keduanya lolos verifikasi SHA256 100 %** (diperiksa dengan `certutil` di PC itu).
Namun hash-hashnya:

| Berkas | `…-155231` (Backup Only) | `…-162605` (setelah Configure Only + reboot) | |
| --- | --- | --- | --- |
| `mtd0-ecc.bin` | `9c0d1e2f…` | `3a4b5c6d…` | **BEDA** |
| `mtd1-ecc.bin` | `40776f86…` | `4eed529d…` | beda (UBIFS bergeser — normal) |
| `mtd2-ecc.bin` | `5e6f7a8b…` | `5e6f7a8b…` | **SAMA** |
| `mtd3-ecc.bin` | `b51f878a…` | `3a705699…` | **BEDA** |
| `MTD0 … ecc_failed=` | 0 | **64** | |
| `MTD1_EC_ECC_ERR` | blok 414, `failed_delta=4` | blok 414, `failed_delta=4` | **SAMA** |

Jadi yang membedakan bukan kerusakannya, melainkan hash `mtd0`.

### 6.2 Perbedaan `mtd0` itu artefak pembacaan

Diff byte-per-byte `mtd0-ecc.bin` kedua backup (20 971 520 B, 160 blok):

```
blok 0-23   (0x000000-0x300000)  SAMA
blok 24-25  (0x300000-0x340000)  BEDA   ← 64 halaman, tepat 64 = ecc_failed
blok 26-159 (0x340000-akhir)     SAMA
```

Halaman pertama yang berbeda (halaman 1568, blok 24):

```
baru (162605): ff ff ff ff ff ff ff ff ...                     (0xFF)
lama (155231): 66 a6 13 00 42 6f 61 72 64 5f 69 64 3d 33 00 ... ("Board_id=3")
```

Dump lama membacanya bersih dengan isi nyata — area **environment U-Boot**:
`Board_id=3`, `EnableSelinux=enforcing`, `PCB_id=0`, `active_slot=_a`,
`aml_dt=axg_s420_v03`, `baudrate=115200`, `boot_part=boot`, `bootargs=…`,
`bootcmd=run storeboot`, `bootdelay=1`. Dump baru membaca 64 halaman yang sama
sebagai `0xFF` dengan `ecc_failed=64`.

`mtd0` adalah partisi `_ro` yang **tidak pernah ditulis installer**, dan
`badblocks=0` di kedua pembacaan. Jadi isi flash-nya tidak berubah: **satu
pembacaan NAND tidak selalu dapat direproduksi**. `cmd_dump_ecc` memang menulis
`0xFF` ketika pembacaan halaman gagal.

### 6.3 Kenapa `mtd2` (`nv_ro`) yang benar

| Sifat yang dibutuhkan | `mtd2` (`nv_ro`) | `mtd0` (`bootloader_boot_ro`) |
| --- | --- | --- |
| stabil antar sesi di satu unit | **ya** — `5e6f7a8b…` di kedua backup | **tidak** — `9c0d1e2f…` vs `3a4b5c6d…` |
| membedakan unit | **ya** — Clova #1 `1a2b3c4d…` vs Clova #2 `5e6f7a8b…` | tidak: kode bootloader sama di semua unit model ini |
| tidak pernah ditulis installer | ya | ya |
| ukuran | 1 MiB (8 blok) | 20 MiB (160 blok) |

> **Koreksi v1.2.1.** Baris pertama tabel ini tidak sepenuhnya benar: *isi* `mtd2`
> stabil, tetapi **hash mentahnya tidak** — UBI menulis ulang penghitung erase di
> header EC-nya. Lihat §9.

`mtd2` memuat identitas unit yang sebenarnya:

```
Clova #2: dev_serial_num=20000002  dev_ruid=DUMMY-RUID-CLOVA2  dev_model_name=NL-S300KRL
Clova #1: dev_serial_num=10000001  dev_ruid=DUMMY-RUID-CLOVA1  dev_model_name=NL-S300KRL
```

Perbandingan `mtd0` Clova #1 vs Clova #2 juga memperkuat ini: tanpa blok 24–25,
`mtd0` mereka tetap berbeda (`77a31c51…` vs `bd02c57e…`), dan blok yang berbeda
(0, 2, 4, 6, 8, 10, 12, 14, 20, 24, 25, 26, 40, 41, 65–68, 73–76) juga terbaca
marginal — bukan penanda unit.

### 6.4 Yang diterapkan

- `deviceIdentityPins` memakai **`mtd2-ecc.bin` ↔ `/dev/mtd2ro`** sebagai penanda
  utama; `mtd0` hanya cadangan untuk backup lama yang belum memuat pin `mtd2`.
- `deviceIdentityReadAttempts = 3` — pembacaan diulang sebelum menyatakan
  "perangkat lain", karena satu pembacaan tidak selalu reproducible.
- Penolakan menyebut digest yang **benar-benar terbaca** (16 karakter pertama),
  bukan sekadar menuduh.
- Sejak v1.2.1, perbandingannya memakai **isi identitas** (`ubiIdentityDigest`,
  §9), bukan hash mentah seluruh partisi.

Proteksi ECC **tidak dilonggarkan**: manifest tetap harus lolos SHA256, kerusakan
tetap dibandingkan blok per blok, backup tanpa dump identitas tetap ditolak.

---

## 7. Cara membaca laporan audit di lapangan

1. **Cari `MTD1_EC_ECC_ERR`.** Tidak ada baris itu = tidak ada blok dengan header
   EC rusak.
2. **Baca bloknya.** `block=`, `offset=`, dan `failed_delta=` menyebut persis di
   mana dan seberapa sering.
3. **Abaikan pergeseran `good_ec`/`empty_ec`.** Itu UBIFS, bukan kerusakan.
4. **Bila ada temuan dan operasi tulis diblokir**, dialog akan menyebut folder
   yang diperiksa dan dua cara menyediakan pembanding:
   - isi **Folder Backup / Restore** dengan folder berisi backup lengkap
     terverifikasi (`nand-audit.txt` + `SHA256SUMS.txt`), lalu ulangi; atau
   - jalankan **Backup Only** sekali ke folder itu.
5. **Bila backup ditolak sebagai "milik perangkat lain"**, pesannya menyebut dump
   partisi identitas dan digest yang terbaca. Bandingkan dengan
   `mtd2-ecc.bin` di manifest backup itu.

---

## 8. Bukti tersimpan

| Berkas | Isi |
| --- | --- |
| `checkpoints/20261212-installer-ramboot-fix/evidence/bug4-identity-pin.txt` | seluruh rantai bukti §6 |
| `checkpoints/20261212-installer-ramboot-fix/evidence/clova2-mtd1-block414.txt` | temuan blok 414 mentah |
| `checkpoints/20261212-installer-ramboot-fix/evidence/clova-full-backup-20261212-155231-nand-audit.txt` | audit backup pertama |
| `checkpoints/20261212-installer-ramboot-fix/evidence/clova-full-backup-20261212-162605-nand-audit.txt` | audit backup kedua |
| `checkpoints/20261212-installer-ramboot-fix/evidence/clova-full-backup-20261212-162605-SHA256SUMS.txt` | manifest backup kedua |

Tidak ada penulisan NAND yang dilakukan untuk mengumpulkan bukti ini — semua
dibaca dari backup yang sudah ada, lewat SSH read-only ke PC Windows.

---

## 9. Koreksi v1.2.1 — penghitung erase UBI menggeser hash `mtd2`

§6 memilih `mtd2` karena hash-nya stabil, dan pada v1.1 memang begitu: dua backup
Clova #2 berbeda hash `mtd2`-nya identik. **Itu kebetulan.** Pada 15 Desember 2026
dua backup lengkap Clova #2 (`…-20261210-121204` dan `…-20261215-120052`) sama-sama
lolos verifikasi SHA256 100 %, tetapi hash `mtd2`-nya **berbeda**:

| | `…-20261210-121204` | `…-20261215-120052` |
| --- | --- | --- |
| `mtd2-ecc.bin` (SHA256 mentah) | `cf25ae35c088435b…` | `092e97fc3c06e090…` |
| digest ternormalisasi (`ubiIdentityDigest`) | **`2fca915e65668fe1…`** | **`2fca915e65668fe1…`** |
| CRC header EC yang tersimpan | `0x707595f5` | `0x4fbeeb60` |
| penghitung erase | 1 | 2 |

Seluruh 1 MiB dump itu berbeda **tepat 5 byte**: penghitung erase 8 byte di
`0x08`–`0x0f` (naik 1 → 2) dan CRC header di `0x3c`–`0x3f` yang mencakupnya.
Semua byte dari `0x40` ke atas **identik**. Penyebabnya sah: UBI menghapus dan
menulis ulang blok EC ketika ia menyentuh volume `nv_ro`, dan setiap penulisan
menaikkan penghitung erase. Isi identitas unit (`dev_serial_num`, `dev_ruid`,
`hobot_id`) tidak tersentuh.

Akibatnya gerbang ECC **menolak backup milik unit itu sendiri** — persis gejalanya:
*"backup … milik perangkat lain"*.

### 9.1 Yang diabaikan, dan hanya itu

`ubiIdentityDigest` menyalin dump, lalu untuk setiap blok:

1. header hanya disentuh bila **terbukti** header EC UBI asli — magic `UBI#`
   (`0x00`–`0x03`), versi `1` (`0x04`), dan CRC32 UBI atas 60 byte pertama
   (`0x00`–`0x3b`) cocok dengan nilai tersimpan di `0x3c`–`0x3f`;
2. hanya bila ketiganya benar: penghitung erase (`0x08`–`0x0f`) dan CRC header
   (`0x3c`–`0x3f`) dinolkan.

CRC32 UBI adalah CRC32 standar **tanpa inversi akhir**, jadi ia komplemen dari
`hash/crc32` IEEE — diverifikasi terhadap dump nyata: nilai tersimpan
`0x707595f5` = `^0x8f8a6a0a`.

Semua byte lain, termasuk header yang gagal validasi, ikut di-hash. Header asing
atau rusak karena itu **tetap** terbaca sebagai perbedaan dan tidak pernah lolos
sebagai "sekadar metadata".

### 9.2 Yang tidak berubah

- **Berkas backup tetap dipatok SHA256 penuh** lewat `SHA256SUMS.txt`. Normalisasi
  hanya dipakai untuk menjawab "apakah dump yang sudah dipatok itu milik unit
  ini?", bukan untuk menerima berkas yang berubah.
- **Gerbang ECC NAND tidak disentuh.** `damageDifference`, `ec_ecc_err`,
  `failed_delta`, `badblocks`, dan penolakan blok baru semuanya tetap seperti §4.
- Penolakan tetap menyebut digest yang benar-benar terbaca.

### 9.3 Regresi yang diuji

| Kasus | Hasil |
| --- | --- |
| satu unit, penghitung erase bergerak (1 → 2) | **lolos** |
| unit lain, header-nya sama-sama valid | **ditolak** ("perangkat lain") |
| backup yang header identitasnya gagal CRC sendiri | **ditolak** |
| temuan ECC baru / blok tercatat gagal lebih banyak | **diblokir** |

Tes memakai dump UBI sungguhan (satu blok dengan header EC valid + muatan
identitas + sisa terhapus), dan satu dump `mtd2` nyata dari Clova #2 membuktikan
kedua backup itu menormalisasi ke digest yang sama sementara satu byte isi yang
diubah tetap memisahkannya.

### 9.4 Ongkosnya

Pembacaan identitas kini **mengalirkan seluruh partisi** (1 MiB, sampai 3 kali
percobaan) alih-alih menghitung `sha256sum` di perangkat dan mengirim 64 byte,
karena normalisasi berjalan di sisi installer. Ini terjadi sekali per kandidat
backup saat gerbang ECC dijalankan.
