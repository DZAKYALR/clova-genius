# Bluetooth Dewi Voice Notifications (v1.1 — Clova #1)

Status: **verified on hardware, 3 cold boots passed** (2026-12-12)
Branch: `dev/v1.1-clova1-bt-voice-20261212`
Tag: `v1.1-clova1-btvoice-20261212`

## Behaviour

Bluetooth Speaker mode no longer signals events with a beep. It speaks with the
**Dewi** voice (ElevenLabs `VQU5UMjP31Pa3I7cC5Ah`, Indonesian, soft & friendly):

| Event | Clip | Text |
| --- | --- | --- |
| Enter BT mode | `bt_active` | "Mode Bluetooth aktif. Ponsel dapat terhubung." |
| Phone connects | `bt_connected` | "Bluetooth terhubung." |
| Phone disconnects | `bt_disconnected` | "Bluetooth terputus." |
| Exit BT mode | `bt_exit` | "Kembali ke mode Xiaozhi." |

Clips are 48 kHz stereo S16LE raw PCM, loudness-matched to the Dewi welcome
(−16 LUFS, TP −1.5 dBTP), and embedded in the client binary via `//go:embed`.

## Design notes

- **Enter / exit** play through the AI mixer *before* it is released to BlueALSA
  and *after* it is reclaimed — the same path as the startup chime.
- **Connect / disconnect**: `plughw:0,0` exposes a single substream
  (`subdevices_count: 1`), so while a phone streams the BlueALSA A2DP sink owns the
  device. The client releases the sink (`clova-bt-ctl aplay-stop`), speaks through
  the mixer, then hands the device back (`clova-bt-ctl aplay-start`). **No AVRCP
  transport commands are sent**, so a connected phone that is not playing is never
  started.
- `clova-bt-ctl`'s watcher publishes connection state to `/tmp/clova-bt/state`
  (`connected` / `idle`); the client polls it and stamps each watcher with a BT
  session generation so a rapid toggle can never leave two watchers running.
- `btNotifyMu` serialises a notification against a BT mode transition, so exiting
  Bluetooth never overlaps an in-flight connect/disconnect announcement.

## Verification

Automated (RAM-only run of the exact binary + script against the real device):

- enter → `[BT] Bluetooth Speaker aktif!`, stack up, watcher running, state `idle`
- connect → `[BT] Ponsel terhubung -> notifikasi suara Dewi`, `bluealsa-aplay` restarted
- disconnect → `[BT] Ponsel terputus -> notifikasi suara Dewi`, `bluealsa-aplay` back up
- exit → `[STATE] BLUETOOTH -> STANDBY`, all BT processes stopped, device `STANDBY`
- rapid enable→disable→enable → exactly one watcher and one notification per session

Physical (reported by the operator):

- **3 cold boots passed** with the v1.1 firmware deployed to NAND.

## Artifacts

Deployed to Clova #1 NAND:

| Path | SHA256 |
| --- | --- |
| `/usr/local/bin/clova-xiaozhi-v2` | `6aa9be0090aae2ebed31c011ecc36087a4eb3b1a51bcf57559f16d8ca923490d` |
| `/opt/bt/bin/clova-bt-ctl` | `8c055aa676c18913971c62725f12272f825593daa2416164d04f8d019bc9b2fc` |

Rollback on device: `/bkupgrade/clova1-btvoice-rollback-20261212-024104`
(`sh /tmp/btvoice/rollback.sh /bkupgrade/clova1-btvoice-rollback-20261212-024104`).
