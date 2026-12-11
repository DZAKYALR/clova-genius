# Pemulihan Clova ON+ #2 ke Firmware Stabil v1.0

Prosedur pemulihan satu unit Clova ON+ (sebutan **Clova #2**) dari build eksperimen
kembali ke firmware rilis stabil **v1.0**, **tanpa full flash**, sambil mempertahankan
identitas perangkat dan aktivasi Xiaozhi.

> Ruang lingkup: hanya mengganti berkas yang berbeda dari rilis v1.0. Unit lain
> (Clova #1, Minji, K10, Mochi) **tidak** disentuh.

---

## 1. Prinsip

- **Perubahan minimum.** Diff penuh rootfs live vs rootfs rilis v1.0 dihitung dulu;
  hanya berkas yang berbeda isi yang diganti.
- **Read-only first.** Audit dan backup dilakukan lewat node MTD read-only
  (`/dev/mtdXro`) dan parser UBI offline — tanpa `ubiattach` — sebelum menyentuh NAND.
- **Identitas dipertahankan.** `device_id`, `client-id`, `device_name`, dan
  konfigurasi Wi-Fi tidak pernah ditimpa.
- **Bukan full flash.** Flash ulang penuh hanya dipakai bila penggantian berkas tidak cukup.

## 2. Ringkas langkah

1. **Kenali unit.** Konfirmasi MAC target (jangan tertukar antar unit) via RAM boot:
   `cat /sys/class/net/wlan0/address` dan `cat /etc/xiaozhi/device_id`.
2. **Audit read-only.** Muat driver NAND read-only, lalu jalankan audit O_RDONLY
   (bad block, header EC UBI, ECC) pada `mtd0..mtd3`. Catat ECC failure historis;
   **jangan menonaktifkan proteksi ECC**.
3. **Checkpoint.** Dump `mtd1` (ECC + RAW+OOB) lewat node read-only, simpan di host,
   dan verifikasi `sha256sum -c`. Snapshot berkas identitas (0600).
4. **Cek kapasitas.** `ubiattach` + `mount -t ubifs`, lalu `df -k` untuk memastikan
   ruang bebas cukup untuk berkas pengganti.
5. **Terapkan.** Ganti berkas yang berbeda (mis. biner client + `config.json`) memakai
   pola **tulis ke `.new` lalu `mv`** agar hardlink lama tidak ikut berubah. Karantina
   berkas eksperimen dengan **rename** (bukan hapus) ke folder quarantine.
6. **Tutup bersih.** `sync` → `umount` → `ubidetach` → `sync`.
7. **Verifikasi boot.** Lakukan **3 cold boot**; tiap boot harus: LAN naik dengan MAC
   yang benar, `[OTA] Perangkat sudah teraktivasi!`, wake word aktif, dan (bila Genius
   aktif) Device Plane `online`.

## 3. Deteksi penyebab umum

- **Bunyi provisioning berulang.** Guard rollback lab Wi-Fi (mis. `S97wifi-lab-rollback`
  + direktori guard berisi flag `armed`) memulihkan config lab dan memicu helper
  provisioning setiap boot. Solusi: karantina guard + script rollback + berkas eksperimen.
- **Radio/YouTube mati.** `config.json` `device_plane_ws_url` kosong → Device Plane
  Genius tidak aktif. Solusi: isi URL Device Plane (lihat dokumen integrasi Genius).

## 4. Rollback

Checkpoint mentah `mtd1` (ECC + RAW+OOB) + `SHA256SUMS.txt` disimpan sebelum perubahan.
Pemulihan hanya bila perlu, lewat RAM boot + `flash_erase`/`nandwrite` pada region yang
salah, mengacu pada checkpoint terverifikasi.

## 5. Catatan NAND

- Satu blok dengan ECC failure permanen pada header EC **tidak** merusak data: UBI
  melewatinya otomatis. Selama `badblocks=0` dan jumlah ECC failure stabil, unit aman.
- Selalu baca lewat jalur koreksi ECC; jangan pakai mode yang melewati ECC.
