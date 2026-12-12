# Roadmap v1.2

Dokumen ini mencatat pekerjaan yang **sengaja ditunda** dari v1.1. Tidak ada item
di sini yang dikerjakan pada siklus v1.1 — firmware v1.1 sudah beku.

Status tiap item: **direncanakan**, belum dikerjakan.

---

## 1. Optimasi boot time

**Masalah.** Perangkat butuh waktu sebelum siap dipakai (chime + sapaan Dewi
terdengar sekitar 30 detik setelah daya masuk). Ini waktu tunggu pertama yang
dirasakan pengguna baru.

**Kenapa ditunda.** Mempercepat boot berarti menyentuh urutan init dan inisialisasi
hardware — bagian yang justru paling sulit diuji tanpa banyak siklus cold boot
fisik. Risikonya tidak sebanding dengan keuntungannya pada siklus v1.1, dan
prioritas siklus ini adalah membuat installer benar.

**Yang perlu diukur lebih dulu (bukan ditebak):**

- stempel waktu tiap tahap: U-Boot → kernel → `init` → `S42wifi` → `S99xiaozhi` →
  amplifier menyala → klien siap → chime mulai;
- berapa lama menunggu `wlan0` dan DHCP sebelum sapaan bisa diputar;
- apakah chime + sapaan bisa mulai **tanpa** menunggu jaringan (kedengarannya
  bisa, karena keduanya audio lokal — perlu dibuktikan).

**Batasan yang tidak boleh dilanggar.** Percepatan boot tidak boleh mengubah
keandalan Wi-Fi atau membuat sapaan terpotong.

---

## 2. Penyesuaian equalizer

**Keadaan sekarang.** Preset EQ mode Bluetooth Speaker **terkunci**:

```
Low-Shelf 125 Hz : +9.5 dB
Kick-Punch  80 Hz: +3.8 dB
Treble     7.5 kHz: +1.8 dB
Makeup Gain      : +3.0 dB   (+ subsonic HPF 45 Hz + soft-limiter tanh)
```

**Kenapa ditunda.** Preset ini sudah terverifikasi terdengar baik di Clova ON+ dan
dikunci justru supaya tidak berubah tanpa sengaja. Mengubahnya membutuhkan
perbandingan mendengar yang tidak bisa dilakukan otomatis.

**Yang perlu diputuskan:**

- apakah preset yang sekarang tetap, atau ada varian (mis. "bass lebih kuat" /
  "vokal lebih jelas");
- bila ada varian: bagaimana ia dipilih (tombol, portal, atau preset tetap), dan
  bagaimana ia disimpan agar bertahan setelah reboot;
- apakah EQ juga berlaku untuk pemutaran media Device Plane, atau tetap hanya mode
  Bluetooth Speaker.

**Batasan.** Perubahan EQ tidak boleh menyentuh jalur suara AI (TTS, sapaan,
notifikasi) — jalur itu punya loudness yang sudah dicocokkan.

---

## 3. Kandidat kata pemicu baru

**Keadaan sekarang.** Dua model: **Alexa** (bawaan, cutoff 0.90) dan **Jarvis**
(`hey_jarvis`, cutoff 0.90, diturunkan dari 0.97 upstream).

**Keterbatasan yang diterima di v1.1.** Jarvis tetap lebih sulit dipanggil daripada
Alexa: plafon modelnya lebih rendah (0.986–0.995 vs >0.99 untuk Alexa), dan cutoff
tidak bisa diturunkan lebih jauh tanpa memperbesar risiko false trigger (negatif
tertinggi terukur 0.098). Kalibrasi ulang maupun training ulang **tidak** dilakukan
untuk v1.1. Lihat [`WAKE-WORD-CALIBRATION.md`](WAKE-WORD-CALIBRATION.md).

**Pekerjaan v1.2:**

1. **Menaikkan sensitivitas Jarvis** — bukan dengan menurunkan cutoff, tetapi
   dengan mengukur ulang pada lebih banyak pelafalan dan mempertimbangkan model
   atau parameter yang lebih baik. Setiap perubahan harus disertai pengukuran
   positif **dan** negatif, seperti kalibrasi v1.1.
2. **Mengevaluasi kandidat kata pemicu lain** yang model microWakeWord-nya tersedia
   publik. Kandidat harus lulus tiga syarat sebelum dikirim:
   - punya model `.tflite` publik dengan kontrak input yang sama dengan engine yang
     sudah ada (`stride=3 in_type=9 out_type=3`);
   - lolos pengukuran margin positif/negatif di perangkat, bukan hanya di PC;
   - tidak menambah beban CPU/RAM (hanya **satu** model dimuat pada satu waktu —
     sifat ini tidak boleh berubah).
3. **Menyediakan jalur kalibrasi yang bisa diulang.** Telemetri `[MWW] PEAK=…`
   sudah ada dan opt-in (`/etc/xiaozhi/kws-report`); pekerjaan v1.2 adalah membuat
   proses pengukurannya terdokumentasi dan bisa dijalankan siapa pun.

**Catatan penting.** Tidak ada model microWakeWord publik untuk kata "Jason" —
permintaan itu tidak bisa dipenuhi tanpa melatih model sendiri. Bila pemilik ingin
kata pemicu yang belum ada modelnya, itu pekerjaan pelatihan model tersendiri, bukan
sekadar menambah entri di daftar.

---

## 4. Item lain yang mungkin ikut v1.2

Dicatat, belum diputuskan:

- **Menyelesaikan pemeriksaan fisik portal dari ponsel** (satu alur pergantian kata
  pemicu) — lihat [`TEST_MATRIX.md`](TEST_MATRIX.md) §4.1.
- **Menguji mode `Update Firmware` dan `Restore Original` di hardware** — keduanya
  belum pernah dijalankan. Lihat [`TEST_MATRIX.md`](TEST_MATRIX.md) §6.
- **Cold boot fisik dengan cabut-colok daya** untuk memastikan persistensi di luar
  `reboot` lewat SSH.

---

## 5. Yang **tidak** masuk v1.2

- Perubahan pada `mtd0`, `mtd2`, `mtd3` — tidak pernah, di versi mana pun.
- Menghapus atau melonggarkan gerbang ECC NAND.
- Menghapus guard backup wajib.
