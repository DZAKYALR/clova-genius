# Desain Tier 4 — Installer Mengambil Komponen Vendor dari Perangkat Pengguna

Status: **diimplementasikan 2026-12-15; kandidat siap uji hardware.** Lihat
§11 untuk bentuk yang benar-benar dibangun dan mengapa ia menyimpang dari
rencana awal di §3–§4.
Tanggal: 2026-12-15.

---

## 1. Masalah yang diselesaikan

Saat ini paket rilis membawa `firmware/clova-xiaozhi-<ver>-rootfs.tar.gz` — rootfs
**lengkap** (76,2 MB gzip), termasuk pohon firmware vendor `system/workdir/**`
(34,5 MB gzip, **45%** dari rootfs) yang **tidak berlisensi**.

Tier 4 menghapus redistribusi itu seluruhnya: paket hanya membawa **overlay milik
proyek ini**, dan installer menyusun rootfs yang akan di-flash dari **rootfs
perangkat pengguna sendiri** + overlay.

| | Sekarang | Tier 4 |
|---|---|---|
| `system/workdir/**` di paket | 34,5 MB | **0** |
| rootfs.tar.gz | 76,2 MB | ± 41,7 MB |
| ZIP rilis | ± 104 MB | ± 70 MB |
| Material vendor didistribusikan | ya | **tidak** |

---

## 2. Mengapa ini mungkin

Installer **sudah** membaca rootfs perangkat: sebelum menulis NAND ia menjalankan

```
tar -czf - -C /mnt/sys .        # seluruh partisi system perangkat -> PC
```

untuk backup (`windows-installer/internal/sshflash/flasher.go`). Tier 4 memakai
pembacaan yang sama, tetapi hasilnya dipakai sebagai **basis** alih-alih hanya
sebagai arsip.

Pada RAM-boot, partisi system perangkat ter-mount di `/mnt/sys`. Jadi basis
tersedia bahkan ketika firmware perangkat sedang rusak.

---

## 3. Bentuk paket baru

```
firmware/
  clova-xiaozhi-<ver>-overlay.tar.gz   # hanya berkas milik proyek ini
  overlay.manifest.json                # apa yang diganti/dihapus/wajib ada
  clova-128m-final.dtb                 # rantai boot (tidak berubah)
  vmlinuz-6.12.32-current-meson64
  initrd-clova-installer.cpio.gz
  SHA256SUMS.txt
```

`overlay.manifest.json`:

```json
{
  "version": "1.2.1",
  "base": "device",
  "replace": ["usr/local/bin/clova-xiaozhi-v2", "etc/init.d/S99xiaozhi", "..."],
  "delete":  ["etc/init.d/S42wifi", "system/workdir/misc/stunnel.pem",
              "system/workdir/ble_local_keys", "etc/dhcpcd.secret"],
  "require": ["system/workdir/evn_amlogic.sh", "/etc/init.d/S05linkplay.sh",
              "usr/bin/input_eventd", "etc/asound.conf", "lib/modules"]
}
```

- `replace` — berkas yang ditimpa overlay (harus ada di overlay).
- `delete` — dibuang dari basis (mis. S42wifi yang bentrok, dan ketiga rahasia Tier 1).
- `require` — **gerbang kelengkapan**: bila salah satu tidak ada di basis, installer
  berhenti **sebelum menulis NAND**.

---

## 4. Alur installer

```
1. Deteksi perangkat + RAM-boot (seperti sekarang)
2. Baca basis dari perangkat:
     ssh 'tar -czf - -C /mnt/sys .'  ->  base.tar.gz   (di PC)
   (atau pakai arsip backup yang disediakan pengguna — lihat §6)
3. Susun di PC (tanpa mengunggah apa pun):
     merged = base  +  overlay.replace  -  manifest.delete
4. GATE: setiap path di manifest.require harus ada di merged
     -> jika tidak: ABORT, firmware perangkat tidak disentuh
5. Tulis merged ke NAND (jalur yang sudah ada)
6. Verifikasi pasca-tulis (seperti sekarang)
```

Langkah 3–4 adalah penambahan baru. Langkah 1, 2, 5, 6 sudah ada.

### Kompatibilitas mundur

Installer mendeteksi isi paket: bila ada `*-rootfs.tar.gz` ia memakai jalur lama
(rootfs lengkap); bila ada `*-overlay.tar.gz` ia memakai jalur Tier 4. Kedua format
bisa hidup berdampingan, jadi paket lama tetap bisa dipakai.

---

## 5. Mode kegagalan dan penanganannya

| Kegagalan | Perilaku |
|---|---|
| Basis tidak terbaca (SSH/NAND) | ABORT sebelum menulis; firmware lama tetap utuh |
| Revisi firmware vendor berbeda → ada `require` yang hilang | ABORT + daftar path yang hilang, agar terlihat apa yang kurang |
| Overlay rusak / digest tidak cocok | ABORT (SHA256SUMS sudah memeriksa ini) |
| Daya mati saat menulis NAND | risiko yang sama seperti sekarang; `bkupgrade` (mtd5) dan arsip backup tetap jalur pemulihan |
| Perangkat "brick" tanpa rootfs terbaca | pengguna memasok arsip backup sendiri (§6) |

**Prinsip:** setiap kegagalan terjadi **sebelum** penulisan NAND. Tidak ada kondisi
di mana perangkat ditinggalkan dengan rootfs separuh.

---

## 6. Basis yang dipasok pengguna (pemulihan)

Installer menerima arsip rootfs dari pengguna (hasil backup sebelumnya, atau
`mtd1-system-backup.tar.gz` dari backup 404 MB Clova #2) sebagai basis pengganti
pembacaan perangkat. Ini menutup kasus perangkat yang tidak bisa di-SSH.

Alur: pengguna memilih "Folder Backup / Restore" → pilih arsip → installer memakai
arsip itu sebagai basis, lalu lanjut ke langkah 3.

---

## 7. Keamanan

- **Rootfs perangkat tidak pernah diunggah.** Penggabungan terjadi lokal di PC.
  Rootfs perangkat memuat kredensial perangkat (token Device Plane, sandi Wi-Fi,
  kunci host dropbear) dan tidak boleh meninggalkan mesin pengguna.
- Basis yang dipasok pengguna diperlakukan sebagai data rahasia: installer tidak
  menulisnya ke lokasi yang dibagikan, dan tidak memasukkannya ke log.
- `manifest.delete` memastikan rahasia Tier 1 dibuang dari basis **sebelum** flash,
  sehingga perangkat hasil flash juga bersih.

---

## 8. Rencana uji

| # | Uji | Kriteria lulus |
|---|---|---|
| 1 | Basis dari perangkat sehat | merge berhasil, `require` lengkap, perangkat boot |
| 2 | Basis dari arsip backup Clova #2 | hasil identik dengan uji 1 |
| 3 | Basis dengan satu `require` dihapus | ABORT sebelum tulis, pesan menyebut path yang hilang |
| 4 | Basis dari perangkat yang sudah memakai firmware kita (jalur update) | merge idempoten, tidak ada berkas ganda |
| 5 | Perbandingan hasil flash Tier 4 vs Tier 1 | perilaku hardware identik (wake word, tombol, audio, BT, Wi-Fi, LED) |
| 6 | Daya mati saat tulis | perangkat pulih lewat `bkupgrade` atau arsip backup |

---

## 9. Rollout

1. Implementasikan penggabungan + manifest di `internal/sshflash`.
2. Tambahkan `--self-test` pada pembuat manifest (mirip builder lain).
3. Uji #1–#4 tanpa menulis NAND (mode simulasi: merge ke direktori, bukan ke `/dev/mtd3`).
4. Uji #5 di Clova #2, dengan Tier 1 tetap sebagai fallback.
5. Baru setelah itu paket Tier 4 dipakai untuk rilis.

---

## 10. Yang tidak berubah

- Rantai boot (dtb, kernel, initrd) tetap dikirim di paket — ia sudah terbukti di
  hardware dan tidak berasal dari vendor yang sama.
- Jalur tulis NAND, backup, dan verifikasi tetap seperti sekarang.
- Overlay memuat berkas yang sama seperti yang sekarang kita timpa.

---

## 11. Yang benar-benar dibangun (2026-12-15)

Rencana di §3–§4 mengasumsikan installer bisa membaca **seluruh** rootfs
perangkat ke PC:

```
ssh 'tar -czf - -C /mnt/sys .'   # §2
```

**Asumsi itu tidak berlaku.** Backup Clova #2 pada 2026-12-15 membuktikan
perangkat kehabisan memori saat membuat tar seluruh rootfs; backup akhirnya
dibaca satu direktori tingkat atas per satu. Jadi langkah 2 pada §4 seperti
tertulis **tidak bisa dijalankan**, dan penggabungan di PC (§4 langkah 3) tidak
punya basis untuk digabungkan.

Karena itu penggabungan dilakukan **di perangkat**, dan justru lebih kecil:

| | Rencana §3–§4 | Yang dibangun |
|---|---|---|
| Bentuk paket | overlay + manifest | rootfs penuh **minus** `system/workdir/**` |
| Basis | dibaca ke PC (76 MB) | tidak dibaca; tetap di NAND |
| Penggabungan | di PC | tidak ada — cukup jangan menyentuh pohon vendor |
| `delete` | daftar di manifest | otomatis: `rm -rf /mnt/sys/*` memang menghapusnya |
| `require` | daftar di manifest | daftar di installer + manifest, keduanya dipatok gerbang |
| RAM | butuh menampung basis | tidak ada penyalinan |

Mekanismenya: sebelum menghapus isi partisi, installer **mengganti nama**
`/mnt/sys/system/workdir` menjadi `/mnt/sys/.clova-vendor` (rename di dalam
filesystem yang sama — nol penyalinan; pohon vendor ± 48 MB tidak muat di tmpfs
sesi RAM boot), lalu menghapus isi partisi, menulis rootfs baru, dan
mengembalikannya. Karena `rm -rf /mnt/sys/*` tidak mencocokkan berkas titik,
pohon itu selamat dari penghapusan.

**Gerbang `require`.** Sebelum apa pun dihapus, installer memeriksa berkas yang
benar-benar dibaca rantai boot:

```
system/workdir/evn_amlogic.sh     # di-source oleh /etc/init.d/S05linkplay.sh
system/workdir/misc/config        # evn_amlogic.sh menyalinnya ke /tmp
system/workdir/lib/alsa/alsa.conf # evn_amlogic.sh menyalin lib/alsa ke /tmp
```

Bila salah satu tidak ada, update **berhenti sebelum menulis NAND** dengan
`VENDOR_TREE_MISSING:<path>`. Sebelum pemeriksaan itu, installer memulihkan pohon
yang tertinggal di `.clova-vendor` dari proses yang terputus, sehingga percobaan
kedua berhasil alih-alih menolak. Setelah rootfs ditulis, ketiganya diperiksa
ulang (`VENDOR_TREE_LOST:<path>`) supaya restore yang gagal senyap tertangkap
sebelum reboot, bukan saat boot berikutnya.

Daftar itu di-hardcode di installer, **bukan** dibaca dari manifest: manifest
yang bisa diubah tidak boleh bisa melemahkan gerbang yang menentukan bagaimana
partisi ditulis. Gerbang rilis memastikan manifest dan daftar di installer
sama, jadi keduanya tidak bisa menyimpang diam-diam.

**Batas yang diketahui:**

- **Tier 4 hanya untuk update.** Perangkat yang pohonnya sudah hilang tidak punya
  apa pun untuk dipertahankan, jadi installer **menolak Fresh Install** untuk
  paket Tier 4 (dan menjelaskan alasannya) alih-alih mem-flash rootfs tanpa
  firmware vendor sama sekali.
- **Yang dipertahankan adalah pohon milik perangkat itu.** Pada perangkat stok
  atau yang pernah di-flash Tier 1, itu pohon penuh (1054 entri). Pada perangkat
  yang sudah di-flash Tier 2, itu pohon hasil prune (94 entri) — tetap boot karena
  ketiga berkas `require` ada di sana.
- `misc/web` (DocumentRoot boa) tidak ikut di `require` karena `boa &` **dikomentari**
  di `S05linkplay.sh`: boa tidak pernah dijalankan, jadi direktori itu tidak dipakai.

**Berkas yang ditambahkan paket:** `firmware/vendor-from-device.json` —
`{"base":"device","vendor_tree":"system/workdir","require":[...]}`. Kehadirannya
memilih jalur vendor-from-device; digest-nya diperiksa bersama rootfs, karena
berkas yang memilih jalur tulis tidak boleh lolos verifikasi.
