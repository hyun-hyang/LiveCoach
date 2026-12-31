"""Run once in a private Python environment on a trusted Codex computer."""
import re
import shutil
import subprocess
import sys
from pathlib import Path

base = Path(__file__).resolve().parent
if not all(shutil.which(x) for x in ("codex", "ffmpeg", "ffprobe")):
    raise SystemExit("Codex CLI, FFmpeg, FFprobe가 PATH에 필요합니다.")
urls = (base / "drive-url.txt").read_text(encoding="utf-8-sig").split()
if len(set(urls)) != 2 or len(urls) != 2 or not all(
    re.fullmatch(r"https://script\.google\.com/macros/s/[A-Za-z0-9_-]+/exec", u) for u in urls
):
    raise SystemExit("drive-url.txt에 저장용, 휴대폰용 URL을 한 줄씩 넣으세요.")
subprocess.run(["codex", "mcp", "add", "livecoach", "--env", "LIVECOACH_STORAGE="+urls[0],
                "--env", "LIVECOACH_PHONE="+urls[1], "--", sys.executable, str(base/"server.py")], check=True)
