#!/usr/bin/env python3
"""Populate the activation-code announcement clips (Dewi voice).

The client speaks a pending Xiaozhi activation code as individual digits. It
needs one lead-in phrase ("Kode aktivasi Clova adalah") and the ten digits, all
as 48 kHz stereo 16-bit raw PCM — the same format as the startup chime and the
Bluetooth notifications, because the device's ``plughw:0,0`` does not resample.

The digits are reused from ``core-firmware/wifi-voice`` so the activation code
and the Wi-Fi provisioning prompts share one voice. The lead-in is not part of
that pack and is rendered once with the Dewi voice (ElevenLabs
``VQU5UMjP31Pa3I7cC5Ah``), then passed here with ``--lead-wav``.

Leading and trailing silence is trimmed from every clip so the client can insert
its own fixed pause between digits.
"""

import argparse
import struct
import sys
import wave
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
DEFAULT_DIGITS = REPO / "wifi-voice"
DEFAULT_OUTPUT = REPO / "client" / "actvoice"

SILENCE_FLOOR = 300  # ≈ -41 dBFS; below this a sample counts as silence
PAD_MS = 20


def read_pcm(path: Path) -> tuple[bytes, int, int]:
    with wave.open(str(path)) as w:
        if w.getsampwidth() != 2:
            sys.exit(f"{path}: expected 16-bit PCM, got {w.getsampwidth() * 8}-bit")
        return w.readframes(w.getnframes()), w.getnchannels(), w.getframerate()


def trim_silence(pcm: bytes) -> bytes:
    samples = struct.unpack(f"<{len(pcm) // 2}h", pcm)
    first = next((i for i, s in enumerate(samples) if abs(s) > SILENCE_FLOOR), None)
    if first is None:
        return pcm
    last = len(samples) - next(i for i, s in enumerate(reversed(samples)) if abs(s) > SILENCE_FLOOR)
    pad = (48000 * PAD_MS) // 1000 * 2  # stereo frames
    first = max(0, first - pad)
    last = min(len(samples), last + pad)
    return struct.pack(f"<{last - first}h", *samples[first:last])


def convert(src: Path, dst: Path) -> None:
    pcm, channels, rate = read_pcm(src)
    if (channels, rate) != (2, 48000):
        sys.exit(f"{src}: expected 48 kHz stereo, got {rate} Hz / {channels} ch")
    dst.write_bytes(trim_silence(pcm))
    print(f"[actvoice] {src.name} -> {dst.name} ({dst.stat().st_size} bytes)")


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--lead-wav", type=Path, required=True,
                        help="Dewi render of 'Kode aktivasi Clova adalah' (48 kHz stereo WAV)")
    parser.add_argument("--digits-dir", type=Path, default=DEFAULT_DIGITS)
    parser.add_argument("--output", type=Path, default=DEFAULT_OUTPUT)
    args = parser.parse_args()

    args.output.mkdir(parents=True, exist_ok=True)
    convert(args.lead_wav, args.output / "lead.pcm")
    for digit in range(10):
        convert(args.digits_dir / f"{digit}.wav", args.output / f"d{digit}.pcm")


if __name__ == "__main__":
    main()
