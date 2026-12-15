# Audit Paket GitHub Releases & Rekomendasi Penanganan

Tanggal: 2026-12-15. Lingkup: seluruh GitHub Release yang sudah terbit di
`bapul-droid/clova-genius`, dan rekomendasi penanganan aset yang terdampak
temuan rahasia vendor.

**Tidak ada release, tag, atau aset yang dihapus atau diubah oleh audit ini.**
Dokumen ini hanya rekomendasi; setiap tindakan destruktif menunggu persetujuan
pemilik.

---

## 1. Release yang sudah terbit

Diambil langsung dari GitHub API (`/repos/bapul-droid/clova-genius/releases`):

| Tag | Terbit | Prerelease | Aset | Ukuran | Unduhan |
|---|---|---|---|---|---|
| `v1.2` | 2026-12-14 | tidak | `Clova-Xiaozhi-v1.2-Windows-x64.zip` | 102.996.116 B | **17** |
| `v1.1.0-rc2` | 2026-12-13 | ya | `Clova-Xiaozhi-v1.1-Windows-x64.zip` | 102.998.011 B | **5** |
| `v1.0` | 2026-12-12 | tidak | `Clova-Xiaozhi-v1.0-Windows-x64.zip` | 92.903.695 B | **15** |

Masing-masing juga menerbitkan berkas `.zip.sha256` pasangannya.

Verifikasi lokal: aset `v1.0` = `cb295f12…` (sama dengan
`/mnt/d/ESP-PROJECTS/Clova-Xiaozhi-v1.0-Windows-x64.zip`); aset `v1.1.0-rc2` =
`a28edf96…` (sama dengan `win12/base.zip`, folder puncak
`Clova-Xiaozhi-v1.1-Windows-x64`).

**Total 37 unduhan** aset yang memuat material rahasia vendor.

---

## 2. Tingkat keterdampakan

Setiap paket di atas memuat `firmware/*-rootfs.tar.gz` yang berisi pohon firmware
vendor apa adanya, termasuk **tiga berkas rahasia**:

| Berkas | Isi | Terbit di |
|---|---|---|
| `system/workdir/misc/stunnel.pem` | `-----BEGIN PRIVATE KEY-----` (kunci privat TLS vendor) | v1.0, v1.1.0-rc2, v1.2 |
| `system/workdir/ble_local_keys` | kunci lokal BLE vendor (64 B) | v1.0, v1.1.0-rc2, v1.2 |
| `etc/dhcpcd.secret` | secret dhcpcd (192 B) | v1.0, v1.1.0-rc2, v1.2 |

Ketiganya **byte-identik** di semua rilis — diwarisi apa adanya dari rootfs
vendor, bukan dibuat proyek ini.

### Penilaian risiko

| Aspek | Penilaian |
|---|---|
| Apakah ini kunci **pengguna**? | **Tidak.** Semuanya milik vendor (LG/Naver/LinkPlay), bukan kredensial perangkat pengguna. Tidak ada token aktivasi, sandi Wi-Fi, atau kunci SSH pengguna yang terbit. |
| Apakah kunci ini masih dipakai? | **Tidak oleh proyek ini.** `stunnel` dan `bsa_server` tidak pernah dijalankan; gambar ini memakai `udhcpc`, bukan `dhcpcd`. Tumpukan cloud LG tidak dipakai. |
| Apakah kunci masih berlaku di sisi vendor? | Tidak diketahui; lisensi vendor terkait sudah **kedaluwarsa 2019-07-06**. |
| Dampak praktis | **Rendah**, tetapi bukan nol: kunci privat yang sudah terbit harus dianggap bocor. Siapa pun yang mengunduh paket dapat memakainya terhadap layanan vendor yang (mungkin) sudah mati. |

Kesimpulan: ini **kebocoran material vendor**, bukan kebocoran data pengguna.
Prioritasnya adalah mencegah pengulangan dan berhenti menerbitkannya — bukan
kepanikan.

### Apakah repo git terdampak?

**Tidak.** Tidak ada berkas rahasia, arsip, atau `.zip` yang di-commit
(`git ls-files` bersih dari `*.zip`, `*.tar.gz`, `*.bin`, `stunnel*`,
`ble_local_keys`, `dhcpcd.secret`). Rahasia itu hanya ada di dalam **aset rilis**,
bukan di riwayat git.

---

## 3. Rekomendasi penanganan

Diurutkan dari yang paling mendesak. **Tidak ada yang dijalankan tanpa
persetujuan pemilik.**

| # | Tindakan | Dampak | Butuh |
|---|---|---|---|
| 1 | **Terbitkan catatan keamanan** (GitHub Security Advisory atau isu terpaku) yang menyatakan bahwa aset v1.0–v1.2 memuat material rahasia vendor yang harus dianggap bocor, dan bahwa kunci itu tidak boleh dipakai ulang. | transparansi; tidak mengubah aset | persetujuan pemilik |
| 2 | **Perbaiki deskripsi ketiga release** agar menunjuk ke catatan di atas dan ke rilis tersanitasi berikutnya. | tidak mengubah byte aset | persetujuan pemilik |
| 3 | **Biarkan aset lama tetap ada** (jangan hapus). Pengguna yang sudah mengunduh tidak kehilangan apa pun, dan riwayat tetap utuh. | nol | — |
| 4 | **(Opsional) Ganti aset** dengan build ulang tersanitasi bertanda jelas, mis. `…-v1.2-sanitized.zip`. **Jangan timpa aset lama** — timpa-menimpa membuat digest yang sudah beredar tidak lagi cocok. | sedang | persetujuan pemilik |
| 5 | **Jangan terbitkan rilis v1.2.1** sebelum `audit_release_package.py` lulus. | kebijakan | — |
| 6 | **Jangan tandai ulang / hapus tag lama.** Tag `v1.0`, `v1.1.0-rc2`, `v1.2` tetap seperti semula. | nol | — |

**Mengapa tidak sekadar menghapus aset lama?** Menghapus akan memutus setiap
tautan dan digest yang sudah dibagikan, tanpa menghilangkan fakta bahwa berkas
itu sudah diunduh 37 kali. Kunci yang sudah terbit tetap bocor meski asetnya
dihapus. Yang benar-benar mengurangi risiko adalah berhenti menerbitkannya
(selesai di v1.2.1) dan memberi tahu pengguna.

---

## 4. Pencegahan permanen

Gerbang rilis baru (`windows-installer/scripts/audit_release_package.py`) menolak
paket yang:

- masih memuat salah satu dari tiga berkas rahasia Tier 1;
- memuat penanda kunci privat di berkas teks mana pun (berkas ELF dilewati agar
  konstanta OpenSSL di pustaka vendor tidak jadi positif palsu);
- jumlah entri `system/workdir/` tidak sesuai patokan (menangkap penukaran
  biner vendor).

Gerbang yang sama juga berlaku pada `core-firmware/builder/build_public_rootfs.py`
(`should_skip()` membuang, `verify_output()` menolak, `--self-test` membuktikan
guard-nya menyala).

**Bukti:** paket v1.2 tersanitasi **lulus 52 pemeriksaan**; paket RC1 lama
**ditolak dengan 5 kegagalan**. Rincian di
[`SANITIZATION-AUDIT.md`](SANITIZATION-AUDIT.md).

---

## 5. Catatan

- Seluruh pemeriksaan di dokumen ini **baca-saja** terhadap API GitHub dan
  artefak lokal. Tidak ada release, tag, atau aset yang disentuh.
- Angka unduhan diambil pada 2026-12-15 dan akan bertambah.
- Untuk mengulang: `curl -sS https://api.github.com/repos/bapul-droid/clova-genius/releases`,
  lalu bandingkan `firmware/*-rootfs.tar.gz` tiap aset dengan daftar
  `VENDOR_SECRETS` di `audit_release_package.py`.
