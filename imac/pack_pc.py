"""Build an address-specific PC bundle with no credentials."""
import re
import sys
from pathlib import Path
from zipfile import ZipFile, ZIP_DEFLATED

BASE = Path(__file__).resolve().parent.parent
DIST = BASE/"dist"


def pack(origin):
    if not re.fullmatch(r"https://[a-z0-9-]+\.[a-z0-9-]+\.ts\.net", origin):
        raise ValueError("Expected HTTPS Funnel origin")
    cmd = (BASE/"recorder"/"LiveCoach-PC.cmd").read_text(encoding="ascii")
    cmd = cmd.replace("https://livecoach.example.invalid", origin).replace("\n", "\r\n")
    tmp = DIST/"LiveCoach-PC.zip.part"
    with ZipFile(DIST/"LiveCoach-Windows.zip") as source, ZipFile(tmp, "w", ZIP_DEFLATED) as target:
        for item in ["LiveCoach13.exe", "LICENSE.txt", "README.txt"]:
            target.writestr(item, source.read(item))
        target.writestr("LiveCoach-PC.cmd", cmd)
    with ZipFile(tmp) as bundle:
        if bundle.testzip():
            raise ValueError("Invalid PC archive")
    tmp.replace(DIST/"LiveCoach-PC.zip")


if __name__ == "__main__":
    pack(sys.argv[1].rstrip("/"))
