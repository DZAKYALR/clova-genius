#!/bin/bash
# Register Clova ON+ as an additional device on an existing Genius V3 MCP bridge
# (genius-v3-bridge@clova). Uses the official Genius V3 template unit & credential
# installer. Does NOT touch any other device already registered on the bridge.
set -euo pipefail

if [ "$(id -u)" -ne 0 ]; then
  echo "Jalankan dengan sudo: sudo $0" >&2
  exit 1
fi

echo "=== [1/4] Deteksi identitas clova-on-plus dari Genius V3 Device Plane lokal ==="
CLOVA_MAC=$(python3 - <<'PY'
import json, urllib.request
with urllib.request.urlopen("http://127.0.0.1:8001/local/devices", timeout=5) as r:
    devs = json.loads(r.read().decode())["devices"]
c = next((d for d in devs if d.get("name") == "clova-on-plus"), None)
if not c or not c.get("device_id"):
    raise SystemExit("ERROR: clova-on-plus belum online di Genius V3 Device Plane")
print(c["device_id"].strip().lower())
PY
)
echo "Identitas clova-on-plus terdeteksi (disembunyikan demi keamanan)."

echo ""
echo "=== [2/4] Simpan MCP Endpoint URL Clova dari konsol xiaozhi.me (hidden, 0600) ==="
sudo -u genius /home/genius/xiaozhi-bridge/install_credential.sh clova

echo ""
echo "=== [3/4] Daftarkan clova=<MAC> di device_identity.env (tanpa mengubah perangkat lain) ==="
ID_FILE="/home/genius/.config/genius-v3-bridge/device_identity.env"
cp -a "$ID_FILE" "${ID_FILE}.bak.$(date +%Y%m%d%H%M%S)"
if grep -q '^clova=' "$ID_FILE" 2>/dev/null; then
  sed -i "s/^clova=.*/clova=${CLOVA_MAC}/" "$ID_FILE"
else
  printf "clova=%s\n" "$CLOVA_MAC" >> "$ID_FILE"
fi
chown genius:genius "$ID_FILE"
chmod 600 "$ID_FILE"
unset CLOVA_MAC

echo ""
echo "=== [4/4] Aktifkan genius-v3-bridge@clova (perangkat lain tidak di-restart) ==="
systemctl enable --now genius-v3-bridge@clova
sleep 3
systemctl is-active genius-v3-bridge@clova
echo "=== VERIFIKASI PORTAL GENIUS V3 (MAC disembunyikan) ==="
curl -sS http://127.0.0.1:8003/api/v3/devices | sed -E 's/[0-9a-fA-F]{2}(:[0-9a-fA-F]{2}){5}/<MAC>/g'
echo ""
echo "SELESAI! Clova sekarang aktif penuh sebagai perangkat ke-3 di Genius V3."
