#!/usr/bin/env python3
"""Populate the offline Indonesian provisioning prompts.

The prompts shipped with Clova use the Dewi voice (ElevenLabs) for a consistent
device voice. They are committed under ``core-firmware/wifi-voice`` and simply
copied here. When that directory is absent (for example in a stripped-down
checkout) the prompts are regenerated with espeak-ng instead.

Both paths must produce 48 kHz stereo 16-bit PCM. That is the format the Xiaozhi
client plays the startup chime and the Bluetooth notifications in, and the
device's ``plughw:0,0`` does not resample: a 16 kHz mono prompt is played at the
wrong speed and sounds like a chipmunk.
"""

import argparse
import shutil
from pathlib import Path
import subprocess
import tempfile

PROMPTS = {
    "start": "Pengaturan Wi-Fi aktif. Sambungkan ponsel ke jaringan Clova Setup. Empat angka terakhir nama hotspot adalah",
    "retry": "Koneksi belum berhasil. Sambungkan kembali ponsel ke jaringan Clova Setup yang sama, lalu periksa nama dan sandi Wi-Fi.",
    "testing": "Sedang menguji jaringan baru. Hotspot Clova akan terputus sementara.",
    "saved": "Jaringan Wi-Fi berhasil disimpan.",
    "timeout": "Waktu pengaturan habis. Clova akan mencoba kembali jaringan tersimpan.",
    "cancel": "Pengaturan dibatalkan. Clova akan mencoba kembali jaringan tersimpan.",
}
DIGITS = "nol satu dua tiga empat lima enam tujuh delapan sembilan".split()
CLIPS = [*PROMPTS, *(str(i) for i in range(10))]
DEWI_DIR = Path(__file__).resolve().parent.parent / "wifi-voice"


def copy_dewi(output: Path) -> bool:
    if not all((DEWI_DIR / f"{clip}.wav").is_file() for clip in CLIPS):
        return False
    for clip in CLIPS:
        shutil.copyfile(DEWI_DIR / f"{clip}.wav", output / f"{clip}.wav")
    return True


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    parser.add_argument("--espeak", default="espeak-ng")
    parser.add_argument("--espeak-data-parent", type=Path)
    parser.add_argument("--espeak-only", action="store_true", help="ignore the bundled Dewi prompts")
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)

    if not args.espeak_only and copy_dewi(args.output):
        print(f"[voice] copied bundled Dewi prompts from {DEWI_DIR}")
        return

    command = [args.espeak, "-v", "id", "-s", "155"]
    if args.espeak_data_parent:
        command.append(f"--path={args.espeak_data_parent}")
    prompts = {**PROMPTS, **{str(i): f"{digit}." for i, digit in enumerate(DIGITS)}}
    with tempfile.TemporaryDirectory(prefix="clova-voice-") as work:
        source = Path(work) / "prompt.wav"
        for name, phrase in prompts.items():
            subprocess.run([*command, "-w", source, phrase], check=True)
            subprocess.run(
                ["ffmpeg", "-nostdin", "-v", "error", "-y", "-i", source,
                 "-ar", "48000", "-ac", "2", args.output / f"{name}.wav"],
                check=True,
            )


if __name__ == "__main__":
    main()
