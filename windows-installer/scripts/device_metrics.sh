#!/bin/sh
# Collect the metrics that can only be measured on the device, so two firmware
# candidates can be compared on the same numbers.
#
#   scripts/device_metrics.sh <label> [host] [samples] [interval_s]
#
# Defaults: host 192.168.1.31 (Clova #2), 12 samples every 10 s (~2 min of
# stability). Writes metrics-<label>.txt next to this script.
#
# Read-only: runs free/uptime/vmstat and reads /proc. It never writes to NAND
# and never restarts anything. The remote script is piped over ssh stdin so
# there is no nested-quoting to get wrong.
set -u

LABEL=${1:?usage: device_metrics.sh <label> [host] [samples] [interval_s]}
HOST=${2:-192.168.1.31}
SAMPLES=${3:-12}
INTERVAL=${4:-10}

KEY=${CLOVA_SSH_KEY:-$HOME/tmp-tests/genius_ed25519}
KH=${CLOVA_KNOWN_HOSTS:-$HOME/tmp-tests/c2_kh}
OUT=$(dirname "$0")/metrics-$LABEL.txt

SSH="ssh -o BatchMode=yes -o StrictHostKeyChecking=accept-new -o UserKnownHostsFile=$KH -o ConnectTimeout=10 -i $KEY root@$HOST"

# BusyBox ps has no RSS column here, so RSS comes from /proc/<pid>/status.
REMOTE=$(cat <<'REMOTE_EOF'
SAMPLES=$1
INTERVAL=$2
rss_of() { grep -m1 VmRSS /proc/"$1"/status 2>/dev/null | awk '{print $2}'; }

echo "## identity"
echo "release:    $(grep CLOVA_VERSION /etc/clova-release | cut -d'"' -f2)"
echo "mac:        $(cat /sys/class/net/wlan0/address)"
echo "client sha: $(sha256sum /usr/local/bin/clova-xiaozhi-v2 | cut -d' ' -f1)"
echo "rootfs entries: $(find / -xdev 2>/dev/null | wc -l)"

echo
echo "## storage"
echo "rootfs ubifs: $(df -k / | awk 'NR==2{printf "total_kb=%s used_kb=%s avail_kb=%s use=%s", $2,$3,$4,$5}')"
echo "vendor tree:  $(find /system/workdir 2>/dev/null | wc -l) entries, $(du -sk /system/workdir 2>/dev/null | awk '{print $1}') kB"

echo
echo "## boot"
echo "uptime_s:   $(cut -d. -f1 /proc/uptime)"
echo "client_started_at: $(grep -m1 'starting /usr/local/bin/clova-xiaozhi-v2' /tmp/xiaozhi-live.log 2>/dev/null | grep -o '[0-9][0-9]:[0-9][0-9]:[0-9][0-9]' || echo unknown)"
echo "boot args:  $(cut -d' ' -f1- /proc/cmdline)"

echo
echo "## memory (once)"
free -m
echo "--- top RSS (kB) ---"
for p in /proc/[0-9]*; do
  r=$(rss_of "${p#/proc/}")
  [ -n "$r" ] && echo "$r $(cat "$p/comm" 2>/dev/null)"
done | sort -rn | head -8

echo
echo "## stability: $SAMPLES samples every ${INTERVAL}s"
echo "sample uptime_s free_mb loadavg client_rss_kb"
i=1
while [ "$i" -le "$SAMPLES" ]; do
  pid=$(pidof clova-xiaozhi-v2 | awk '{print $1}')
  echo "$i $(cut -d. -f1 /proc/uptime) $(free -m | awk 'NR==2{print $4}') $(cut -d' ' -f1-3 /proc/loadavg) ${pid:+$(rss_of "$pid")}"
  [ "$i" -lt "$SAMPLES" ] && sleep "$INTERVAL"
  i=$((i + 1))
done

echo
echo "## health after sampling"
echo "supervisor: $(pidof -s S99xiaozhi >/dev/null 2>&1 && echo alive || echo none)"
echo "client:     $([ -n "$(pidof clova-xiaozhi-v2)" ] && echo alive || echo DEAD)"
echo "wlan0 ip:   $(ifconfig wlan0 2>/dev/null | grep -o 'inet addr:[0-9.]*' || echo none)"
echo "--- recent client log (token redacted) ---"
tail -n 12 /tmp/xiaozhi-live.log 2>/dev/null | sed -E 's/(token=)[A-Za-z0-9._-]+/\1<redacted>/g; s/([?&]token=)[A-Za-z0-9._-]+/\1<redacted>/g'
REMOTE_EOF
)

{
  echo "# Clova metrics — label=$LABEL host=$HOST $(date -u +%FT%TZ)"
  echo
  echo "$REMOTE" | $SSH sh -s -- "$SAMPLES" "$INTERVAL" 2>&1
} | tee "$OUT"

echo
echo "written: $OUT"
