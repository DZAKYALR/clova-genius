# Release v1.2.1 — Laporan Uji (Release Candidate)

Tanggal: 2026-12-15. Branch: `dev/v1.2.1-ux-compatibility`. Baseline: `v1.2` (`96916c8`).
Status: **release candidate, belum diterbitkan.** Menunggu uji perangkat nyata dan persetujuan pemilik.

## Artefak

| Artefak | SHA-256 |
|---|---|
| Klien ARM64 `clova-xiaozhi-v2` | `406a61f218876d24bc90307367aaa76c269d133991d887da3d2eb1a3f61e9e3d` |
| Installer `ClovaXiaozhiInstaller.exe` | `ebf76312fcb9817113cf54d99a025a55491483ea7e28f3103166b51884635ba2` |
| Paket `Clova-Xiaozhi-v1.2.1-Windows-x64.zip` | `b50990bb5796d1859a1af4d224cf6d709f5078f8bb7161385eba99f9c8ff9470` |

## Reproduksibilitas

- Klien dibangun dua kali: digest identik (`406a61f2…`).
  `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false -ldflags="-s -w"`.
- Installer dibangun dua kali: digest identik (`ebf76312…`).
  `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags="-H=windowsgui -s -w"`.
- Paket dibangun dari ZIP dasar terverifikasi (SHA-256 `a28edf96…`) dengan timestamp tetap; dibangun dua kali, ZIP identik byte-per-byte.

## Hasil uji otomatis

| Uji | Hasil |
|---|---|
| Klien: seluruh paket `go test ./...` | PASS |
| Klien: perakitan audio aktivasi (digit, jeda, kode non-digit, kode kosong, perintah ulang) | PASS (3) |
| Installer: seluruh paket `go test ./...` | PASS |
| Installer: `PreferredHostIP` tanpa IP tetap | PASS |
| Installer: `ActivationStatusText` | PASS |
| Installer: kondisi diagnostik USB Boot Mode (5 kondisi + panduan) | PASS |
| Installer: larangan ketergantungan ssh/scp/plink | PASS |
| `go vet` Windows amd64 | bersih |
| Audit paket rilis | **PASS, 46 pemeriksaan** |
| Installer menemukan rootfs & memverifikasi SHA256SUMS dari paket nyata | PASS |

## Audit paket (46 pemeriksaan, semua PASS)

Mencakup: tata letak ZIP, PE64, versi tertanam v1.2.1 dan bukan v1.0, pola nama rootfs,
rantai boot identik dengan v1.0 yang teruji perangkat, checksum firmware, 2.137 entri rootfs
tanpa duplikat, model Alexa/Jarvis + cutoff 0,9, mesin KWS polos, pengelola Wi-Fi teruji,
klien v1.2.1, pembacaan kode aktivasi lokal, supervisor S99xiaozhi, berkas pribadi tidak ada,
`CLOVA_VERSION="1.2.1"`, dua kata pemicu, preset EQ terkunci, 16 prompt Wi-Fi 48 kHz stereo,
serta klaim baru v1.2.1: SSH native, tombol Salin Kode/xiaozhi.me, diagnostik USB Boot Mode,
tanpa IP tetap.

## Perbandingan rootfs v1.2 → v1.2.1

2.137 entri, **hanya 2 berubah**: `usr/local/bin/clova-xiaozhi-v2` dan `etc/clova-release`.
Rantai boot, model, pengelola Wi-Fi, prompt, dan preset EQ tidak berubah.

## Belum diuji (batasan jujur)

- Kualitas akustik pembacaan kode aktivasi di speaker fisik.
- Pemasangan penuh Windows → NAND (warisan v1.2).
- Retry STA Wi-Fi berjenjang + backoff OTA (ide upstream, belum diadopsi).

Tidak ada flash, tulis NAND, atau reboot perangkat selama pengujian ini.
