Clova Xiaozhi Edition v1.1 Startup Audio RC — Windows 10/11 x64

Firmware ini memakai basis v1.0 dan menambahkan chime original diikuti sapaan
Dewi: "Selamat datang. Perangkat siap digunakan." Kedua klip startup dinaikkan
3 dB. Volume jawaban Xiaozhi mengikuti setelan volume yang sudah ada.

Ekstrak seluruh ZIP lalu jalankan ClovaXiaozhiInstaller.exe. Simpan folder
firmware dan drivers berdampingan dengan EXE.

Untuk perangkat yang sudah memakai firmware stabil v1.0:
1. Jalankan Test RAM Boot Only dan pastikan uji lulus.
2. Pilih Update Firmware untuk mempertahankan pengaturan perangkat.
3. Simpan checkpoint firmware dan konfigurasi di folder privat.
4. Setelah update selesai, uji chime, sapaan Dewi, LED, dan respons Xiaozhi.

Paket RC ini memakai alur Windows Installer standar. Biner audio sudah lulus
tiga cold boot di Clova #1 melalui update terarah. Jalur flash paket RC belum
diuji ulang pada perangkat. Paket ini ditujukan untuk instalasi v1.0 yang stabil.

Revisi r2 memisahkan status RAM/USB dari audit NAND. Jika ada backup historis,
pilih folder yang langsung berisi nand-audit.txt dan SHA256SUMS.txt pada Folder
Backup / Restore sebelum menjalankan Test RAM Boot Only. Pola ECC, checksum
backup, dan checksum mtd0 perangkat dicocokkan. Diagnosa historis tidak
mengizinkan operasi tulis ketika ada error ECC.
