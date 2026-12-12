# Optional Integration: Genius V3 Ecosystem

Modul ini **bersifat opsional** dan terpisah dari **Clova Xiaozhi Edition v1.0** (`core-firmware/`).
Firmware publik default beroperasi sepenuhnya mandiri dengan akun Xiaozhi/Tenclass (`https://xiaozhi.me`) tanpa ketergantungan pada server Genius.

## Cara Mengaktifkan Integrasi Genius V3 (Opsional)

1. **Siapkan Server Genius V3 & MCP Endpoint** milik Anda sendiri.
2. **Konfigurasi Device Plane URL pada Clova**:
   - Melalui Windows Installer (**Configure Wi-Fi & Optional Integration**), atau
   - Edit `/etc/xiaozhi/config.json` pada Clova menggunakan contoh [`config.genius.example.json`](config.genius.example.json):
     ```json
     {
       "ota_url": "https://api.tenclass.net/xiaozhi/ota/",
       "device_name": "clova-on-plus",
       "device_plane_ws_url": "wss://YOUR-GENIUS-DOMAIN.example/device/ws"
     }
     ```
3. **Hubungkan MCP Endpoint di Portal Xiaozhi (`xiaozhi.me`)**:
   - Buka agen Xiaozhi perangkat Clova Anda -> **MCP Endpoint** -> salin token/URL endpoint MCP ke bridge server Anda (lihat contoh [`register_clova_genius_bridge.sh`](register_clova_genius_bridge.sh)).
4. **Restart layanan Clova** (`/etc/init.d/S99xiaozhi restart`) atau reboot Clova.

Setelah terhubung, Clova mendukung streaming radio/musik Ogg/Opus HTTP, playlist, barge-in/audio arbitration ala speaker pintar, kontrol volume suara, dan Bluetooth mode dari server MCP Anda.
