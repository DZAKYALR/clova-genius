# Checkpoint v1.2.1 — RC siap, belum diterbitkan

Tanggal: 2026-12-15.

## Keadaan

| Hal | Nilai |
|---|---|
| Branch kerja | `dev/v1.2.1-ux-compatibility` @ `81434e56` — **sudah di-push & diverifikasi** di `origin` |
| Baseline | `v1.2` = `96916c8` (branch **dan** tag, tidak diubah) |
| `main` | `c5f04220` (`dce3461` + 1 commit docs) — **belum** di-merge |
| Perangkat | Clova #1 `192.168.1.30` tidak disentuh; Clova #2 ter-flash Tier 2 (lulus, dibekukan); Genius V3 produksi tidak disentuh |
| Tindakan pada perangkat | Tier 2 ter-flash (2026-12-15, disetujui pemilik); tidak ada tulis NAND setelahnya |
| Tier berjalan | Tier 4 (vendor dari perangkat) **diimplementasikan, kandidat siap uji hardware** |
| GitHub Releases | **tidak** ada publikasi v1.2.1 |

**Mekanisme push.** WSL2 tidak menyimpan kredensial GitHub. Push dilakukan lewat
ASUS `minji-server` (`192.168.1.89`), yang sudah login `gh` sebagai `bapul-droid`
dengan `gh auth git-credential`: buat bundle di WSL2 → `scp` ke ASUS → `git fetch`
bundle ke repo sementara di `/tmp` → `git push` dari sana. Repo kerja milik pemilik
di ASUS (`~/Clova-Genius/clova-genius`, sedang ada perubahan lokal di branch lain)
**tidak disentuh**, dan bundle sementara dihapus setelah selesai.

## Artefak RC (di luar repo: `/home/minji/clova-v12/rc121/`)

| Artefak | SHA-256 |
|---|---|
| `clova-xiaozhi-v2` (ARM64) | `a94e89e67ee33a4df721510459b15927c3cfa40b1ebb30f83ba24822b3b07bba` |
| `ClovaXiaozhiInstaller.exe` | `ebf76312fcb9817113cf54d99a025a55491483ea7e28f3103166b51884635ba2` |
| `Clova-Xiaozhi-v1.2.1-Windows-x64.zip` | `fce8715a18d7e868dfb5672264e5ccc758a1e5377a9382e59bba71214693f9c8` |

**Kandidat tersanitasi (jalur rilis, `/home/minji/clova-v12/rc121san/`):**

| Artefak | SHA-256 |
|---|---|
| `ClovaXiaozhiInstaller.exe` (diperbaiki: validasi per-mode + identitas UBI) | `74a3e5503a93a1059e9e457c1543f44414dfc3d2aaba2ec31f5984bbb7754700` |
| Tier 1 — `Clova-Xiaozhi-v1.2.1-Windows-x64.zip` | `e3b76a4dbb79516b3bf851083d335120f23ff232acc85dee28dfa013c22ff8a4` |
| Tier 2 — `…-tier2.zip` (eksperimen, 960 berkas vendor dibuang) | `c684bd60dd0e92969ae92c0c7fafbf176885ea80c67d8d6c3101cb364515ba2b` |
| `ClovaInstallerCLI.exe` (build konsol dari sumber identik) | `25d86402946d03b9e6106e295f0d1fd7190f51d21fb3f045a61e3eb9002e2615` |

RC1 (`fce8715a…`) kini **ditolak** gerbang rilis; ia disimpan sebagai bukti gerbang bekerja.
Kandidat Tier 1/Tier 2 dibangun ulang setelah tiap perbaikan bug installer, jadi digest-nya
berbeda dari RC1, dari kandidat sebelum perbaikan validasi per-mode (`f62a1618…`), dan dari
kandidat sebelum perbaikan identitas UBI (`db9f5a59…` / `16ee6c4f…`). Staging Windows
(`D:\ESP-PROJECTS\Clova-Xiaozhi-v1.2.1-RC1`) sudah disegarkan dan `SHA256SUMS.txt`-nya
dibuat ulang.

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

## Perbaikan verifikasi identitas backup: penghitung erase UBI (2026-12-15)

Gerbang ECC menolak backup yang **diambil dari unit itu sendiri**, dengan pesan
"backup … milik perangkat lain". Sebabnya: `mtd2` (`nv_ro`) dijadikan penanda
identitas, dan pembandingnya adalah **SHA256 mentah** partisi itu — padahal UBI
menulis ulang penghitung erase di header EC-nya setiap kali menyentuh volume.

Bukti dari dua backup lengkap Clova #2 (`docs/BACKUP-COMPARE-20261215-vs-20261210.md`):
`…-20261210-121204` (`cf25ae35…`) vs `…-20261215-120052` (`092e97fc…`) — sama-sama
lolos SHA256 100 %, tetapi seluruh 1 MiB dump berbeda **tepat 5 byte**: penghitung
erase (`0x08`–`0x0f`, 1 → 2) dan CRC header yang mencakupnya (`0x3c`–`0x3f`). Semua
byte dari `0x40` ke atas identik; isi identitas (`dev_serial_num`, `dev_ruid`,
`hobot_id`) tidak tersentuh.

**Perbaikan.** `ubiIdentityDigest` menyalin dump, lalu menolkan penghitung erase dan
CRC header **hanya** pada header yang terbukti header EC UBI asli — magic `UBI#`,
versi `1`, dan CRC32 UBI atas 60 byte pertama cocok dengan nilai tersimpan. Header
asing atau rusak ikut di-hash, jadi tidak pernah lolos sebagai "sekadar metadata".
`partitionDigestMatches` diganti `partitionIdentityMatches`, yang membaca dump
backup dari berkas, menormalkannya, dan membandingkannya dengan pembacaan hidup
(sampai 3 percobaan, sama seperti sebelumnya).

**Yang tidak berubah:** berkas backup tetap dipatok SHA256 penuh lewat
`SHA256SUMS.txt`; gerbang ECC NAND (`damageDifference`, `ec_ecc_err`, `failed_delta`,
`badblocks`) tidak disentuh; backup tanpa dump identitas tetap ditolak.

**Regression test:** `TestUBIIdentityDigestIgnoresOnlyTheValidatedEraseCounter`
(penghitung bergerak = sama; isi berbeda = beda; CRC basi dan versi tak dikenal
**tidak** diabaikan), `TestECCGateAcceptsOneDeviceWhoseUBIEraseCounterMoved`,
`TestECCGateRefusesAnotherDeviceWhoseUBIHeaderIsAlsoValid`,
`TestECCGateRefusesABackupWhoseIdentityPartitionIsCorrupt`. Selain itu dump `mtd2`
nyata Clova #2 memverifikasi kedua backup menormalisasi ke `2fca915e…` sementara
satu byte isi yang diubah tetap memisahkannya.

**Ongkos:** pembacaan identitas kini mengalirkan seluruh partisi (1 MiB, sampai 3×)
alih-alih mengirim 64 byte hasil `sha256sum` di perangkat, karena normalisasi
berjalan di sisi installer. Sekali per kandidat backup.

## Audit LED "STANDBY biru muda" (2026-12-15) — bukan regresi, tidak ada perubahan kode

Pemilik melaporkan LED STANDBY Clova #2 menjadi biru muda seperti SPEAKING setelah
update Tier 1. Hasil audit: **tidak ada regresi**. Unit sedang berada di **mode
Bluetooth Speaker**, dan warna idle mode itu memang cyan — sama dengan SPEAKING.

**Bukti kode.** `git diff 96916c8..HEAD -- core-firmware/` hanya menyentuh
`client/main.go` (5 hunk: string versi, `pendingActivationCode`, `markActivated()`
di `startSession`, replay kode di tombol O, pengumuman saat boot),
`client/activation_voice.go`, `client/actvoice/*.pcm`, `builder/*`, `server_test.go`.
`setState()`, `returnToIdleState()`, `clova-led`, `clova-bt-ctl`, dan `S99xiaozhi`
**byte-identik** dengan baseline (hash berkas di perangkat sama dengan di repo).
Alur aktivasi baru tidak menyentuh LED maupun state machine.

**Bukti log.** BT masuk **sekali** lewat perintah suara `hidupkan bluetooth`
(`[MCP-DEV] tools/call: self.bluetooth.set_mode enabled:true`), keluar **nol kali**.
`/tmp/clova-bt/state` = `idle` (mode aktif, ponsel terputus). Karena `btActive`
tetap `true`, `returnToIdleState()` mengembalikan `StateBluetooth`, bukan `STANDBY` —
jadi `[STATE] GOODBYE -> BLUETOOTH`, dan LED cyan. `STANDBY` (hijau) memang tercapai
dan benar, tetapi hanya sebelum mode Bluetooth dinyalakan.

**Bukti perangkat.** Pemetaan LED diuji langsung di Clova #2 dan benar seluruhnya:
green `0/200/0`, blue `0/0/200`, cyan `0/200/200`, magenta `200/0/200`,
yellow `200/200/0`, red `200/0/0`.

**Pemulihan.** `clova-bt-ctl stop` saja tidak cukup — klien menyimpan `btActive`
di memori sehingga tetap memaksa `StateBluetooth`. Klien di-`SIGTERM` (handler-nya
menghentikan BT dengan bersih), supervisor menghidupkannya lagi; LED kembali hijau
`0/200/0` dan bertahan. Aktivasi Clova #2 tidak terpengaruh
(`[OTA] Perangkat sudah teraktivasi!`).

**Catatan untuk Tier 2:** sebelum menilai LED, pastikan mode Bluetooth sudah keluar
(tahan tombol BT atau ucapkan "Alexa, matikan bluetooth"). Cyan saat mode Bluetooth
idle memang sama dengan SPEAKING di baseline — jangan dianggap regresi.

## Uji Tier 2 di Clova #2 — LULUS, DIBEKUKAN (2026-12-15)

Pemilik mem-flash Tier 2 lewat **Update Firmware (pertahankan konfigurasi)** dengan
installer `bcfdfdcc…` dan melaporkan:

- **Popup tepat di tengah jendela installer** — revisi posisi berhasil.
- Popup **hilang sendiri** saat U-Boot tertangkap.
- **Update Firmware 100%**, tanpa error.
- "Boot terasa lebih cepat" (lihat catatan pengukuran di bawah).

Pemilik kemudian menyatakan **Tier 2 PASS**: **tiga cold boot** dan seluruh
pengujian fisik berjalan normal, memakai **Pure Xiaozhi**. Pengukuran ulang
setelah cold boot mengonfirmasi klien tetap mulai di detik **00:00:31** dan
tidak ada regresi fungsi.

**Tier 2 DIBEKUKAN sebagai baseline stabil + citra rollback** di
`/home/minji/clova-v12/rc121-t2-frozen/` (ZIP `011f26f1…` + `ClovaInstallerCLI.exe`
+ `SHA256SUMS.txt` + `FROZEN.md`). Artefak ini **tidak boleh dibangun ulang**:
gerbang rilis mematok installer per-tier (`bcfdfdcc…` untuk Tier 2), jadi ZIP
hasil build ulang akan ditolak. Itu disengaja — yang disertifikasi hardware
adalah artefak ini.

Verifikasi read-only lewat SSH (tidak ada tulis NAND, tidak ada restart):

**Identitas & konfigurasi dipertahankan** — inilah yang harus dibuktikan Tier 2:

| | Tier 1 | Tier 2 | |
|---|---|---|---|
| `CLOVA_VERSION` | 1.2.1 | 1.2.1 | ✓ |
| MAC `wlan0` | `d4:12:43:87:5b:ea` | `d4:12:43:87:5b:ea` | ✓ |
| `device_id` | `d4:12:43:87:5b:ea` | sama | ✓ |
| `client-id` | `104e1a24-…a78e6` | sama | ✓ |
| `volume` | 20 | 20 | ✓ |
| `config.json` | device_name, plane URL, ota_url | sama | ✓ |
| aktivasi | sudah teraktivasi | sudah teraktivasi | ✓ |
| `mtd4` (MAC/identitas) | `d0558d42…` | `d0558d42…` | ✓ |

**Fungsi hidup** (dari `/tmp/xiaozhi-live.log`, 0 baris error):

- Wake word `ALEXA` terdeteksi saat STANDBY → GREETING ("Iya?") → LISTENING →
  PROCESSING → GOODBYE → STANDBY; handshake WS `OK on-demand`.
- LED `0/200/0` = **hijau STANDBY**; Bluetooth mati saat idle (sesuai baseline).
- SSH native hidup: `/opt/ssh/sbin/dropbear` di `:22` (bukan BusyBox).
- 16 prompt Wi-Fi ada di `/opt/clova-wifi/voice/`; preset EQ Bluetooth terkunci.
- Klien `a94e89e6…` (hash yang dipatok gerbang).

**Perbandingan terukur Tier 1 vs Tier 2** (12 sampel × 10 s, `device_metrics.sh`):

| metrik | Tier 1 | Tier 2 | selisih |
|---|---|---|---|
| entri rootfs | 2155 | 1195 | −960 |
| **UBIFS terpakai** | 81.348 kB (**85%**) | 46.540 kB (**48%**) | **−34.808 kB (−34 MB, −37 poin)** |
| UBIFS tersedia | 14.644 kB | 49.452 kB | **+34.808 kB (3,4×)** |
| entri pohon vendor | 1055 | 95 | −960 |
| ukuran pohon vendor | 48.468 kB | 368 kB | −48.100 kB |
| **waktu klien mulai** | 00:00:31 | 00:00:31 | **0 detik** |
| Mem terpakai | 103 MB | 81 MB | **−22 MB** |
| **Mem bebas** | 9 MB | 31 MB | **+22 MB (3,4×)** |
| RSS klien | 10.424 kB | 10.236 kB | −188 kB (−1,8%) |
| stabilitas 12 sampel | datar, klien hidup | datar, klien hidup | — |

**Catatan jujur soal "boot terasa lebih cepat":** angka yang bisa diukur —
waktu dari boot sampai klien jalan — **identik** (`00:00:31` di kedua tier).
Yang benar-benar berubah adalah **RAM bebas 9 MB → 31 MB (3,4×)**; dengan 9 MB
bebas, page cache dan alokasi sering tertekan, dan itu terasa sebagai lag.
Jadi persepsi pemilik masuk akal, tetapi bukan karena boot lebih cepat
melainkan karena **jauh lebih banyak memori bebas**. Penyimpanan juga
85% → 48%, jadi tidak ada lagi kekhawatiran ruang UBIFS.

**Caveat pengukuran:** baseline Tier 1 diambil pada uptime 2176 s (36 menit),
Tier 2 pada uptime 165 s (2,75 menit) — perbandingan `loadavg` belum
apple-to-apple (15 menit Tier 2 masih mencerminkan boot baru). Ukur ulang setelah
tiga cold boot untuk loadavg yang setara. Angka penyimpanan dan memori tidak
terpengaruh caveat ini.

## Uji GUI Windows tangkapan USB — LULUS (2026-12-15)

Pemilik menjalankan installer di Windows dan melaporkan **berhasil**:

- Jendela instruksi USB Boot **muncul** saat installer menunggu perangkat.
- Jendela **hilang sendiri** begitu U-Boot tertangkap.
- Proses **RAM Boot langsung berjalan** setelahnya, tanpa klik tambahan.

Ini menutup keluhan awal ("pengguna harus mengejar timing ~3 detik") pada jalur
nyata: installer menunggu perangkat, bukan sebaliknya.

**Revisi posisi popup (installer `bcfdfdcc…`).** Setelah uji itu, popup dipindah:

- **Terpusat di jendela installer** (`GetWindowRect(ui.hwnd)`), bukan dihitung
  dari ukuran desktop. Karena `GetWindowRect` mengembalikan koordinat layar,
  popup otomatis muncul di **monitor tempat installer berada** — termasuk monitor
  kedua.
- **Installer menjadi owner popup** (`ui.hwnd` sebagai `hWndParent`). Konsekuensi:
  popup selalu tergambar di atas jendela installer, ikut saat installer
  dipindah/diminimize, dan **ikut tertutup bila installer ditutup** — tidak ada
  jendela instruksi yang tertinggal saat proses dihentikan di tengah.
- Sifat **non-blocking dan auto-close dipertahankan**: masih `WS_POPUP` modeless
  dengan `SW_SHOWNOACTIVATE` (fokus tetap di jendela utama), masih tanpa tombol
  tutup, masih ditutup oleh fase berikutnya (`PhaseCapture`/`PhaseCritical`) atau
  saat job selesai.

Tidak ada perubahan pada backend USB Capture, RAM Boot, ECC, atau firmware.
Satu-satunya perubahan di luar GUI adalah pemakaian `GetWindowRect` (user32).

**Revisi posisi ini sudah diuji dan LULUS** pada jalur Tier 2 (2026-12-15):
pemilik mengonfirmasi popup **tepat di tengah jendela installer**, tetap
**hilang sendiri** saat USB tertangkap, dan Update Firmware berjalan **100%**.
Status: posisi popup ✅ PASS, USB capture ✅ PASS.

## Tangkapan USB UX (2026-12-15) — build ulang Tier 1 + Tier 2

Keluhan: jendela U-Boot Clova hanya ~3 detik, jadi pengguna merasa harus mengejar
timing antara mencolok USB dan menjalankan installer.

**Audit:** mekanisme tangkapnya sudah ada dan sudah benar di backend
(`orchestrator.waitAndCatchUBoot`) — polling SetupAPI tiap 150 ms sampai 120 detik,
klaim + handshake otomatis tanpa klik tambahan, lanjut otomatis ke RAM Boot Only →
RNDIS → SSH, status bertahap, timeout dengan petunjuk, retry, tanpa tulis NAND.
Yang kurang hanya integrasi GUI-nya, dan itu diperbaiki:

1. **Jendela instruksi non-blocking** (`showCapturePopup`) muncul hanya saat
   installer benar-benar menunggu perangkat, dan tertutup sendiri begitu U-Boot
   tertangkap atau proses selesai. Bukan `MessageBox` — itu akan memblokir thread
   yang justru sedang menunggu. Ditampilkan dengan `SW_SHOWNOACTIVATE`, tanpa
   tombol tutup.
2. **BATAL** ada, dan aktif/nonaktif ditentukan oleh **tahap operasi**, bukan
   persentase progress: `orchestrator.Phase` baru (`PhaseCapture`,
   `PhaseWaitingUSB`, `PhaseCritical`) dilaporkan lewat `Callbacks.Phase`. Hanya
   `PhaseCritical` (backup/checkpoint/tulis NAND pertama) mematikan BATAL.
3. **Driver tidak bentrok dengan handshake:** klik *Install Driver WinUSB* saat
   proses berjalan menghentikan proses dulu dan memasang driver setelah proses
   benar-benar lepas perangkat (`pendingDriverInstall`).
4. Status USB tetap diperbarui **selama** proses berjalan (dulu membeku).

Tidak ada perubahan pada mesin RAM Boot, firmware klien, atau proteksi NAND.
`internal/ramboot/` tidak disentuh sama sekali.

**Build ulang** (installer `bcfdfdcc…`, termasuk revisi posisi popup; gerbang
rilis PASSED untuk kedua paket) — **historis, sudah digantikan** oleh build Tier 4
di bagian "Tier 4" (Tier 1 kini `8668f195…`, installer `5d89d5f2…`); Tier 2 tetap
beku di bawah ini:

| artefak | digest |
|---|---|
| Installer | `bcfdfdcce68459ebe57b13e819c83236aac7edbf848acabca52a1abb2c139aee` |
| Tier 1 ZIP | `3d1cfd3679eded0a75ae57aa5d0542ea878b1e6efe81aa5fdc8229d40d24ce21` |
| Tier 2 ZIP | `011f26f189cb5acbcfea46a7688775fb4996f42d6c2df1da2f7a7959c1abc05b` |
| CLI | `fa3849815da232bfe0500245453b4a7c614461780d92067657b9e02c6d7bbff0` |

Muatan firmware **byte-identik** dengan build Tier 1 yang sudah lulus hardware
(`de96135a…` rootfs, `2aaa1af5…` dtb, `d67b9978…` initrd, `7f1447e6…` vmlinuz) —
hanya installer yang berubah. Build deterministik: dibangun dua kali, digest sama.

**Fallback terpisah dipertahankan:** `/home/minji/clova-v12/rc121-tested/`
(`e3b76a4d…`) adalah ZIP Tier 1 yang **sudah lulus hardware**, tidak diubah.
Gerbang rilis mematok installer per-tier, jadi ZIP fallback memang ditolak
gerbang — itu benar: gerbang memutuskan apa yang boleh dipublikasikan, fallback
adalah citra pemulihan yang tidak pernah dipublikasikan.

Staging Windows `D:\ESP-PROJECTS\Clova-Xiaozhi-v1.2.1-RC1\` disegarkan
(`SHA256SUMS.txt` 17 entri, `sha256sum -c` semua OK) dan `TEST-CHECKLIST.md`
diperbarui dengan langkah uji UX baru (bagian 1) dan digest baru (bagian 8).

## Tier 4 — vendor dari perangkat, diimplementasikan (2026-12-15)

Tier 4 menjawab pertanyaan redistribusi yang Tier 2 hanya berhasil **mengurangi**.
Pohon `system/workdir/**` adalah bagian rootfs milik vendor (1054 entri, ± 48 MB
terpasang). Alih-alih dikirim di paket, pohon itu **diambil dari perangkat
pengguna sendiri** dan dipertahankan melewati penulisan rootfs. Detail lengkap
dan alasan penyimpangan dari rencana awal ada di
[`DESIGN-TIER4-VENDOR-FROM-DEVICE.md`](DESIGN-TIER4-VENDOR-FROM-DEVICE.md) §11.

**Bentuk paket:** rootfs penuh **minus** `system/workdir/**` (1054 entri dibuang,
0 entri ditambahkan, 0 berkas lain berubah — dibuktikan dengan membandingkan
daftar anggota tar), plus `firmware/vendor-from-device.json` yang menyatakan
`{"base":"device","vendor_tree":"system/workdir","require":[…]}`. Kehadiran
berkas itu yang memilih jalur vendor-from-device; digest-nya ikut diverifikasi
karena ia menentukan bagaimana partisi ditulis.

**Cara kerja di perangkat:** sebelum menghapus isi partisi, installer **mengganti
nama** `/mnt/sys/system/workdir` → `/mnt/sys/.clova-vendor` (rename di dalam
filesystem yang sama; pohon ± 48 MB tidak muat di tmpfs sesi RAM boot), lalu
`rm -rf /mnt/sys/*` (tidak mencocokkan berkas titik, jadi pohon itu selamat),
menulis rootfs baru, dan mengembalikannya. Bila proses terputus di antara park dan
restore, jalankan ulang melekat sendiri: pohon yang tertinggal di
`.clova-vendor` dipulihkan lebih dulu, sehingga percobaan kedua berhasil alih-alih
menolak.

**Gerbang sebelum menulis:** tiga berkas yang benar-benar dibaca rantai boot
diperiksa lebih dulu — `evn_amlogic.sh`, `misc/config`, `lib/alsa/alsa.conf`
(di-source/di-salain oleh `/etc/init.d/S05linkplay.sh` → `evn_amlogic.sh`). Bila
salah satu tidak ada: `VENDOR_TREE_MISSING:<path>` dan update **berhenti sebelum
menulis NAND**. Setelah penulisan, ketiganya diperiksa ulang
(`VENDOR_TREE_LOST:<path>`) supaya restore yang gagal senyap tertangkap sebelum
reboot. Daftar `require` **di-hardcode di installer**, bukan dibaca dari manifest
yang bisa diubah; gerbang rilis memastikan manifest dan daftar di installer sama.

**Batas yang diketahui:** Tier 4 **hanya untuk Update Firmware**. Perangkat yang
pohonnya sudah hilang tidak punya apa pun untuk dipertahankan, jadi Fresh Install
ditolak untuk paket Tier 4 (dengan penjelasan) alih-alih mem-flash rootfs tanpa
firmware vendor. Pada perangkat yang sudah di-flash Tier 2, pohon yang
dipertahankan adalah pohon hasil prune (94 entri) — tetap boot karena ketiga
berkas `require` ada di sana.

**Bukti gerbang rilis:**

| paket | tier | installer | hasil |
|---|---|---|---|
| `rc121t4/…-Windows-x64.zip` | 1 | `5d89d5f2…` | PASSED |
| `rc121t4/…-Windows-x64-tier4.zip` | 4 | `5d89d5f2…` | PASSED |
| `rc121t23/…-Windows-x64-tier2.zip` | 2 | `bcfdfdcc…` | PASSED |

Artefak Tier 4 (di luar repo, `/home/minji/clova-v12/rc121t4/`):

| Artefak | SHA-256 |
|---|---|
| `ClovaXiaozhiInstaller.exe` (jalur Tier 1 **dan** Tier 4) | `5d89d5f291fcd706b948117d2578fbb89597e4989f067c9c81a86bd23510c676` |
| Tier 1 — `Clova-Xiaozhi-v1.2.1-Windows-x64.zip` | `8668f1957a5910bee6113436bdc8e280d73e5635c24030cf57fac2211115b218` |
| Tier 4 — `…-Windows-x64-tier4.zip` | `77f4d4e20676a126625b4e2ad4b1c6c1456bd83b2edd3a847828f8b04bae6be6` |
| `ClovaInstallerCLI.exe` | `13a7600ea9b23b83b6f6eb712fc1428b9c711cfecd6ad4803fd305e5a23f282d` |

Pemeriksaan silang Tier 4 vs Tier 1 yang sudah lulus hardware: rantai boot
**byte-identik** (`2aaa1af5…` dtb, `7f1447e6…` vmlinuz, `d67b9978…` initrd),
berkas proyek utuh (klien, model, prompt suara, `clova-release`, `S99xiaozhi`),
ketiga rahasia vendor tetap absen, dan `.exe` identik di kedua paket.

**Baseline pra-flash Clova #2** (read-only lewat SSH LAN, 2026-12-15, tidak ada
tulis NAND, tidak ada restart) — pembanding untuk verifikasi sesudah flash:

| hal | nilai |
|---|---|
| entri `/system/workdir` | 95 (9 dir + 86 berkas) |
| ukuran | 368 kB |
| `evn_amlogic.sh` / `misc/config` / `lib/alsa/alsa.conf` | ADA (556 B / 578 B / 9.092 B) |
| `/mnt/sys/.clova-vendor` | tidak ada ✅ |
| `CLOVA_VERSION` | `"1.2.1"` |
| `mtd4` | `d0558d42798acb90…` |
| rootfs terpakai | 46.540 / 95.992 kB (48%) |
| klien | `a94e89e67ee33a4d…` |

Sesudah flash, angka-angka ini harus sama (atau lebih, tidak kurang), dan
`/mnt/sys/.clova-vendor` harus tetap tidak ada — itu bukti restore berhasil, bukan
sekadar tidak error.

## Langkah berikutnya

1. ✅ **Tier 2 ter-flash, tiga cold boot, dan lulus** (2026-12-15) — identitas,
   aktivasi, Wi-Fi, konfigurasi, dan fungsi semua utuh; lihat bagian "Uji Tier 2
   di Clova #2". Penyimpanan 85% → 48%, RAM bebas 9 MB → 31 MB. Dibekukan sebagai
   baseline stabil + citra rollback di `/home/minji/clova-v12/rc121-t2-frozen/`.
2. **Uji hardware Tier 4 di Clova #2** (butuh USB + UAC di desktop pemilik):
   Update Firmware dengan paket Tier 4, lalu verifikasi read-only bahwa
   `/system/workdir` kembali utuh, klien mulai seperti biasa, dan tidak ada
   regresi fungsi. Rollback: paket beku Tier 2 di atas.
3. Tutup temuan G–K di [`BACKLOG-v1.2.1.md`](BACKLOG-v1.2.1.md) sebelum publikasi apa pun.
4. Putuskan nasib 3 GitHub Release lama yang memuat kunci vendor — **belum ada penghapusan**.
5. Bila lulus dan disetujui pemilik: terbitkan GitHub Release v1.2.1, lalu sinkronkan `main` dengan menyimpan dokumen yang relevan.

## Aturan yang masih berlaku

- Tidak ada Fresh Install atau tulis NAND tanpa persetujuan.
- Jangan menyalin kunci SSH perangkat; jalur kunci dan `known_hosts` tetap dapat dikonfigurasi.
- Fitur stabil tidak diubah: FOLLOWUP VAD, MIC_GAIN, Bluetooth, provisioning Wi-Fi, kata pemicu.
- Aktivasi Clova #1 dan #2 tetap ada.
