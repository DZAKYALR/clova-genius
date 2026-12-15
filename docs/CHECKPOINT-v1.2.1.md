# Checkpoint v1.2.1 — RC siap, belum diterbitkan

Tanggal: 2026-12-15.

## Keadaan

| Hal | Nilai |
|---|---|
| Branch kerja | `dev/v1.2.1-ux-compatibility` @ `85359a5` |
| Baseline | `v1.2` = `96916c8` (branch **dan** tag, tidak diubah) |
| `main` | `dce3461` — **belum** di-merge |
| Perangkat | Clova #1 `192.168.1.30` tidak disentuh; Clova #2 tidak disentuh; Genius V3 produksi tidak disentuh |
| Tindakan pada perangkat | tidak ada flash, tidak ada tulis NAND, tidak ada reboot |
| GitHub Releases | **tidak** ada publikasi v1.2.1 |

## Artefak RC (di luar repo: `/home/minji/clova-v12/rc121/`)

| Artefak | SHA-256 |
|---|---|
| `clova-xiaozhi-v2` (ARM64) | `a94e89e67ee33a4df721510459b15927c3cfa40b1ebb30f83ba24822b3b07bba` |
| `ClovaXiaozhiInstaller.exe` | `ebf76312fcb9817113cf54d99a025a55491483ea7e28f3103166b51884635ba2` |
| `Clova-Xiaozhi-v1.2.1-Windows-x64.zip` | `fce8715a18d7e868dfb5672264e5ccc758a1e5377a9382e59bba71214693f9c8` |

**Kandidat tersanitasi (jalur rilis, `/home/minji/clova-v12/rc121san/`):**

| Artefak | SHA-256 |
|---|---|
| `ClovaXiaozhiInstaller.exe` (diperbaiki: validasi per-mode) | `c14800448667e4b5bf9d4ff494ae160c1b2e9958c8e81e8ece8fc7beda1b5d4a` |
| Tier 1 — `Clova-Xiaozhi-v1.2.1-Windows-x64.zip` | `db9f5a5964892a57131a77387f51094be3995cd2135c42a3014de656c336360c` |
| Tier 2 — `…-tier2.zip` (eksperimen, 960 berkas vendor dibuang) | `16ee6c4f7cbb81139e65b1148dc229c4ec75d4350f06d6af5f505aeac2389192` |

RC1 (`fce8715a…`) kini **ditolak** gerbang rilis; ia disimpan sebagai bukti gerbang bekerja.
Kandidat Tier 1/Tier 2 dibangun ulang setelah perbaikan bug installer, jadi digest-nya
berbeda dari RC1 dan dari kandidat Tier 1 sebelum perbaikan (`f62a1618…`).

Artefak lama tidak dihapus: `win12/` (v1.2 terbit, `14c90332…`), `dist/`, `rc2dist/`,
`clova-xiaozhi-v2-v1.2-arm64`, dan `base.zip` tetap ada sebagai pembanding.

## Rollback

- Clova #1 → RC1: dari ASUS, `cd ~/clova-v12 && python3 control2.py rollback`.
- Clova #1 → v1.1.0-rc2: `python3 control.py rollback`.
- Tidak ada perubahan pada tag/release lama, jadi rollback v1.2 tidak diperlukan.
- Jangan pernah menaruh backup di `/etc/init.d`.

## Persiapan uji Clova #2 (2026-12-15)

Clova #2 (`192.168.1.31`, MAC `d4:12:43:87:5b:ea`) dijadikan perangkat uji hardware.
Saat backup ia menjalankan **v1.1.0**. Clova #1 tidak disentuh.

- **Backup lengkap, baca-saja**: `/home/minji/clova-v12/clova2-rc1-backup-20261215`
  (288 MB, `sha256sum -c` semua OK) — konfigurasi + identitas + MCP + kredensial
  (116 KB) dan citra mentah `mtd0..mtd5` termasuk **`mtd3.bin` = firmware aktif**.
  Rincian di `README.md` folder itu.
- **Insiden**: percobaan membuat arsip tar penuh memicu OOM killer di perangkat
  (112 MB RAM, ~5 MB bebas). `dropbear` mati; perangkat masih menjawab ping tetapi
  port 22 menolak. Tidak ada tulis NAND, tidak ada reboot yang dijalankan.
  **Perangkat perlu power cycle** — yang memang sudah bagian dari rencana uji.
- **Paket uji Windows** siap di `D:\ESP-PROJECTS\Clova-Xiaozhi-v1.2.1-RC1`:
  paket RC1, `ClovaInstallerCLI.exe` (build konsol dari sumber identik, untuk uji
  otomatis tanpa elevasi), `TEST-CHECKLIST.md`, dan `actvoice-test/` (PCM + WAV
  pembacaan kode, termasuk kode berangka nol di depan).
- **Native SSH di Windows: TERVERIFIKASI.** `-cli -action lan-scan` menemukan
  Clova #1 dan Clova #2 beserta MAC-nya; pesan galat SSH menuntun; tetap jalan
  dengan `PATH` tanpa OpenSSH. `InspectClovaOverSSH` penuh menunggu perangkat hidup.
- **Temuan hak redistribusi**: lihat `BASE-FIRMWARE-PROVENANCE-AUDIT.md`. Paket dasar
  yang dipakai adalah **v1.1** (bukan v1.0); dan paket kita **mendistribusikan ulang
  biner proprietary LG/Naver/LinkPlay + kunci privat vendor `stunnel.pem`**, sementara
  `LICENSES.md` menyatakan sebaliknya. Jangan publikasikan rilis sebelum diperbaiki.

## Sanitasi firmware publik (2026-12-15)

Atas instruksi pemilik, sanitasi diprioritaskan sebelum rilis v1.2.1. Laporan:
[`SANITIZATION-AUDIT.md`](SANITIZATION-AUDIT.md) (dependensi runtime) dan
[`GITHUB-RELEASES-REMEDIATION.md`](GITHUB-RELEASES-REMEDIATION.md) (rilis lama).

- **Tier 1 dibuang** dari jalur rilis: `system/workdir/misc/stunnel.pem` (kunci
  privat), `system/workdir/ble_local_keys`, `etc/dhcpcd.secret`. Ketiganya hanya
  dibaca biner yang tidak pernah dijalankan (stunnel, bsa_server, dhcpcd —
  gambar ini memakai `udhcpc`). Rootfs v1.2.1 berbeda dari v1.2 **hanya** pada
  tiga berkas ini.
- **Gerbang rilis permanen** di `audit_release_package.py`: tiga pemeriksaan
  "vendor secret dropped", pemindaian header kunci privat pada berkas non-ELF,
  dan patokan jumlah entri pohon vendor. Paket tersanitasi **lulus 52
  pemeriksaan**; RC1 lama **ditolak dengan 5 kegagalan**.
- **`build_public_rootfs.py`** ikut membuang + menolak material rahasia
  (`--self-test` membuktikan guard menyala). Satu sumber kebijakan:
  `VENDOR_SECRETS` di `audit_release_package.py`.
- **`LICENSES.md` diperbaiki**: klaim salah dihapus; ditambah bagian firmware
  vendor tak berlisensi, atribusi Mozilla CA bundle (MPL-2.0), catatan kunci bocor.
- **Audit rilis lama**: 3 release (v1.0, v1.1.0-rc2, v1.2), 37 unduhan, semuanya
  memuat ketiga rahasia. Rekomendasi ada di dokumen; **tidak ada aset/tag yang
  dihapus** (menunggu persetujuan pemilik).
- **Belum dikerjakan** (butuh uji perangkat): buang biner vendor mati Tier 2
  (± 45 MiB) dan desain Tier 4 "ambil pohon vendor dari perangkat pengguna".
- **Backup Clova #2 lengkap** (404 MB): `mtd1-system-backup.tar.gz` (2.144 entri)
  dibuat dengan streaming per-direktori — tidak ada OOM. **Jalur rollback
  diverifikasi**: restore menghasilkan digest klien `b4a6797b…` yang sama persis
  dengan biner hidup di perangkat.

## Tier 2 & penguatan gerbang (2026-12-15, lanjutan)

Atas instruksi pemilik, disiapkan kandidat Tier 2 terpisah dan gerbang diperkuat.

- **Gerbang kini memindai ELF juga.** Pemeriksaan lama melewati semua ELF untuk
  menghindari positif palsu dari konstanta OpenSSL di `libhrsc.so`. Diganti dengan
  `PEM_KEY_BLOCK` — regex yang mensyaratkan **header + badan base64 + footer**
  yang cocok, jadi blok kunci privat nyata terdeteksi bahkan di dalam ELF,
  sementara konstanta `-----BEGIN PRIVATE KEY-----` tanpa badan tetap lolos.
  `--self-test` menguji 5 kasus (kunci nyata, konstanta OpenSSL, header tanpa
  badan, kunci di dalam ELF, konstanta di dalam ELF).
  Hasil: paket tersanitasi memindai **1.283 berkas termasuk seluruh ELF** dan
  tetap hanya menemukan satu kunci nyata di RC1 (`stunnel.pem`).
- **Gerbang sadar-tier.** `release_tier()` membaca tier dari nama paket;
  `EXPECTED_VENDOR_TREE_ENTRIES` kini dict `{"1": 1054, "2": 94}`.
- **Kandidat Tier 2** dibuat oleh `windows-installer/scripts/tier2_prune.py`
  (dari paket Tier 1, bukan dari sumber). Hanya berkas vendor yang benar-benar
  disentuh rantai boot yang dipertahankan: `evn_amlogic.sh`, `lib/alsa/**`,
  `misc/config`, plus beberapa berkas utilitas. **960 berkas vendor dibuang.**
  - rootfs: 76,2 MB → **41,7 MB** (−45%)
  - ZIP: 104 MB → **69,7 MB** (−33%)
  - digest: `fd644a6a…` (audit **lulus**)
  - Tier 1 tetap utuh sebagai fallback (`f62a1618…`).
- **Harness perbandingan**: `compare_candidates.py` (ukuran paket/rootfs, entri,
  rincian per-pohon, daftar berkas yang dibuang) dan `device_metrics.sh`
  (RAM/RSS via `/proc`, waktu boot, stabilitas — **baca-saja**, sudah diuji ke
  Clova #2). Baseline pra-update tercatat: klien RSS **10.228 kB**, bebas 6 MB,
  klien mulai pada detik **28** setelah boot.
- **Security advisory + rencana penarikan** siap sebagai draf:
  `docs/SECURITY-ADVISORY-vendor-secrets.md`. Fase F1–F4 non-destruktif,
  F5–F6 (opsional/penghapusan) menunggu persetujuan eksplisit. Belum diterbitkan.
- **Desain Tier 4** selesai: `docs/DESIGN-TIER4-VENDOR-FROM-DEVICE.md` — installer
  membaca pohon vendor dari perangkat pengguna (atau arsip backup), menggabungkan
  dengan overlay di PC, dan **berhenti sebelum menulis NAND** bila berkas wajib
  hilang. Rootfs perangkat tidak pernah diunggah.
- **Backup Clova #2 lewat installer v1.2.1 (GUI) berhasil, 10/10 SHA256 PASS.**
  Dibandingkan dengan backup 10 Des:
  `docs/BACKUP-COMPARE-20261215-vs-20261210.md`. Ringkas: identitas MAC
  (`d4:12:43:87:5b:ea`) tetap; mtd2 berbeda hanya pada penghitung erase UBI
  (1→2) + CRC; ECC blok 414 `failed_delta=4` identik di kedua audit; `bad_blocks=0`
  di semua partisi; bootloader mtd0 byte-identik; tidak ada kerusakan NAND baru.
  Backup baru lolos seluruh syarat restore installer.

## Perbaikan bug installer: validasi per-mode (2026-12-15)

Ditemukan saat uji GUI: memilih **Test RAM Boot Only** gagal dengan
"file rootfs tidak ditemukan di `…\Clova-Xiaozhi-v1.2.1-RC1\firmware`".
Tiga sebab, ketiganya diperbaiki:

1. **Rootfs diwajibkan untuk semua mode.** `Run` memanggil `findRootfs` tanpa
   syarat, padahal hanya `Fresh Install` dan `Update Firmware` yang membacanya.
   Kini `modeNeedsRootfs()` membatasinya, dan `firmwareArtifacts()` mengembalikan
   hanya artefak yang mode itu benar-benar butuhkan (rantai boot selalu; rootfs
   hanya untuk mode flash).
2. **Verifikasi SHA256 memeriksa seluruh isi manifes.** Karena manifes
   mencantumkan rootfs, verifikasi gagal saat rootfs tidak ada. Ditambah
   `VerifySHA256SumsSubset(dir, file, only)` yang memeriksa berkas yang disebut
   saja; `VerifySHA256SumsFile` tetap ada dan memanggilnya tanpa filter, jadi 10
   pemanggil lain tidak berubah.
3. **BaseDir salah tempat.** Exe uji (`ClovaInstallerCLI.exe`) ada di **akar**
   staging, bukan di dalam folder paket, sehingga `resolveBaseDir` jatuh ke cwd
   dan mencari `…\RC1\firmware`. Kini `packageRoot()` menerima folder paket satu
   tingkat di bawah (pola `Clova-Xiaozhi-*/firmware`), yang juga menutup kebiasaan
   pengguna mengekstrak ZIP lalu menjalankan exe dari folder induknya.

**Regression test:** `TestOnlyFlashModesRequireTheRootfs`,
`TestReadOnlyModeValidatesWithoutARootfs` (paket tanpa rootfs lulus untuk mode
baca-saja, tetap ditolak untuk mode flash), `TestVerifySHA256SumsSubset`,
`TestPackageRootFindsFirmwareBesideOrBelow`.

**Verifikasi end-to-end** (binari Linux dari sumber yang sama, tanpa perangkat):
dari akar staging, Test RAM Boot Only dan Update Firmware keduanya lolos
validasi; paket tanpa rootfs lolos Test RAM Boot Only tetapi **ditolak** oleh
Update Firmware dengan pesan yang benar. Installer dibangun ulang
(`c1480044…`), Tier 1 (`db9f5a59…`) dan Tier 2 (`16ee6c4f…`) dipaket ulang dan
lulus gerbang rilis.

## Langkah berikutnya

1. **Power cycle Clova #2** (butuh tindakan fisik pemilik) agar `dropbear` hidup kembali — ini juga langkah awal USB Boot Mode.
2. Lanjutkan backup: buat `mtd1-system-backup.tar.gz` per-direktori (potongan kecil) setelah perangkat hidup.
3. Uji perangkat nyata sesuai `D:\ESP-PROJECTS\Clova-Xiaozhi-v1.2.1-RC1\TEST-CHECKLIST.md`: USB Boot Mode → RAM Boot Only → native SSH → pembacaan kode → (setelah disetujui) Update Firmware → aktivasi ulang → Multi-MCP Genius + Xiaozhi Indonesia.
4. Tutup temuan G–K di [`BACKLOG-v1.2.1.md`](BACKLOG-v1.2.1.md) sebelum publikasi apa pun.
5. Bila lulus dan disetujui pemilik: perbaiki `LICENSES.md`, terbitkan GitHub Release v1.2.1, lalu sinkronkan `main` dengan menyimpan dokumen yang relevan.

## Aturan yang masih berlaku

- Tidak ada Fresh Install atau tulis NAND tanpa persetujuan.
- Jangan menyalin kunci SSH perangkat; jalur kunci dan `known_hosts` tetap dapat dikonfigurasi.
- Fitur stabil tidak diubah: FOLLOWUP VAD, MIC_GAIN, Bluetooth, provisioning Wi-Fi, kata pemicu.
- Aktivasi Clova #1 dan #2 tetap ada.
