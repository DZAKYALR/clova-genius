# Masuk USB Boot (U-Boot) Clova ON+

1. Buka installer Windows dan hubungkan hanya satu Clova ON+.
2. Cabut adaptor daya Clova. Saat installer menunggu U-Boot, colokkan kabel USB **data** langsung ke port USB-A PC, tanpa hub. **Tidak perlu menahan Mute/Action atau menyalakan Clova lewat adaptor.** Jika belum terdeteksi, cabut-colok ulang USB saat diminta.
3. Cek deteksi **U-Boot (1B8E:C003)**. Jika Windows melihat ID ini tetapi WinUSB belum siap, ikuti [panduan Zadig](../FAQ.md#instalasi-manual-driver-winusb-clova-di-windows). WinUSB bukan driver adaptor RNDIS. Jika ID belum muncul, coba kabel data atau port USB-A lain.
4. Mulai dengan **Test RAM Boot Only** (tanpa menulis NAND). Jangan teruskan ke mode penulisan jika pemeriksaan model, backup atau audit NAND belum lulus.

**Tahan Mute untuk portal Wi-Fi, bukan U-Boot.** Portal Wi-Fi dipakai setelah Clova menyala normal. Jika paket atau installer lama menyuruh tahan Mute untuk USB boot, ikuti urutan di atas.
