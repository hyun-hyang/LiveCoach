"""Fetch the pinned Windows engine for local builds. Requires Python 3.9+."""
from hashlib import sha256
from pathlib import Path
from urllib.request import urlopen
from zipfile import ZipFile, ZIP_DEFLATED
import io
import json

WHEEL = "02fa47c83703c37df6bfe4896aab339013f62bf02c5ebf2dce6da56af04ffc0a"
EXE = "2ce797a0f88d7f067180338fb227f7b1928ea727bd9a4d7a1d022f7c52af71a3"


def main():
    with urlopen("https://pypi.org/pypi/imageio-ffmpeg/0.6.0/json", timeout=30) as response:
        files = json.load(response)["urls"]
    url = next(f["url"] for f in files if f["digests"]["sha256"] == WHEEL)
    with urlopen(url, timeout=120) as response:
        wheel = response.read()
    if sha256(wheel).hexdigest() != WHEEL:
        raise ValueError("Wheel checksum mismatch")
    with ZipFile(io.BytesIO(wheel)) as archive:
        data = archive.read("imageio_ffmpeg/binaries/ffmpeg-win-x86_64-v7.1.exe")
    if sha256(data).hexdigest() != EXE:
        raise ValueError("FFmpeg checksum mismatch")
    target = Path(__file__).with_name("engine.zip")
    with ZipFile(target, "w", ZIP_DEFLATED) as archive:
        archive.writestr("ffmpeg.exe", data)
    print("Verified FFmpeg 7.1 and created engine.zip")


if __name__ == "__main__":
    main()
