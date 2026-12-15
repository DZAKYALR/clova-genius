# Checkpoint v1.2.1 — RC siap, belum diterbitkan

Tanggal: 2026-12-15.

## Keadaan

| Hal | Nilai |
|---|---|
| Branch kerja | `dev/v1.2.1-ux-compatibility` @ `2d2b0d2` |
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
