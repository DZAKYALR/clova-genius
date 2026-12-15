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

## Langkah berikutnya

1. Uji perangkat nyata: dengar pembacaan kode aktivasi (volume, kejelasan, jeda), lalu tombol O mengulang kode.
2. Uji jalur installer: Deteksi LAN → Cek Status & Aktivasi → Salin Kode → Buka xiaozhi.me.
3. Bila lulus dan disetujui pemilik: terbitkan GitHub Release v1.2.1, lalu sinkronkan `main` dengan menyimpan dokumen yang relevan.
4. Item yang belum dikerjakan ada di [`BACKLOG-v1.2.1.md`](BACKLOG-v1.2.1.md).

## Aturan yang masih berlaku

- Tidak ada Fresh Install atau tulis NAND tanpa persetujuan.
- Jangan menyalin kunci SSH perangkat; jalur kunci dan `known_hosts` tetap dapat dikonfigurasi.
- Fitur stabil tidak diubah: FOLLOWUP VAD, MIC_GAIN, Bluetooth, provisioning Wi-Fi, kata pemicu.
- Aktivasi Clova #1 dan #2 tetap ada.
