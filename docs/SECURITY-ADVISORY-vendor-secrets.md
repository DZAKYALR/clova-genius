# Security Advisory — Material Rahasia Vendor dalam Aset Rilis

**ID (usulan):** GHSA-xxxx-xxxx-xxxx — *belum diterbitkan, menunggu persetujuan pemilik*
**Tanggal siap:** 2026-12-15
**Tingkat:** Rendah–Sedang (material vendor, bukan data pengguna)
**Status:** Perbaikan tersedia (v1.2.1). Aset lama belum ditarik.

> Dokumen ini adalah **draf siap terbit**. Belum ada yang dipublikasikan ke GitHub.

---

## Ringkasan

Aset rilis Windows dari proyek ini (v1.0, v1.1.0-rc2, v1.2) memuat
`firmware/*-rootfs.tar.gz` yang berisi pohon firmware bawaan perangkat **apa
adanya**, termasuk **tiga berkas rahasia milik vendor**:

| Berkas | Isi |
|---|---|
| `system/workdir/misc/stunnel.pem` | kunci privat TLS (`-----BEGIN PRIVATE KEY-----`) |
| `system/workdir/ble_local_keys` | kunci lokal BLE (64 B) |
| `etc/dhcpcd.secret` | secret dhcpcd (192 B) |

Ketiganya diwarisi dari rootfs vendor dan **byte-identik** di semua rilis.

## Dampak

- Kunci-kunci ini **milik vendor** (LG / Naver / LinkPlay Technology Inc.),
  **bukan** kredensial pengguna. Tidak ada sandi Wi-Fi, token aktivasi Xiaozhi,
  kunci SSH pengguna, atau pasangan Bluetooth yang ikut terbit.
- Proyek ini **tidak memakai** kunci tersebut: `stunnel` dan `bsa_server` tidak
  pernah dijalankan oleh gambar ini, dan gambar ini memakai `udhcpc`, bukan
  `dhcpcd`. Tumpukan cloud LG tempat kunci itu berfungsi tidak dipakai.
- Lisensi vendor terkait sudah **kedaluwarsa 2019-07-06**, sehingga kemungkinan
  kunci sudah tidak berlaku di sisi vendor.
- **Namun:** kunci privat yang sudah terbit harus dianggap **bocor**. Siapa pun
  yang mengunduh paket dapat memakainya terhadap layanan vendor yang (mungkin)
  masih hidup.

## Versi terdampak

| Tag | Terbit | Unduhan aset (2026-12-15) |
|---|---|---|
| `v1.2` | 2026-12-14 | 17 |
| `v1.1.0-rc2` | 2026-12-13 | 5 |
| `v1.0` | 2026-12-12 | 15 |

**Total 37 unduhan.**

## Versi yang diperbaiki

**v1.2.1** — ketiga berkas dibuang dari jalur rilis, dan gerbang rilis menolak
paket yang masih memuatnya. Lihat [`SANITIZATION-AUDIT.md`](SANITIZATION-AUDIT.md).

## Mitigasi untuk pengguna

1. Pakai rilis **v1.2.1 atau lebih baru**.
2. Jika Anda pernah mengunduh aset v1.0–v1.2, **jangan** pakai kunci apa pun dari
   dalamnya, dan jangan menerbitkannya kembali.
3. Tidak ada tindakan lain yang diperlukan: paket lama tetap berfungsi, karena
   kunci itu tidak dipakai oleh perangkat.

## Kredit

Ditemukan oleh audit provenance internal (`docs/BASE-FIRMWARE-PROVENANCE-AUDIT.md`)
atas permintaan pemilik proyek.

---

# Rencana Penarikan / Penanganan Aset Rilis Lama

**Tidak ada langkah di bawah ini yang dijalankan tanpa persetujuan pemilik.**
Setiap langkah destruktif ditandai.

## Prinsip

1. **Kunci yang sudah terbit tetap bocor** meski asetnya dihapus. Yang mengurangi
   risiko adalah berhenti menerbitkannya dan memberi tahu pengguna, bukan
   menghapus bukti.
2. **Menghapus aset memutus tautan dan digest yang sudah beredar** tanpa
   manfaat keamanan yang sepadan. Karena itu opsi "hapus" ditempatkan paling
   akhir.
3. **Jangan pernah menimpa aset lama.** Menimpa membuat `.sha256` yang sudah
   dibagikan tidak lagi cocok, dan membuat verifikasi pengguna gagal tanpa
   penjelasan.

## Tahapan

| Fase | Tindakan | Destruktif? | Butuh |
|---|---|---|---|
| **F1** | Terbitkan Security Advisory (bagian atas dokumen ini) sebagai GitHub Security Advisory atau isu terpaku | tidak | persetujuan pemilik |
| **F2** | Sunting deskripsi ketiga release: tambahkan catatan bahwa aset memuat material vendor yang bocor, dan tautkan ke advisory + v1.2.1 | tidak | persetujuan pemilik |
| **F3** | Tambahkan berkas `SECURITY.txt` di rilis v1.2.1 yang menunjuk ke advisory | tidak | rilis v1.2.1 |
| **F4** | Tandai release lama sebagai *outdated* (bukan dihapus) agar pengguna baru memilih v1.2.1 | tidak | persetujuan pemilik |
| **F5** | **Opsional:** terbitkan aset build ulang bertanda `-sanitized` untuk v1.0/v1.1/v1.2 **tanpa menimpa** aset lama | tidak (penambahan) | persetujuan pemilik |
| **F6** | **Opsional & paling akhir:** hapus aset lama | **ya** | persetujuan eksplisit + alasan tertulis |

## Yang **tidak** akan dilakukan

- Menghapus atau memindahkan tag `v1.0`, `v1.1.0-rc2`, `v1.2`.
- Menimpa aset yang sudah ada.
- Menulis ulang riwayat git (rahasia tidak pernah masuk ke git — lihat
  [`GITHUB-RELEASES-REMEDIATION.md`](GITHUB-RELEASES-REMEDIATION.md) §2).

## Pencegahan agar tidak terulang

Gerbang rilis `windows-installer/scripts/audit_release_package.py` kini:

- menolak paket yang masih memuat salah satu dari tiga berkas rahasia;
- **memindai setiap berkas termasuk ELF** untuk blok kunci privat PEM yang utuh
  (header + badan base64 + footer), sehingga konstanta header OpenSSL di
  pustaka vendor tidak dianggap kunci;
- mematok jumlah entri pohon vendor untuk menangkap penukaran biner vendor.

Gerbang yang sama berlaku di `core-firmware/builder/build_public_rootfs.py`.
Keduanya punya `--self-test` yang membuktikan guard-nya menyala.
