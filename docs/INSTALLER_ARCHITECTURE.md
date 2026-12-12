# Blueprint Arsitektur Windows Installer — v1.1

Dokumen ini menjelaskan installer **sebagaimana implementasinya sekarang**, bukan
sebagaimana rencananya. Setiap klaim di sini bisa ditelusuri ke berkas di
`windows-installer/`.

Peta besar ada di [`ARCHITECTURE.md`](ARCHITECTURE.md); aturan keselamatan di
[`SAFETY_RULES.md`](SAFETY_RULES.md); riwayat temuan ECC di
[`ECC-NAND-NOTES.md`](ECC-NAND-NOTES.md).

---

## 1. Bentuk & ketergantungan

- Satu binary native Windows 10/11 64-bit: `ClovaXiaozhiInstaller.exe`
  (PE32+ GUI, `-H=windowsgui -s -w`, `CGO_ENABLED=0`).
- **Nol** ketergantungan runtime: tanpa Python, WSL, Linux, `libusb-1.0.dll`,
  atau `ssh.exe`. SSH diimplementasikan sendiri dengan `golang.org/x/crypto/ssh`;
  USB lewat `winusb.dll` + `setupapi.dll`; jaringan lewat Win32 API.
- Dijalankan **sebagai Administrator** (manifest UAC). Hanya GUI Windows yang
  tersedia di paket rilis; `cmd/installer` juga bisa dipanggil tanpa argumen GUI.

---

## 2. Paket internal

| Paket | Tanggung jawab |
| --- | --- |
| `internal/edition` | satu-satunya sumber nama & versi produk (`Version = "1.1"`) |
| `internal/usb` | deteksi Clova (U-Boot `1B8E:C003`, RAM Linux RNDIS, ADB), `WinUsb_*` dengan `OVERLAPPED` |
| `internal/ramboot` | protokol upload U-Boot Amlogic AXG: `Identify`, `WriteLargeMem`, trampoline arm64, patch DTB |
| `internal/netcfg` | deteksi adapter RNDIS Clova, set IP `192.168.77.2/30`, tes `192.168.77.1:22` |
| `internal/sshflash` | klien SSH + **seluruh logika NAND**: verifikasi HW, backup, flash, audit ECC |
| `internal/orchestrator` | urutan langkah seluruh mode, validasi opsi, `writesNAND` |
| `internal/gui` | Win32 native: kontrol, log langsung, progress, dialog, panel LAN |
| `internal/landiscover` | deteksi Clova di LAN + status/aktivasi Tenclass (panel opsional) |

---

## 3. Enam mode operasi

`orchestrator.OperationMode`:

| Mode | Menulis `mtd1`? | Guard wajib | Yang dilakukan |
| --- | --- | --- | --- |
| `ModeFreshInstall` | **ya** | backup original SHA256 (wajib) | tulis rootfs penuh + konfigurasi baru |
| `ModeUpdateKeepConfig` | **ya** | checkpoint firmware **+** konfigurasi | tulis rootfs, pertahankan konfigurasi pengguna |
| `ModeConfigureOnly` | **ya** | — | tulis konfigurasi ke `/mnt/sys` tanpa reflash |
| `ModeRestoreBackup` | **ya** | folder backup terverifikasi | kembalikan `mtd1` dari `mtd1-system-backup.tar.gz` |
| `ModeBackupOnly` | **tidak** | — | backup lengkap 10 berkas |
| `ModeTestRAMBootOnly` | **tidak** | — | uji RAM/USB/SSH + audit NAND read-only |

Daftar mode yang digerbang adalah **fungsi bernama**, bukan kondisi tersebar:

```go
func writesNAND(mode OperationMode) bool {
    switch mode {
    case ModeFreshInstall, ModeUpdateKeepConfig, ModeConfigureOnly, ModeRestoreBackup:
        return true
    }
    return false
}
```

`Backup Only` dan `Test RAM Boot Only` **sengaja di luar gerbang**: keduanya yang
menghasilkan bukti (`nand-audit.txt`) yang membuka gerbang untuk operasi tulis.
Kalau keduanya ikut digerbang, perangkat dengan temuan ECC historis akan
terkunci permanen tanpa cara menyediakan pembanding. Ada tes tersendiri yang
menjaga daftar ini tidak bergeser diam-diam.

---

## 4. Pipeline `orchestrator.Run()`

```text
 1. findRootfs(firmware/)             ← pola clova-xiaozhi-*-rootfs.tar.gz
 2. ValidateJobOptions()              ← SSID wajib untuk Fresh Install, dll.
 3. VerifySHA256SumsFile(firmware/)   ← integritas paket
 4. FindExistingVerifiedOriginalBackup()  ← Fresh Install: pakai ulang, JANGAN timpa
 5. CheckDiskSpaceFunc()              ← sebelum RAM boot, bukan sesudah
 6. Preload dtb/kernel/initrd ke RAM PC   ← supaya jendela U-Boot 3 detik tidak terbuang
 7. waitAndCatchUBoot()               ← polling 150 ms sampai 120 detik
 8. ramboot.BootRAMLinuxIdentifiedLogged()   ← unggah DTB+Kernel+Initrd, luncurkan
 9. netcfg.ConfigureWindowsRNDIS()    ← 192.168.77.2/30
10. sshflash.Connect(192.168.77.1:22)
11. TestRAMBootOnly? → TestRAMBootReadOnly() → selesai (0 byte ditulis)
12. VerifyHardware()                  ← compatible AXG + /proc/mtd eksak
13. writesNAND(mode)? → CheckNANDWriteHealth()   ← GERBANG ECC
14. operasi sesuai mode
```

Catatan desain penting:

- **Preload sebelum menyentuh USB.** DTB, kernel, dan initrd dibaca ke memori PC
  *sebelum* kabel dicolok, karena U-Boot Clova hanya membuka mode burn ~2–3 detik.
  I/O disk saat jendela itu terbuka akan melewatkannya.
- **Deteksi sesi yang sudah aktif.** Kalau `192.168.77.1:22` sudah bisa dijangkau,
  installer **tidak** mengulang RAM boot — ia langsung melanjutkan. Ini yang
  membuat `Test RAM Boot Only` bisa dijalankan berulang tanpa colok-cabut.
- **Gerbang ECC hanya membungkus mode tulis.** Lihat §6.

---

## 5. Backup: apa yang ditulis, apa yang menjaganya

### 5.1 Dua jenis backup

| Jenis | Dipicu oleh | Isi | Folder |
| --- | --- | --- | --- |
| **Full backup** | `ModeBackupOnly`, dan backup original Fresh Install | `mtd0..mtd3-ecc.bin`, `mtd0..mtd3-raw-oob.bin`, `mtd1-system-backup.tar.gz`, `user-config-checkpoint.tar.gz`, `nand-audit.txt`, `SHA256SUMS.txt`, `metadata.json` (10 berkas di manifest) | `root/clova-full-backup-<stamp>/` |
| **Checkpoint** | `ModeUpdateKeepConfig` | `mtd1-system-backup.tar.gz`, `user-config-checkpoint.tar.gz`, manifest | `root/clova-checkpoint-<stamp>/` |

`BackupDir` adalah **akar** backup. Backup selalu masuk ke subfolder bertanggal —
ini penting untuk memahami gerbang ECC (§6.3).

### 5.2 Guard wajib

`VerifyBackupReceipt()` dipanggil di awal `FreshInstall` dan `UpdateFirmware`. Ia
menolak lanjut bila:

- receipt belum terverifikasi, atau
- `SHA256SUMS.txt` tidak lagi cocok dengan isi folder, atau
- `mtd1-system-backup.tar.gz` tidak tercantum di manifest, atau
- (untuk Update) checkpoint konfigurasi tidak ada.

`FindExistingVerifiedOriginalBackup()` membuat Fresh Install **memakai ulang**
backup original yang sudah ada alih-alih menimpanya — backup asli perangkat tidak
boleh hilang karena operasi berikutnya.

`metadata.json` ditulis **setelah** `SHA256SUMS.txt` dan **tidak** ikut
dilindungi integritas (hanya 10 berkas yang masuk manifest). Ia hanya keterangan,
bukan bukti — jangan pernah memakainya untuk mengambil keputusan keamanan.

---

## 6. Gerbang ECC NAND (`internal/sshflash/nand_audit.go`)

Ini bagian yang paling sering salah dipahami, jadi dijelaskan panjang.

### 6.1 Tiga putusan yang dipisah

`TestRAMBootReadOnly` dulu menggabungkan tiga hal menjadi satu nilai kembali —
RAM Linux hidup?, SSH tersambung?, dan bagaimana ECC `mtd1`? — lalu mengembalikan
error begitu `ec_ecc_err > 0`. GUI menampilkannya sebagai *"RAM Boot Only gagal"*
padahal ketiga hal pertama sudah lulus. Sekarang ketiganya terpisah:

1. **Sesi RAM** (RAM Linux + RNDIS + SSH + hardware AXG) berdiri sendiri dan
   dilaporkan **siap** walaupun ada temuan ECC.
2. **Temuan ECC** dilaporkan sebagai peringatan tersendiri, menyebut bloknya.
3. **Proteksi ECC** pindah ke tempat yang benar: gerbang operasi **tulis**.

### 6.2 Anatomi audit

`scanNANDReadOnly()` menjalankan `/tmp/clova-nand-tool audit` di RAM Clova dan
mengurai dua baris:

```
MTD1_UBI_SCAN good_ec=895 good_vid=697 empty_ec=0 ec_ecc_err=1 ecc_failed_before=8 ecc_failed_after=12 ecc_corrected_delta=0
MTD1_EC_ECC_ERR block=414 offset=0x033c0000 r=2048 errno=0 failed_delta=4
```

- `good_ec` / `empty_ec` / `good_vid` = **tata letak UBIFS**, bukan kesehatan
  flash. Setiap penulisan ke `/mnt/sys` menggeser angka ini. **Tidak pernah**
  dipakai untuk menilai kerusakan.
- `ec_ecc_err` + `MTD1_EC_ECC_ERR` = **bukti kerusakan fisik**: berapa blok yang
  header EC-nya gagal dibaca, dan blok mana saja.
- `failed_delta` = kenaikan penghitung `ECCGETSTATS` di sekitar satu pembacaan
  halaman 0. Penghitungnya **per-boot**, jadi ia stabil antar sesi RAM dan
  backup yang dibuat di sesi yang sama pasti cocok.

### 6.3 Sidik jari kerusakan (`damageDifference`)

Yang dibandingkan **hanya** bukti kerusakan:

- `eccBlocks` — jumlah blok dengan header EC rusak;
- `errorLocations` (diurutkan) — `block`, `offset`, `r`, `errno`, `failed_delta`
  tiap blok;
- `failedDelta` — total kegagalan.

Yang **tidak** dibandingkan: `good_ec`, `empty_ec`, `good_vid`. Alasannya ada di
[`ECC-NAND-NOTES.md`](ECC-NAND-NOTES.md) §4: menyimpan konfigurasi memang
menggeser tata letak UBIFS, dan itu bukan kerusakan.

### 6.4 Mencari backup pembanding (`historicalBackupCandidates`)

Folder yang dipilih operator adalah **akar** backup, sedangkan `nand-audit.txt`
ada di dalam subfolder bertanggal. Kandidat karena itu adalah:

1. folder yang dipilih itu sendiri (kalau operator menunjuk folder backup
   langsung), lalu
2. setiap subfolder di dalamnya yang memuat `nand-audit.txt`, **nama terbaru
   lebih dulu** (nama folder = stempel waktu, jadi urutan menurun = terbaru dulu).

### 6.5 Menambatkan backup ke unit yang benar (`deviceIdentityPins`)

Sebuah backup hanya bukti tentang **perangkat ini**. Manifestnya harus memuat
dump partisi identitas yang masih dibaca sama oleh unit yang sedang diuji:

```go
var deviceIdentityPins = []struct{ file, dev string }{
    {"mtd2-ecc.bin", "/dev/mtd2ro"},   // utama
    {"mtd0-ecc.bin", "/dev/mtd0ro"},   // cadangan, untuk backup lama
}
```

- **`mtd2` (`nv_ro`)** memuat identitas unit (`dev_serial_num`, `dev_ruid`,
  `hobot_id`). Stabil antar sesi, membedakan unit, tidak pernah ditulis installer.
- **`mtd0`** hanya cadangan. Dump-nya **tidak reproducible** (area environment
  U-Boot terbaca marginal), jadi dua backup dari satu perangkat bisa mencatat
  hash `mtd0` berbeda. Ini akar bug keempat — lihat `ECC-NAND-NOTES.md` §6.
- Pembacaan partisi identitas **diulang sampai `deviceIdentityReadAttempts = 3`
  kali** sebelum menyatakan "perangkat lain", karena satu pembacaan NAND tidak
  selalu reproducible. Ketidakcocokan yang bertahan adalah perbedaan unit yang
  nyata.
- Pesan penolakan menyebut digest yang **benar-benar terbaca**, bukan sekadar
  menuduh.

### 6.6 Satu perbandingan untuk semua mode (`proveHistoricalECC`)

Diagnostik RAM Boot dan gerbang operasi tulis memanggil **fungsi yang sama**,
sehingga keduanya tidak bisa memberi putusan berbeda. Sebuah tes tabel
menjalankan keduanya dengan fixture yang sama untuk menjaga hal itu.

### 6.7 Ringkasan keputusan

| Kondisi | Putusan |
| --- | --- |
| Scan bersih | tulis diizinkan |
| Temuan ECC, **tanpa** folder pembanding | **diblokir** + panduan dua langkah |
| Temuan ECC, backup cocok (kerusakan sama + identitas cocok) | **diizinkan** dengan peringatan keras |
| Blok rusak **baru** / blok tercatat hilang | **diblokir**, pesan menyebut bloknya |
| Blok tercatat **gagal lebih banyak** | **diblokir**, pesan menyebut perubahan angka |
| Backup milik unit lain | **diblokir**, pesan menyebut digest `mtd2` yang terbaca |
| Backup tanpa dump identitas | **diblokir** |
| Manifest tidak lolos SHA256 | **diblokir** |
| Tata letak UBIFS bergeser | **diizinkan** (bukan kerusakan) |

Penolakan tidak pernah menjadi jalan buntu: `NANDAuditError.Guidance()` menyebut
folder yang diperiksa, alasan pemeriksaan tidak menolong, dan dua cara
menyediakan pembanding (tunjuk folder backup lengkap, atau jalankan **Backup Only**
sekali).

---

## 7. Alur tulis `mtd1`

Keempat mode tulis memakai pola yang sama (`sshflash/flasher.go`):

```text
umount /mnt/sys || true
ubidetach -m 1 || true
ubiattach -m 1
mkdir -p /mnt/sys
mount -t ubifs /dev/ubi0_0 /mnt/sys
<aksi>                      # rm -rf /mnt/sys/* → stream tar.gz → tulis konfigurasi
sync
umount /mnt/sys
ubidetach -m 1 || true
(sleep 1; reboot -f) &
```

| Mode | Aksi |
| --- | --- |
| Fresh Install | `rm -rf /mnt/sys/*` → stream rootfs → tulis konfigurasi baru → verifikasi 7 berkas inti ada dan tidak kosong → `FRESH_INSTALL_VERIFIED` |
| Update | salin `/etc/xiaozhi`, `client-id`, `dropbear`, `root/.ssh`, `var/lib/bluetooth` ke `/tmp/clova-keep` → `rm -rf /mnt/sys/*` → stream rootfs → kembalikan konfigurasi → `UPDATE_DONE` |
| Configure Only | mount → tulis konfigurasi → `sync` → reboot |
| Restore | verifikasi `SHA256SUMS.txt` folder backup → `rm -rf /mnt/sys/*` → stream `mtd1-system-backup.tar.gz` → `RESTORE_DONE` |

Fresh Install memverifikasi komponen inti setelah menulis:

```
/usr/local/bin/clova-xiaozhi-v2
/usr/local/bin/clova-led
/etc/init.d/S99xiaozhi
/opt/bt/lib/ladspa/clova_bt_eq.so
/opt/mww/model/alexa.tflite
/opt/mww/model/jarvis.tflite
/opt/xiaozhi/sounds/greet.raw
```

Bila salah satunya hilang atau kosong, langkah itu **gagal** sebelum reboot.

---

## 8. Alat NAND yang di-embed

`internal/sshflash/nandtool_embed.go` menanam `assets/clova-nand-tool-arm64`
(`//go:embed`) — binary statis arm64 yang dibangun dari
`core-firmware/tools/clova_nand_tool.c`. `EnsureNANDTool()` mengunggahnya ke
`/tmp/clova-nand-tool` di RAM Clova pada setiap sesi. Karena hidup di `/tmp`
(tmpfs), ia hilang saat reboot dan tidak pernah menyentuh NAND.

---

## 9. GUI

- Kontrol Win32 native, log langsung, progress bar per tahap.
- Polling status USB setiap 1,5 detik, **dijeda** selama proses berjalan.
- Konfirmasi eksplisit sebelum Fresh Install / Restore.
- Kolom **Folder Backup / Restore** dibaca **sekali** di `startJob()` dan nilainya
  dipakai untuk `BackupDir` **dan** `RestoreBackupDir`. Tidak ada path yang
  dipersistensi — tidak ada registry, `.ini`, atau berkas setelan. Installer juga
  **tidak menulis berkas log sama sekali**; diagnosa diambil dari rantai bukti,
  bukan dari log.
- Dialog kegagalan audit NAND memuat `Guidance()` sehingga operator tidak pernah
  menemui jalan buntu.
- Panel opsional: **Deteksi Clova di LAN** dan **Cek Status & Aktivasi**
  (`internal/landiscover`), memakai SSH kunci publik yang diotorisasi.

---

## 10. Cara membangun & mengaudit

```sh
# dari source/windows-installer
./scripts/build_windows.sh /path/keluaran/ClovaXiaozhiInstaller.exe
python3 scripts/audit_release_package.py <folder-paket | paket.zip>
```

`build_windows.sh` menjalankan `go test ./...`, `go vet` untuk Windows, lalu
build `-trimpath -buildvcs=false -ldflags="-H=windowsgui -s -w"`.

`audit_release_package.py` menjalankan 39 pemeriksaan yang menurunkan klaim
release note dari byte paket, dan **mem-pin hash installer**. Detail lengkap ada
di [`BUILD-WINDOWS-INSTALLER.md`](BUILD-WINDOWS-INSTALLER.md).

---

## 11. Riwayat empat perbaikan pada siklus v1.1

| # | Build | Bug yang diperbaiki | Commit / tag |
| --- | --- | --- | --- |
| 1 | `f4796832…` | sesi RAM sehat dilaporkan "RAM Boot Only gagal" | `4c002fc` / `v1.1-clova1-installer-ramboot-fix-20261212` |
| 2 | `c7e6aa80…` | gerbang ECC tidak menemukan backup (mencari di akar, bukan subfolder) | `5c37552` / `v1.1-clova1-installer-ecc-gate-20261212` |
| 3 | `1fac6e35…` | penulisan konfigurasi membatalkan backup sah (UBIFS dihitung sebagai kerusakan) | `34fd369` / `v1.1-clova1-installer-ecc-fingerprint-20261212` |
| 4 | `464a8a5a…` | backup unit sendiri ditolak sebagai "milik perangkat lain" (`mtd0` tidak reproducible) | `153b473` / `v1.1-clova1-installer-identity-pin-20261212` |

Build yang dikirim di paket v1.1 adalah **`464a8a5a…`** — satu-satunya build yang
Fresh Install-nya lolos di hardware (Clova #2). Rincian pengujiannya ada di
[`TEST_MATRIX.md`](TEST_MATRIX.md).
