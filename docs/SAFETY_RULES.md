# Aturan Keselamatan — v1.1

Aturan di dokumen ini **tidak boleh dilanggar**. Setiap aturan disertai tempat ia
ditegakkan, supaya bisa diperiksa dan diuji — bukan sekadar niat baik.

Peta besar: [`ARCHITECTURE.md`](ARCHITECTURE.md) ·
Installer: [`INSTALLER_ARCHITECTURE.md`](INSTALLER_ARCHITECTURE.md) ·
Firmware: [`FIRMWARE_ARCHITECTURE.md`](FIRMWARE_ARCHITECTURE.md)

---

## 1. Partisi NAND yang tidak pernah ditulis

> **`mtd0` (`bootloader_boot_ro`), `mtd2` (`nv_ro`), dan `mtd3` (`bkupgrade_ro`)
> tidak pernah ditulis oleh kode apa pun di repo ini. Hanya `mtd1` (`system`)
> yang boleh ditulis.**

**Ditegakkan di:**

- `sshflash.ParseAndValidateMTD()` menolak berjalan bila tabel `/proc/mtd` tidak
  persis sama dengan yang diharapkan (`mtd0=bootloader_boot_ro 01400000`,
  `mtd1=system 07000000`, `mtd2=nv_ro 00100000`, `mtd3=bkupgrade_ro 07b00000`).
  Perangkat lain, atau tabel yang bergeser, dibatalkan **sebelum** apa pun
  ditulis.
- Seluruh operasi tulis hanya membuka `/dev/ubi0_0` (UBIFS di `mtd1`) lewat
  `mount /mnt/sys`.
- Tidak ada perintah `flash_erase`, `nandwrite`, atau `ubiattach -m 0/2/3` di
  mana pun.

**Konsekuensi:** bootloader dan identitas unit tidak bisa rusak karena kesalahan
installer, dan `Restore Original` tidak perlu menyentuhnya.

---

## 2. Guard backup wajib sebelum menulis firmware

> **Fresh Install dan Update Firmware tidak boleh mulai menulis sebelum ada
> backup/checkpoint yang terverifikasi SHA256 di disk PC.**

**Ditegakkan di:** `sshflash.VerifyBackupReceipt()`, dipanggil di awal
`FreshInstall()` dan `UpdateFirmware()`.

Ia menolak lanjut bila receipt belum terverifikasi, bila `SHA256SUMS.txt` tidak
lagi cocok, bila `mtd1-system-backup.tar.gz` tidak tercantum di manifest, atau
(untuk Update) bila checkpoint konfigurasi tidak ada.

**Tambahan:** `FindExistingVerifiedOriginalBackup()` membuat Fresh Install
**memakai ulang** backup original yang sudah ada alih-alih menimpanya. Backup asli
sebuah perangkat tidak boleh hilang karena operasi berikutnya.

---

## 3. Gerbang ECC NAND: hanya temuan baru yang memblokir

> **Operasi tulis diblokir bila temuan ECC baru atau belum terbukti. Temuan yang
> terbukti historis (cocok dengan backup terverifikasi SHA256) hanya diberi
> peringatan.**

**Ditegakkan di:** `sshflash.CheckNANDWriteHealth()` → `proveHistoricalECC()`.

Keputusan ini diambil pemilik perangkat: menolak selamanya akan membuat perangkat
dengan satu blok EC rusak menjadi tidak bisa diperbarui. Yang **tidak** dilonggarkan:

- manifest tetap harus lolos SHA256;
- kerusakan tetap dibandingkan blok per blok (`damageDifference`);
- backup dari unit lain tetap ditolak (penanda `mtd2`);
- backup tanpa dump identitas tetap ditolak;
- blok rusak baru, blok yang gagal lebih banyak, dan blok yang hilang dari catatan
  tetap memblokir.

**`Backup Only` dan `Test RAM Boot Only` sengaja di luar gerbang** — keduanya yang
menghasilkan pembanding. Kalau ikut digerbang, perangkat dengan temuan historis
akan terkunci permanen tanpa cara menyediakan pembanding.

---

## 4. Uji read-only menulis nol byte

> **`Test RAM Boot Only` tidak menulis satu byte pun ke NAND.**

**Ditegakkan di:** `sshflash.TestRAMBootReadOnly()` hanya menjalankan `audit`,
`dump-ecc`, dan pembacaan `/proc/mtd` / device tree. Tidak ada `mount`, tidak ada
`ubiattach`, tidak ada penulisan. Alat NAND yang di-embed adalah binary `O_RDONLY`
dan hidup di `/tmp` (tmpfs).

---

## 5. Verifikasi sebelum menulis atau memulihkan

> **Tidak ada penulisan firmware yang dimulai dari berkas yang belum diverifikasi
> hash-nya.**

**Ditegakkan di:**

- `VerifySHA256SumsFile(firmware/)` sebelum RAM boot;
- `RestoreOriginalFirmware()` memverifikasi `SHA256SUMS.txt` folder backup dan
  keberadaan `mtd1-system-backup.tar.gz` sebelum menyentuh `mtd1`;
- `VerifyBackupReceipt()` untuk Fresh Install dan Update.

`metadata.json` **tidak** ikut dilindungi integritas (hanya 10 berkas di manifest)
dan karena itu tidak pernah dipakai untuk mengambil keputusan keamanan.

---

## 6. Rootfs publik bebas kredensial

> **Image yang dibagikan tidak boleh memuat data pribadi atau kredensial apa pun.**

**Ditegakkan di:** `build_public_rootfs.py` membuang Wi-Fi, aktivasi Xiaozhi,
kunci SSH, pairing Bluetooth, dan identitas perangkat saat build. Audit rilis juga
memeriksa tidak ada berkas pribadi yang lolos.

---

## 7. SSH maintenance nonaktif secara default

> **SSH tidak menyala kecuali pengguna secara eksplisit mengaktifkannya dengan
> public key miliknya sendiri.**

**Ditegakkan di:** `S55dropbear` hanya berjalan bila diaktifkan; `CLOVA_SSH_DEFAULT`
di `/etc/clova-release` adalah `disabled`; klien/installer hanya menulis
`enable_ssh` + `ssh_allowed_ips` saat diminta.

---

## 8. Kata pemicu harus model yang benar-benar ada

> **Nama kata pemicu yang modelnya tidak dikirim tidak pernah ditulis dan tidak
> pernah dimuat.**

**Ditegakkan di:** `NormalizeWakeWord()` (installer) dan `effectiveWakeWord()`
(portal) hanya menerima nama yang modelnya ada di perangkat; klien jatuh kembali
ke Alexa dan mencatat alasannya bila berkas menunjuk model yang hilang.

---

## 9. Versi hanya boleh dilaporkan dari satu sumber

> **Perangkat melaporkan versinya dari `/etc/clova-release`, bukan dari string
> yang dikompilasi.**

**Ditegakkan di:** klien membaca `CLOVA_VERSION` dari `/etc/clova-release`
(cadangan di dalam binary bila berkas hilang); installer mengambil nama & versi
dari `internal/edition`. Audit rilis memeriksa `CLOVA_VERSION` = `1.1.0`.

**Konsekuensi praktis:** setiap deploy inkremental **wajib** ikut memasang
`/etc/clova-release`, bukan hanya binary-nya.

---

## 10. Preset EQ Bluetooth terkunci

> **Preset EQ mode Bluetooth Speaker tidak boleh berubah tanpa keputusan eksplisit.**

**Ditegakkan di:** `/opt/bt/etc/alsa-bt.conf` (LADSPA `clova_bt_eq.so`), dan audit
rilis memeriksa nilai `9.5` ada di berkas itu.

---

## 11. Reproducibility artefak

> **Rootfs dan installer harus byte-reproducible dari commit yang sama.**

**Ditegakkan di:** gzip rootfs ditulis `mtime=0` tanpa nama tertanam; installer
dibangun `-trimpath -buildvcs=false`; zip memakai recipe deterministik (lihat
[`ARCHITECTURE.md`](ARCHITECTURE.md) §7). Dibuktikan dengan membangun ulang dari
clone bersih tag yang sama.

---

## 12. Audit paket sebagai gerbang rilis

> **Paket tidak boleh disebut "rilis" sebelum `audit_release_package.py` lulus
> 39/39 pada folder dan zip.**

**Ditegakkan di:** `windows-installer/scripts/audit_release_package.py`, yang
mem-pin hash installer dan menurunkan setiap klaim release note dari byte paket.
`exit 1` bila ada satu pun yang tidak cocok.

---

## 13. Aturan operasional saat mengaudit

> **Saat mengaudit perangkat, jangan menulis NAND dan jangan membuat backup baru
> hanya untuk melengkapi laporan.**

Alasan: setiap penulisan menggeser tata letak UBIFS dan (bila ada temuan ECC)
mengubah keadaan yang sedang diperiksa — sehingga bukti yang dikumpulkan justru
merusak keadaan yang mau dibuktikan. Audit memakai **bukti yang sudah ada**
(backup yang sudah dibuat, dump yang sudah ditarik).

Bukti Clova #2 diambil dari PC Windows lewat SSH **read-only**; tidak ada penulisan
NAND selama audit.

---

## 14. Larangan yang berlaku untuk agen & skrip

- **Jangan** `git push --force` ke `main`/`master` tanpa persetujuan eksplisit.
- **Jangan** commit database, CSV/JSON transaksi, token perangkat, atau sertifikat
  ke dalam git (lihat `.gitignore` dan `AGENTS.md`).
- **Jangan** menyalurkan skrip dari internet langsung ke shell (`curl … | bash`).
- **Jangan** memodifikasi berkas otentikasi sistem.
- **Jangan** menyentuh perangkat fisik (flash ulang, reboot, tulis NAND) tanpa izin
  pemilik. Clova #1 dan Clova #2 adalah perangkat pemilik.
- **Jangan** memindahkan tag firmware beku `v1.1-clova1-final-20261212`.

---

## 15. Ringkasan invariant yang diuji

| Invariant | Diuji oleh |
| --- | --- |
| daftar mode yang digerbang tidak bergeser | tes daftar mode di `internal/orchestrator` |
| perbandingan kerusakan mengabaikan UBIFS | `nand_audit_test.go` (uji pergeseran tata letak) |
| RAM Boot dan gerbang tulis memakai satu perbandingan | tes tabel fixture yang sama |
| backup unit lain tetap ditolak | `TestECCGateRefusesABackupFromAnotherDeviceByItsIdentityPartition` |
| backup satu unit dengan dump `mtd0` berbeda tetap diterima | `TestECCGateAcceptsTwoBackupsOfOneDeviceWhoseBootloaderDumpsDiffer` |
| backup tanpa dump identitas ditolak | `TestECCGateBlocksABackupWithNoDeviceIdentityDump` |
| pembacaan identitas marginal diulang | `TestECCGateRetriesAMarginalIdentityRead`, `…AFixedNumberOfTimes` |
| build lama tidak bisa lolos audit | pemeriksaan hash installer di `audit_release_package.py` |
