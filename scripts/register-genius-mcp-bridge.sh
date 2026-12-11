#!/bin/bash
# Register one Clova ON+ device on the Genius V3 MCP bridge.
#
# Usage: sudo scripts/register-genius-mcp-bridge.sh <endpoint> <device_name>
#   <endpoint>     bridge instance name, e.g. clova2  -> genius-v3-bridge@<endpoint>
#   <device_name>  device name as seen in the Device Plane, e.g. clova-on-plus-XX
#
# Prasyarat: perangkat sudah online di Genius V3 Device Plane (device_plane_ws_url aktif).
# Interaktif: siapkan MCP Endpoint URL agen perangkat dari konsol xiaozhi.me.
# Skrip ini TIDAK me-restart bridge perangkat lain.
set -euo pipefail

ENDPOINT="${1:?usage: sudo $0 <endpoint> <device_name>}"
DEVICE_NAME="${2:?usage: sudo $0 <endpoint> <device_name>}"

if [ "$(id -u)" -ne 0 ]; then
  echo "Jalankan dengan sudo: sudo $0 <endpoint> <device_name>" >&2
  exit 1
fi

BRIDGE_DIR="/home/muse/xiaozhi-test/v3bridge"
ID_FILE="/home/muse/.config/genius-v3-bridge/device_identity.env"
DEVICE_PLANE="http://127.0.0.1:8001/local/devices"

echo "=== [1/4] Deteksi device_id '$DEVICE_NAME' dari Genius V3 Device Plane ==="
MAC=$(DEVICE_NAME="$DEVICE_NAME" DEVICE_PLANE="$DEVICE_PLANE" python3 - <<'PY'
import json, os, urllib.request
name = os.environ["DEVICE_NAME"]
with urllib.request.urlopen(os.environ["DEVICE_PLANE"], timeout=5) as r:
    devs = json.loads(r.read().decode())["devices"]
c = next((d for d in devs if d.get("name") == name), None)
if not c or not c.get("device_id"):
    raise SystemExit("ERROR: '%s' belum online di Genius V3 Device Plane" % name)
print(c["device_id"].strip().lower())
PY
)
echo "device_id terdeteksi (disembunyikan demi keamanan)."

echo ""
echo "=== [2/4] Simpan MCP Endpoint URL dari konsol xiaozhi.me (hidden, 0600) ==="
sudo -u muse "$BRIDGE_DIR/install_credential.sh" "$ENDPOINT"

echo ""
echo "=== [3/4] Daftarkan $ENDPOINT=<device_id> di device_identity.env ==="
cp -a "$ID_FILE" "${ID_FILE}.bak.$(date +%Y%m%d%H%M%S)"
if grep -q "^${ENDPOINT}=" "$ID_FILE" 2>/dev/null; then
  sed -i "s/^${ENDPOINT}=.*/${ENDPOINT}=${MAC}/" "$ID_FILE"
else
  printf "%s=%s\n" "$ENDPOINT" "$MAC" >> "$ID_FILE"
fi
chown muse:muse "$ID_FILE"
chmod 600 "$ID_FILE"
unset MAC

echo ""
echo "=== [4/4] Aktifkan genius-v3-bridge@$ENDPOINT ==="
systemctl enable --now "genius-v3-bridge@${ENDPOINT}"
sleep 3
systemctl is-active "genius-v3-bridge@${ENDPOINT}"
echo "=== Verifikasi konsol Genius (device_id disembunyikan) ==="
curl -sS http://127.0.0.1:8003/api/v3/devices \
  | sed -E 's/[0-9a-fA-F]{2}(:[0-9a-fA-F]{2}){5}/<device_id>/g'
echo ""
echo "SELESAI."
