"""Launch one loopback-only LiveCoach viewer and process approved jobs serially."""
import fcntl
import os
from pathlib import Path
import secrets
import shutil
import subprocess
import time
import webbrowser

from coach import MATCH, process, write

BASE = Path(__file__).resolve().parent


def jobs(root):
    for folder in sorted(root.iterdir()):
        path = folder/"job"
        if MATCH.fullmatch(folder.name) and not folder.is_symlink() and path.is_file():
            yield folder, path.read_text().strip()


def main():
    os.umask(0o077)
    root = Path(os.environ.get("LIVECOACH_ROOT", Path.home()/"LiveCoach-Mobile")).resolve()
    root.mkdir(mode=0o700, parents=True, exist_ok=True)
    lock = (root/".local.lock").open("a")
    try:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except BlockingIOError:
        print("LiveCoach가 이미 실행 중입니다. 기존 창을 확인하세요.")
        return
    for folder, status in jobs(root):
        if status in {"sampling", "analyzing", "rendering"}:
            write(folder/"job", "partial" if (folder/"feedback.txt").exists() else "failed")
    for tool in ("codex", "ffmpeg", "ffprobe"):
        if not shutil.which(tool):
            print("코칭 도구 확인 필요", tool, flush=True)
    ticket = secrets.token_urlsafe(32)
    env = dict(os.environ, LIVECOACH_ROOT=str(root), LIVECOACH_LOCAL_TICKET=ticket,
               LIVECOACH_VIEW=secrets.token_urlsafe(32), LIVECOACH_UPLOAD=secrets.token_urlsafe(32))
    server = subprocess.Popen([str(BASE/"LiveCoach-Mac")], env=env,
                              stdout=subprocess.PIPE, text=True)
    try:
        addr = server.stdout.readline().strip()
        if not addr.startswith("127.0.0.1:"):
            raise RuntimeError("서버 시작 실패")
        print("이 Mac에서만 열립니다. 종료하려면 이 창에서 Ctrl+C를 누르세요.", flush=True)
        print("경기 보관 위치", root, flush=True)
        url = "http://" + addr + "/open/" + ticket
        if not webbrowser.open(url):
            print("브라우저에 일회용 주소를 입력하세요.", url, flush=True)
        while server.poll() is None:
            for folder, status in jobs(root):
                if status == "queued":
                    process(folder)
                    break
            time.sleep(1)
    except KeyboardInterrupt:
        pass
    finally:
        server.terminate()
        server.wait()


if __name__ == "__main__":
    main()
