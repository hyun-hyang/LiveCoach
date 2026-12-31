"""Launch one loopback-only LiveCoach viewer and process approved jobs serially."""
import argparse
import fcntl
import json
import os
from pathlib import Path
import secrets
import shutil
import subprocess
import time
import webbrowser

from coach import MATCH, process, write
from inbox import Inbox

BASE = Path(__file__).resolve().parent


def jobs(root):
    for folder in sorted(root.iterdir()):
        path = folder/"job"
        if MATCH.fullmatch(folder.name) and not folder.is_symlink() and path.is_file():
            yield folder, path.read_text().strip()


def credentials(root):
    path = root/".access.json"
    if not path.exists():
        with path.open("x") as f:
            json.dump({"upload": secrets.token_urlsafe(32), "view": secrets.token_urlsafe(20)}, f, indent=2)
    os.chmod(path, 0o600)
    return json.loads(path.read_text())


def notify(status):
    messages = {"done": "코칭 영상과 피드백이 준비됐습니다.", "stats": "통계 피드백이 준비됐습니다.",
                "partial": "피드백 완성 · 영상 편집을 다시 시도하세요.", "failed": "코칭 실패 · 실행 상태를 확인하세요."}
    if status not in messages:
        return
    try:
        subprocess.run(["/usr/bin/osascript", "-e", f'display notification "{messages[status]}" with title "LiveCoach"'],
                       timeout=5, capture_output=True)
    except (OSError, subprocess.SubprocessError):
        pass


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--receive", action="store_true")
    parser.add_argument("--no-browser", action="store_true")
    args = parser.parse_args()
    auto = args.receive
    os.umask(0o077)
    root = Path(os.environ.get("LIVECOACH_ROOT") or BASE.parent / "games").resolve()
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
    if auto:
        access = credentials(root)
        env.pop("LIVECOACH_LOCAL_TICKET", None)
        env.update(LIVECOACH_AUTOMATIC="1", LIVECOACH_UPLOAD=access["upload"], LIVECOACH_VIEW=access["view"])
        archive = BASE.parent/"dist"/"LiveCoach-PC.zip"
        if archive.is_file():
            env["LIVECOACH_PC_ZIP"] = str(archive)
        print("자동 코칭 모드 · 전담 Codex 세션에서 업로드된 경기 기록과 원본 영상 구간을 확인합니다.", flush=True)
        print("로그인 ID는 coach입니다. 암호와 전송 키는 이 Mac의", root/".access.json", "에서 확인하세요.", flush=True)
    server = subprocess.Popen([str(BASE/"LiveCoach-Mac")], env=env,
                              stdout=subprocess.PIPE, text=True)
    try:
        addr = server.stdout.readline().strip()
        if not addr.startswith("127.0.0.1:"):
            raise RuntimeError("서버 시작 실패")
        print("종료하려면 이 창에서 Ctrl+C를 누르세요.", flush=True)
        print("경기 보관 위치", root, flush=True)
        url = "http://" + addr + ("/" if auto else "/open/" + ticket)
        if not args.no_browser and not webbrowser.open(url):
            print("브라우저에 주소를 입력하세요.", url, flush=True)
        inbox = Inbox(root, access["upload"]) if auto else None
        while server.poll() is None:
            if inbox:
                inbox.scan()
            for folder, status in jobs(root):
                if status == "queued":
                    process(folder)
                    notify((folder/"job").read_text().strip())
                    break
            time.sleep(1)
    except KeyboardInterrupt:
        pass
    finally:
        server.terminate()
        server.wait()


if __name__ == "__main__":
    main()
