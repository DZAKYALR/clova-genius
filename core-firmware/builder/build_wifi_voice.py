#!/usr/bin/env python3
"""Generate the offline Indonesian provisioning prompts."""

import argparse
from pathlib import Path
import subprocess
import tempfile

PROMPTS = {
    "start": "Pengaturan WiFi aktif. Sambungkan ponsel ke jaringan Clova setup. Empat angka terakhir nama hotspot adalah",
    "code": "Masukkan sandi sementara berikut",
    "retry": "Koneksi belum berhasil. Sambungkan kembali ponsel ke jaringan Clova setup yang sama, lalu periksa nama dan sandi WiFi.",
    "testing": "Sedang menguji jaringan baru. Hotspot Clova akan terputus sementara.",
    "saved": "Jaringan WiFi berhasil disimpan.",
    "timeout": "Waktu pengaturan habis. Clova akan mencoba kembali jaringan tersimpan.",
    "cancel": "Pengaturan dibatalkan. Clova akan mencoba kembali jaringan tersimpan.",
}
DIGITS = "nol satu dua tiga empat lima enam tujuh delapan sembilan".split()


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    parser.add_argument("--espeak", default="espeak-ng")
    parser.add_argument("--espeak-data-parent", type=Path)
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)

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
                 "-ar", "16000", "-ac", "1", args.output / f"{name}.wav"],
                check=True,
            )


if __name__ == "__main__":
    main()
