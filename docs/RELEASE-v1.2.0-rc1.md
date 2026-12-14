# Clova Genius v1.2.0-rc1

Kandidat pembaruan klien ARM64 khusus perangkat v1.1 yang sudah berfungsi. Paket ini hanya memuat klien dan checksum. Installer Windows dan image rootfs tetap pada versi lama.

## Percakapan

Saat LED ungu menyala, FOLLOWUP memakai ambang RMS pita suara di atas nilai terbesar antara 110 dan dua kali tingkat derau. Rasio suara minimal 0,38 dan tiga frame 60 ms berturut-turut diperlukan. Tiga frame ini dihitung setelah masa perlindungan gema. Pengaturan gain mikrofon 2,5 dan VAD global tetap. Batas sesi tanpa aktivitas valid tetap 30 detik.

## Bluetooth

Untuk perintah suara ON dan OFF, Xiaozhi memberikan konfirmasi. Jika TTS selesai tanpa frame audio, klien menggunakan klip lokal Dewi. Tombol lokal dan Device Plane tetap menggunakan suara lokal. Preset EQ tidak berubah.

## Keamanan

Dibangun dari v1.1.0-rc2. Gunakan WSS dan kredensial Device Plane terpisah melalui header Bearer. Klien menyamarkan nilai rahasia di pesan kesalahan. Jangan sertakan konfigurasi perangkat atau log mentah dalam laporan.

## Pengujian

- Build Linux ARM64 di WSL2 dengan Go 1.23.6. Jalankan dari core-firmware/client.
- go test -count=1 ./...
- go test -race -count=1 ./...
- go vet ./...
- CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false -ldflags="-s -w" -o clova-xiaozhi-v2 .
- Uji rekaman Dewi dalam TestC1PlaybackSweep membandingkan algoritme lama dan baru. Pada pelemahan 24, 28 dan 32 dB, deteksi terjadi 240 ms dan 180 ms setelah awal klip. Pada 36 dB hanya kandidat memicu, 2,7 detik setelah awal klip. Pada 40 dan 44 dB keduanya tidak memicu. Hasil ini tidak mengukur jarak fisik.
- Uji sintetis hujan, kipas, gema, timeout, penutupan WS, dan konfirmasi Bluetooth menggunakan simulasi. Verifikasi akustik di ruangan diperlukan sebelum promosi ke rilis stabil.

## Pemasangan terbatas dan pemulihan

Verifikasi identitas target, ruang kosong, checksum dan satu supervisor. Simpan binary, metadata versi dan konfigurasi secara privat di luar direktori init. Ganti klien secara atomik dan set CLOVA_VERSION pada /etc/clova-release ke 1.2.0-rc1. Restart hanya proses klien melalui supervisor yang sudah berjalan. Verifikasi koneksi Device Plane dan heartbeat baru. Jangan memasang image penuh.

Jika gagal, pulihkan klien v1.1.0-rc2 yang mendukung header Bearer, sesuaikan metadata versi, dan pertahankan kredensial baru. Jangan memulihkan token lama atau menaruh backup di /etc/init.d/.
