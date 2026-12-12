# Kalibrasi kata pemicu (wake word)

Dokumen ini menjelaskan mengapa preset **Jarvis** memakai `probability_cutoff` **0.9** (bukan `0.97` bawaan model upstream), bagaimana angka itu diukur, dan bagaimana mengukurnya ulang di perangkat.

## Ringkasan

`cutoff` adalah satu-satunya tombol kalibrasi, dan tombol itu berupa data, bukan biner. Klien membaca `probability_cutoff` dari `/opt/mww/model/<nama>.json` (`resolveWakeWordSpec`), sehingga mengubah berkas itu langsung berlaku pada sambungan berikutnya tanpa flash ulang dan tanpa menyentuh mesin microWakeWord yang sudah ada.

Urutan resolusi `cutoff`: bawaan `0.9` → `/opt/mww/model/<nama>.json` → `wake_cutoff` di `config.json` (nilai tertinggi yang menang). Untuk Alexa hasil akhirnya tetap `0.9`, sama seperti sebelum perubahan ini, sehingga sensitivitas Alexa **tidak berubah**.

## Masalah: "Hey Jarvis" hampir tidak pernah terpicu

Model `hey_jarvis` upstream dipublikasikan dengan `probability_cutoff: 0.97`. Pada mesin Clova (gain `1.5`, mikrofon jauh) jarak antara puncak ucapan asli dan ambang itu terlalu tipis, sehingga atenuasi sekecil apa pun menjatuhkannya di bawah ambang dan perangkat tetap diam.

## Pengukuran

Semua angka di bawah diukur dengan mesin microWakeWord yang sama yang berjalan di perangkat, pada `jarvis.tflite` yang sama, `gain=1.5`, `window=5`.

Positif — rekaman asli "Hey Jarvis" (`pymicro-wakeword/tests/hey_jarvis/`):

| Klip | Puncak |
| --- | --- |
| `hey_jarvis/1.wav` | 0.995 |
| `hey_jarvis/2.wav` | 0.994 |
| `hey_jarvis/3.wav` | 0.986 |

Negatif — semua ≤ 0.038:

| Sumber | Puncak |
| --- | --- |
| Alexa, Hey Mycroft, Okay Nabu | 0.000 – 0.098 |
| `computer` (Hey Peppa Pig) | 0.051 |
| 17 prompt Dewi berbahasa Indonesia | 0.000 |
| musik / hening / percakapan umum | 0.000 – 0.038 |

Margin pada `0.97` hanya **0.016** (0.986 − 0.97). Itulah sebabnya preset ini nyaris tidak pernah terpicu. Pemisahan positif dan negatif sendiri sangat lebar, jadi memperbaiki masalah ini cukup dengan menurunkan ambang, bukan melatih ulang model.

## Nilai yang dipakai

`jarvis.json` → `"probability_cutoff": 0.9`, `"sliding_window_size": 5`.

- Headroom positif: ~0.09 (0.986 → 0.9).
- Margin terhadap negatif terburuk yang terukur (0.098): ~0.80.
- Sama dengan `cutoff` preset Alexa, yang sudah stabil di perangkat ini, sehingga perilaku kedua preset konsisten.

Verifikasi di mesin: pada `0.9`, **3/3 positif terdeteksi** dan **32/32 negatif senyap** (termasuk seluruh prompt Indonesia).

## Bukti di perangkat

Rekaman "Hey Jarvis" diputar lewat speaker perangkat, dan mesin yang sama melaporkan:

```
[MWW] PEAK=0.151 … 0.834 cutoff=0.90
[MWW] DETECTED WAKE:JARVIS at t=60.86s prob=0.934
[KWS] Wake word terdeteksi saat STANDBY: JARVIS
```

Perhatikan **0.934** — di bawah `0.97`, di atas `0.9`. Ini bukti langsung bahwa `0.97` adalah penyebabnya.

Uji negatif berpasangan pada mesin yang baru dijalankan ulang: ~80 detik audio percakapan (prompt Indonesia + ucapan Inggris tanpa kata pemicu) menghasilkan **0 deteksi** dan **0 wake palsu**, sementara rekaman "Hey Jarvis" pada mesin yang sama terdeteksi (`prob=0.941`).

## Keterbatasan yang diterima untuk v1.1

Setelah kalibrasi ini, **Jarvis tetap lebih sulit dipanggil daripada Alexa**. Ini
diterima apa adanya untuk v1.1 — tidak ada kalibrasi lanjutan dan tidak ada
training ulang. Penyebabnya ada di modelnya, bukan di ambang:

- Plafon model lebih rendah. Pada rekaman bersih, `hey_jarvis` mencapai
  **0.986–0.995**, sedangkan Alexa mencapai **>0.99**. Karena itu margin Jarvis
  ke ambang selalu lebih tipis, pada `cutoff` berapa pun.
- Ambang tidak bisa diturunkan lebih jauh tanpa membuang ketahanan terhadap wake
  palsu. Pada `0.9`, negatif terburuk yang terukur adalah **0.098**; turun ke
  `0.85` hanya menambah margin positif tipis sambil memperbesar risiko salah
  picu, jadi **tidak** dilakukan.
- Model `hey_jarvis` adalah model bahasa Inggris dengan variasi pelafalan yang
  terbatas, berbeda dengan "Alexa" yang terlatih pada jauh lebih banyak suara.

Konsekuensinya: **Alexa tetap menjadi kata pemicu bawaan**, dan Jarvis adalah
pilihan yang harus dipilih secara sadar dari portal atau installer. Bila
sensitivitas Jarvis ingin ditingkatkan, itu pekerjaan v1.2 dan memerlukan
pengukuran ulang serta kemungkinan model lain — bukan sekadar menurunkan angka
`cutoff` di sini.

## Mengukur ulang di perangkat

Telemetri bersifat opt-in dan mati secara bawaan. Untuk menyalakannya:

```sh
: > /etc/xiaozhi/kws-report      # penanda; hapus untuk mematikan
/etc/init.d/S99xiaozhi restart
```

Selama penanda ada, setiap ucapan yang melewati ambang lantai lapor mencetak satu baris di `/tmp/kws-mww.log`:

```
[MWW] PEAK=0.884 cutoff=0.90 t=116.73s
[MWW] DETECTED WAKE:JARVIS at t=116.75s prob=0.941
```

`PEAK` adalah puncak probabilitas satu ucapan; baris dengan probabilitas negatif (kerangka yang tidak memanggil mesin, karena `stride=3`) dilewati agar satu ucapan tidak terpecah menjadi beberapa laporan. `KWS_REPORT_FLOOR` (bawaan `0.15`) mengatur lantai pelaporan; `0` mematikannya. Penanda `/tmp/clova-kws-report` juga diterima, tetapi `/tmp` adalah tmpfs sehingga tidak bertahan setelah reboot.

Setelah selesai, **hapus penandanya** (`rm -f /etc/xiaozhi/kws-report`) dan restart agar mesin kembali tanpa telemetri.

## Membaca hasilnya

- **PEAK jauh di bawah `cutoff`** (mis. 0.4–0.6): masalahnya gain atau jarak mikrofon, bukan ambang. Jangan turunkan `cutoff` sampai di bawah negatif terburuk hanya untuk menutupi ini.
- **PEAK di sekitar `cutoff`** (mis. 0.88–0.92): turunkan satu langkah, `0.85`.
- **PEAK jauh di atas `cutoff` tetapi ada wake palsu**: naikkan kembali satu langkah.
- Selalu uji berpasangan: rekaman positif **dan** percakapan biasa pada mesin yang sama, sebelum dan sesudah mengubah angka.

## Mengapa `0.97` tidak boleh kembali

`build_public_rootfs.py` menolak membangun rootfs publik bila `opt/mww/model/jarvis.json` tidak memuat `probability_cutoff` `0.9`. Ini menjaga agar perangkat yang di-flash ulang tidak diam-diam kembali ke `0.97` dan mengulang bug yang sama. Bila kalibrasi di masa depan memilih angka lain, guard itu **harus diperbarui bersamaan**, bukan dilewati.
