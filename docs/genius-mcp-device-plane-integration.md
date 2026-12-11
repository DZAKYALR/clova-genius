# Integrasi Genius MCP & Device Plane

Menghubungkan satu unit Clova ON+ ke **Genius Device Plane** (transport media) dan ke
**Genius MCP** (tool yang dipanggil agen Xiaozhi), sehingga perintah suara seperti
memutar radio atau YouTube dapat dieksekusi di perangkat.

---

## 1. Arsitektur

```
[Clova ON+] --(WS)--> Genius Device Plane (device/ws)         # transport perintah media
     ^
     |  media.play_url / stop / pause / resume / next ...
     |
Genius MCP Server <--(stdio)--> mcp2xiaozhi bridge <--(MCP endpoint)--> Agen Xiaozhi
                                                                          ^
                                                                    suara pengguna
```

- **Device Plane** menghubungkan perangkat (WebSocket keluar) dan mengirim perintah media.
  Perangkat menyatakan kemampuan `media/radio/music/playlist/...` saat handshake.
- **MCP bridge** (`genius-v3-bridge@<endpoint>`) menjembatani satu MCP endpoint agen
  Xiaozhi ke Genius MCP Server. Tiap agen perangkat punya bridge sendiri.
- **Radio/YouTube** dipicu oleh agen → tool `radio.play` / `music.play` → Device Plane → perangkat.

## 2. Mengaktifkan Device Plane di perangkat

Isi `device_plane_ws_url` pada `/etc/xiaozhi/config.json`, contoh:

```json
{
  "ota_url": "https://api.tenclass.net/xiaozhi/ota/",
  "device_name": "<nama-perangkat>",
  "device_plane_ws_url": "wss://genius.minjiai.my.id/device/ws",
  "mcp_endpoint": ""
}
```

Setelah boot, log perangkat menampilkan:

```
[GENIUS] Terhubung ke Device Plane (wss://genius.minjiai.my.id/device/ws) sebagai '<nama>'
```

Verifikasi dari server:

```bash
curl -s http://127.0.0.1:8001/local/devices            # daftar perangkat device plane
curl -s http://127.0.0.1:8003/api/v3/devices           # status + mcp_name di konsol Genius
```

Perangkat yang sehat: `status=online`, `transport_connected=true`, dan
`media_routing.effective_route=lan_arp_reachable` (media diambil via LAN langsung).

## 3. Mendaftarkan bridge MCP perangkat baru

Untuk tiap perangkat baru `<endpoint>` (mis. `clova2`):

1. Pastikan perangkat **sudah online** di Device Plane (langkah 2).
2. Ambil **MCP Endpoint URL** agen perangkat dari konsol `xiaozhi.me`.
3. Jalankan skrip `scripts/register-genius-mcp-bridge.sh` (pola umum: lihat berkas).
   Skrip: menyimpan credential, menambah `<endpoint>=<device_id>` pada
   `device_identity.env`, lalu `systemctl enable --now genius-v3-bridge@<endpoint>`.
4. Verifikasi: kolom `mcp_name` perangkat terisi dan `status=connected`.

> Bridge berjalan sebagai user layanan (`muse`). Skrip **tidak** me-restart bridge
> perangkat lain.

## 4. Uji radio & YouTube

Setelah `mcp_name` terisi:

- Ucapkan perintah radio, mis. *"putar Prambors FM"* → tool `radio.play`.
- Ucapkan perintah musik/video, mis. *"putar lagu <judul>"* → tool `music.play`.

Daftar tool tersedia: `curl -s http://127.0.0.1:8003/api/v3/tools`
(antara lain `media.play_url`, `radio.play`, `music.play`, `media.stop`).

## 5. Catatan keamanan

- Jangan menyimpan token/MCP endpoint atau identitas perangkat di repo; simpan 0600.
- Rute administratif Genius wajib terlindungi autentikasi.
