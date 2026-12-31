"""Install the login agent for the current user's LiveCoach receiver."""
import os
from pathlib import Path
import plistlib
import subprocess
import sys

BASE = Path(__file__).resolve().parent
LABEL = "local.livecoach.receiver"
PLIST = Path.home()/"Library/LaunchAgents"/(LABEL+".plist")
DOMAIN = f"gui/{os.getuid()}"


def main():
    os.umask(0o077)
    if sys.argv[1:] == ["stop"]:
        subprocess.run(["launchctl", "bootout", DOMAIN+"/"+LABEL], check=True)
        PLIST.unlink()
        return
    if sys.argv[1:] != ["install"]:
        raise SystemExit("background.py install | stop")
    for path in (BASE/"LiveCoach-Mac", BASE.parent/"dist"/"LiveCoach-PC.zip"):
        if not path.is_file():
            raise SystemExit(f"Missing {path}")
    PLIST.parent.mkdir(parents=True, exist_ok=True)
    root = BASE.parent/"games"
    root.mkdir(mode=0o700, exist_ok=True)
    log = str(root/".receiver.log")
    env = {"PATH":f"{BASE}/bin:/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin",
           "HOME":str(Path.home()), "LANG":"en_US.UTF-8"}
    with PLIST.open("xb") as f:
        plistlib.dump(dict(Label=LABEL, WorkingDirectory=str(BASE), RunAtLoad=True, KeepAlive=True,
            ThrottleInterval=15, Umask=0o077, EnvironmentVariables=env, StandardOutPath=log, StandardErrorPath=log,
            ProgramArguments=["/usr/bin/caffeinate","-i",sys.executable,"-u",str(BASE/"start.py"),
                              "--receive","--no-browser"]),f)
    subprocess.run(["launchctl","bootstrap",DOMAIN,str(PLIST)],check=True)


if __name__ == "__main__":
    main()
