# Catatan ECC NAND, Sidik Jari Kerusakan, dan Validasi Backup — v1.1

Dokumen ini mengumpulkan **seluruh temuan dan perbaikan** seputar ECC NAND pada
siklus v1.1: cara membaca laporan audit, apa arti setiap angka, temuan nyata di
Clova #2, empat bug yang ditemukan karenanya, dan bagaimana backup divalidasi.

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
3. **tertanam ke unit yang benar** — dump partisi identitas di manifest masih
   dibaca sama oleh perangkat yang sedang diuji.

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
| `mtd0-ecc.bin` | `202a7176…` | `b6759186…` | **BEDA** |
| `mtd1-ecc.bin` | `40776f86…` | `4eed529d…` | beda (UBIFS bergeser — normal) |
| `mtd2-ecc.bin` | `092e97fc…` | `092e97fc…` | **SAMA** |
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
| stabil antar sesi di satu unit | **ya** — `092e97fc…` di kedua backup | **tidak** — `202a7176…` vs `b6759186…` |
| membedakan unit | **ya** — Clova #1 `cd1d6979…` vs Clova #2 `092e97fc…` | tidak: kode bootloader sama di semua unit model ini |
| tidak pernah ditulis installer | ya | ya |
| ukuran | 1 MiB (8 blok) | 20 MiB (160 blok) |

`mtd2` memuat identitas unit yang sebenarnya:

```
Clova #2: dev_serial_num=61533322  dev_ruid=35jhojpWwB7mBb623P7qkfrAk2QqrSKzgntagntagn  dev_model_name=NL-S300KRL
Clova #1: dev_serial_num=61207986  dev_ruid=35jhgq2HmDxgDyPHwxFha7DVo6fU1m2Qnuahnuahnu  dev_model_name=NL-S300KRL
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
