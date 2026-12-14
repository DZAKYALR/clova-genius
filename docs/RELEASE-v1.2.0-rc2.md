# Clova Genius v1.2.0-rc2

Pembaruan klien ARM64 untuk Clova ON+ v1.1 dan v1.2 RC1. Installer Windows dan rootfs tetap terpisah.

## Kalibrasi FOLLOWUP

- Ambang RMS pita suara turun dari 110 ke 80. Pengali derau turun dari 2,0 ke 1,7. Rasio suara minimal tetap 0,38 selama tiga frame berturut-turut (180 ms).
- Klien menyimpan hingga 600 ms audio di memori supaya awal kalimat pelan ikut dikenali. Buffer dibersihkan ketika keluar dari FOLLOWUP atau saat mikrofon diblokir.
- Setelah FOLLOWUP mendeteksi suara, tiga frame pertama LISTENING dinilai langsung. Ucapan pelan tetap dihitung sebagai aktivitas pada giliran ini.
- Gain 2,5, deteksi wake word, perlindungan gema, batas sesi 30 detik, penutupan WebSocket, EQ dan konfirmasi Bluetooth RC1 tetap sama.

## Hasil uji

Pada replay suara Dewi dengan pelemahan 36 dB, waktu deteksi setelah awal klip turun dari 2.700 ms di RC1 ke 240 ms di RC2. Pada 38 dB turun dari 2.760 ms ke 300 ms. Pada 40 dB deteksi masih lambat (2.760 ms) dan pada 44 dB belum terdeteksi. Simulasi hujan, kipas dan gema tidak memicu percakapan. Uji jarak nyata dan kondisi ruangan tetap diperlukan sebelum rilis stabil.

## Build dan pemulihan

Dari core-firmware/client gunakan Go 1.23.6 di WSL2.

    go test -count=1 ./...
    go vet ./...
    go test -race -count=1 ./...
    CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false -ldflags="-s -w" -o clova-xiaozhi-v2 .

Periksa checksum dan identitas perangkat. Simpan backup di luar direktori init. Ganti binary dan metadata versi 1.2.0-rc2 saat standby, lalu restart klien saja melalui supervisor aktif. Untuk rollback gunakan klien 1.2.0-rc1 dan versi yang sesuai. Pertahankan kredensial Device Plane terbaru.
