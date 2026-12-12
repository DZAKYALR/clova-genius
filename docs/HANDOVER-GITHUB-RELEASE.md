# Handover — menyiapkan GitHub Release v1.1 (untuk Dot)

Dokumen ini adalah instruksi mandiri untuk menyiapkan **GitHub Release v1.1**
setelah **regresi final dikonfirmasi**. Ikuti urutannya; jangan melompat.

Baca dulu: [`ARCHITECTURE.md`](ARCHITECTURE.md) ·
[`SAFETY_RULES.md`](SAFETY_RULES.md) ·
[`TEST_MATRIX.md`](TEST_MATRIX.md)

---

## 0. Syarat mulai — jangan mulai sebelum semua ini benar

| Syarat | Cara memeriksa |
| --- | --- |
| Regresi final di perangkat **dikonfirmasi pemilik** | pernyataan eksplisit dari pemilik |
| Audit paket lulus 39/39 di folder **dan** zip | `python3 scripts/audit_release_package.py <target>` → `[AUDIT] PASSED` |
| Installer di paket byte-reproducible | build ulang dari clone bersih tag → hash sama |
| Zip byte-reproducible | zip ulang dengan recipe deterministik → hash sama |
| Tag firmware beku **tidak dipindah** | `git rev-parse v1.1-clova1-final-20261212` = `30aa504…` |
| Branch sudah di-push, tanpa force | `git status` bersih, lokal == remote |

Bila salah satu belum benar: **berhenti** dan laporkan. Jangan "memperbaiki" paket
dengan mengubah firmware — firmware v1.1 **beku**.

---

## 1. Artefak yang dirilis

| Berkas | Ukuran | SHA256 |
| --- | --- | --- |
| `Clova-Xiaozhi-v1.1-Windows-x64.zip` | 102 894 274 B | `a1a74594d57be7aa35af3f7ff2339634b0c3888e04d3c1e8a83b3d1c5bab8e30` |
| `Clova-Xiaozhi-v1.1-Windows-x64.zip.sha256` | — | berisi hash di atas |

**Hanya dua aset** yang diunggah — sama seperti rilis v1.0. Isi zip (installer,
firmware, driver, dokumen, lisensi) tidak diunggah terpisah.

> **Catatan kecil:** salinan paket di PC pengujian
> (`D:\ESP-PROJECTS\Clova-Speaker\Clova-Xiaozhi-v1.1-Windows-x64\`) perlu
> menyegarkan dua berkas teks — `RELEASE-NOTES-v1.1.md` dan `README-WINDOWS.txt` —
> karena keduanya diperbarui setelah salinan itu dibuat (status pengujian fisik
> ditambahkan). **Installer-nya tidak berubah** (`464a8a5a…`), jadi tidak ada
> pembangunan ulang yang diperlukan.

Isi zip:

```
Clova-Xiaozhi-v1.1-Windows-x64/
├── ClovaXiaozhiInstaller.exe        7 556 608 B  464a8a5aff3c891312e6ec01083ebbc0189c2e7a443c62676ab68f040c7f578a
├── README-WINDOWS.txt
├── RELEASE-NOTES-v1.1.md
├── LICENSES.txt
├── drivers/zadig-2.9.exe
└── firmware/
    ├── SHA256SUMS.txt
    ├── clova-128m-final.dtb
    ├── vmlinuz-6.12.32-current-meson64
    ├── initrd-clova-installer.cpio.gz
    └── clova-xiaozhi-v1.1-rootfs.tar.gz   74 981 862 B  83b6e6e8544bc280ef66e0342bcb13c64073e9574d04f1d046842fa934bfdbe1
```

---

## 2. Commit & tag rilis

Branch: `dev/v1.1-clova1-wifi-ap-20261212`

Buat tag rilis **`v1.1`** menunjuk **HEAD branch saat Anda mulai**:

```sh
git fetch origin
TAG_COMMIT=$(git rev-parse origin/dev/v1.1-clova1-wifi-ap-20261212)
git tag -a v1.1 "$TAG_COMMIT" -m "Clova Xiaozhi Edition v1.1"
git push origin v1.1
```

HEAD branch saat handover ini ditulis adalah `c38b225` (commit dokumen; handover
ini sendiri menambah satu commit dokumen setelahnya). Yang penting bukan angka
itu, melainkan **dua bukti** ini — jalankan keduanya dengan `$TAG_COMMIT`:

```sh
# 1. Firmware tidak berubah sejak pembekuan:
git diff --name-only 30aa504 "$TAG_COMMIT" -- core-firmware/ optional-integrations/
# (harus kosong)

# 2. Installer tidak berubah sejak perbaikan keempat:
git diff --name-only 153b473 "$TAG_COMMIT" -- windows-installer/
# (harus kosong)
```

Bila keduanya kosong, rootfs di paket ini **identik** dengan firmware yang
dibekukan dan diuji di Clova #1, dan installer di paket ini **byte-identical**
dengan yang dibangun dari `153b473`. Bila **salah satu tidak kosong**: berhenti,
bangun ulang installer, jalankan audit paket, dan bandingkan hasilnya dengan
`464a8a5a…` sebelum melanjutkan.

**Jangan** memindahkan tag `v1.1-clova1-final-20261212`, dan jangan membuat tag
`v1.1` menunjuk commit yang tidak memuat installer yang ada di paket — yaitu
commit mana pun sebelum `153b473`, atau commit yang mengubah
`windows-installer/` setelahnya.

---

## 3. Draft teks release

Judul: **Clova Xiaozhi Edition v1.1**

````markdown
## Clova Xiaozhi Edition v1.1 · Windows x64

Paket v1.1 berisi installer EXE, firmware v1.1, driver WinUSB (Zadig),
`README-WINDOWS.txt`, release notes, dan lisensi. Untuk **LINE Clova ON+
NL-S300KRL** dan **Windows 10/11 64-bit**.

### Yang baru di v1.1

- **Suara Dewi untuk notifikasi Bluetooth** — masuk/keluar mode Bluetooth serta
  ponsel terhubung/terputus diucapkan, bukan sekadar bunyi bip.
- **Chime startup + sapaan Dewi** — "Selamat datang. Perangkat siap digunakan."
- **Provisioning Wi-Fi lewat captive portal** — tahan Mute, sambungkan ponsel ke
  hotspot `Clova-Setup-xxxx`, isi SSID dan sandi. Portal juga bisa mengubah
  **Server OTA** dan **Kata pemicu**.
- **Pilihan kata pemicu Alexa / Jarvis** — dari portal **dan** dari installer.
  Tanpa flash ulang, tanpa mengetik ulang sandi Wi-Fi, tanpa aktivasi ulang.

### Perbaikan pada paket ini

Empat bug ditemukan saat menguji installer di perangkat kedua dan semuanya sudah
diperbaiki. Perbaikan **murni di installer** — firmware tidak disentuh:

1. "Test RAM Boot Only" melaporkan kegagalan padahal sesi RAM sehat.
2. Gerbang ECC tidak menemukan backup yang seharusnya diterima, sehingga semua
   mode tulis diblokir.
3. Menyimpan konfigurasi membuat backup yang sah tampak seperti kerusakan baru.
4. Backup terverifikasi dari perangkat yang sama ditolak sebagai "milik perangkat
   lain" (penanda identitas memakai dump `mtd0` yang tidak reproducible).

Rincian lengkap beserta buktinya ada di `RELEASE-NOTES-v1.1.md` di dalam paket.

### Instalasi

1. Unduh ZIP dan berkas `.sha256`. Cocokkan hasil
   `Get-FileHash .\Clova-Xiaozhi-v1.1-Windows-x64.zip -Algorithm SHA256` dengan
   checksum di bawah, lalu ekstrak **seluruh** ZIP. Jangan pisahkan EXE dari folder
   `firmware` dan `drivers`.
2. Ikuti `README-WINDOWS.txt` untuk menghubungkan Clova lewat kabel USB data dan,
   jika perlu, memasang WinUSB **hanya** pada perangkat Clova ber-ID `1B8E:C003`.
   Jangan memilih perangkat USB lain.
3. Jalankan **Test RAM Boot Only** dulu. Sesi RAM dinyatakan **siap** terpisah dari
   hasil audit ECC NAND: peringatan ECC **bukan** kegagalan RAM Boot. Bila WinUSB,
   RNDIS, atau SSH gagal, berhenti.
4. Sebelum **Fresh Install**, isi kolom "Folder Backup / Restore" dan biarkan
   installer membuat backup original terverifikasi SHA256. Jangan cabut USB selama
   penulisan. Untuk aktivasi, gunakan akun Xiaozhi Anda sendiri.

### Batas v1.1

- **Mode `Update Firmware` dan `Restore Original` belum diuji di hardware.** Pakai
  dengan hati-hati dan simpan backup Anda.
- **Clova #2 tidak diuji dengan paket rilis ini** (hanya dipakai untuk menguji
  installer pada build antara).
- Kata pemicu **Jarvis** masih lebih sulit dipanggil daripada **Alexa**; Alexa
  tetap menjadi bawaan. Peningkatan sensitivitas Jarvis adalah pekerjaan v1.2.
- Belum ada model kata pemicu publik untuk "Jason".

### SHA-256 ZIP

```text
a1a74594d57be7aa35af3f7ff2339634b0c3888e04d3c1e8a83b3d1c5bab8e30  Clova-Xiaozhi-v1.1-Windows-x64.zip
```
````

Sesuaikan tautan/bahasa bila perlu, tetapi **jangan** menghapus bagian "Batas v1.1"
— itu bagian yang membuat klaim rilis jujur.

---

## 4. Langkah publikasi

```sh
# 1. Tag (lihat §2)
git fetch origin
TAG_COMMIT=$(git rev-parse origin/dev/v1.1-clova1-wifi-ap-20261212)
git tag -a v1.1 "$TAG_COMMIT" -m "Clova Xiaozhi Edition v1.1"
git push origin v1.1

# 2. Buat release + unggah dua aset
gh release create v1.1 \
  --title "Clova Xiaozhi Edition v1.1" \
  --notes-file <draft-dari-§3> \
  "release-staging/Clova-Xiaozhi-v1.1-Windows-x64.zip" \
  "release-staging/Clova-Xiaozhi-v1.1-Windows-x64.zip.sha256"

# 3. Verifikasi
gh release view v1.1 --json tagName,name,assets
```

Sebelum publikasi, verifikasi ulang bahwa berkas yang diunggah benar-benar yang
diaudit:

```sh
sha256sum release-staging/Clova-Xiaozhi-v1.1-Windows-x64.zip
cat release-staging/Clova-Xiaozhi-v1.1-Windows-x64.zip.sha256
```

Keduanya harus `a1a74594d57be7aa35af3f7ff2339634b0c3888e04d3c1e8a83b3d1c5bab8e30`.

---

## 5. Yang tidak boleh dilakukan

- **Jangan** mengubah, membangun ulang, atau "memperbarui" firmware. Firmware v1.1
  beku.
- **Jangan** mengunggah aset selain dua berkas di §1.
- **Jangan** memindahkan tag `v1.1-clova1-final-20261212`.
- **Jangan** `git push --force` ke `main`/`master`.
- **Jangan** menyentuh Clova #1 atau Clova #2.
- **Jangan** menyatakan `Update Firmware` / `Restore Original` sudah teruji.
- **Jangan** menghapus bagian keterbatasan dari release notes.

---

## 6. Checklist akhir

- [ ] regresi final dikonfirmasi pemilik
- [ ] `audit_release_package.py` 39/39 pada folder **dan** zip
- [ ] installer byte-reproducible dari clone bersih
- [ ] zip byte-reproducible dengan recipe deterministik
- [ ] `git diff --name-only 30aa504 <tag> -- core-firmware/` kosong
- [ ] `git diff --name-only 153b473 <tag> -- windows-installer/` kosong
- [ ] tag `v1.1` dibuat di HEAD branch dan di-push
- [ ] dua aset terunggah dan hash-nya cocok
- [ ] release notes memuat bagian "Batas v1.1"
- [ ] tag firmware beku masih `30aa504…`
