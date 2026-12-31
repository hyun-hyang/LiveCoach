"""Optional folder input for the iMac worker, independent of the public network."""
import http.client
import json
import time

from coach import MATCH, VIDEO, duration, read

CHUNK = 4 << 20


def ready(folder, videos):
    # The recorder's segment map gives an expected set and duration. For older
    # MP4-only recordings the user can put a READY marker in last instead.
    if (folder/"READY").is_file():
        return True
    timeline = read(folder/"timeline.json") or {}
    summary = read(folder/"match_data.json") or {}
    if not summary or summary.get("Practice"):
        return False
    expected = {s["file"]: s["videoEnd"] - s["videoStart"] for s in timeline.get("segments") or []}
    if set(expected) != {v.name for v in videos}:
        return False
    return all(abs(duration(path)-expected[path.name]) < 1 for path in videos)


def deliver(folder, videos, key, snapshot):
    def put(name, data):
        conn = http.client.HTTPConnection("127.0.0.1", 8173, timeout=60)
        try:
            conn.request("PUT", f"/upload/{folder.name}/{name}", data, {"Authorization": "Bearer "+key})
            if conn.getresponse().status != 204:
                raise OSError("iMac refused import")
        finally:
            conn.close()
    manifest = {"Files": {}}
    for name, field in [("match_data.json", "Summary"), ("timeline.json", "Timeline")]:
        path = folder/name
        manifest[field] = json.loads(path.read_text()) if path.exists() else {}
    for path in videos:
        at = 0
        with path.open("rb") as stream:
            while data := stream.read(CHUNK):
                put(f"{path.name}?offset={at}", data)
                at += len(data)
        manifest["Files"][path.name] = at
    if snapshot != signature(folder):
        return
    put("finish", json.dumps(manifest, ensure_ascii=False).encode())


def signature(folder):
    files = {}
    for f in folder.iterdir():
        if f.name in {"match_data.json", "timeline.json", "READY"} or VIDEO.fullmatch(f.name):
            if f.is_symlink() or not f.is_file():
                raise ValueError("invalid input")
            stat = f.stat()
            files[f.name] = (stat.st_size, stat.st_mtime_ns)
    return files


class Inbox:
    def __init__(self, root, key):
        self.root, self.key = root, key
        self.path = root/"Inbox"
        self.path.mkdir(mode=0o700, exist_ok=True)
        self.pending = {}

    def scan(self):
        for folder in sorted(self.path.iterdir()):
            if (not MATCH.fullmatch(folder.name) or folder.is_symlink() or
                    not folder.is_dir() or (self.root/folder.name).exists()):
                continue
            try:
                files = signature(folder)
                videos = [folder/n for n in files if VIDEO.fullmatch(n)]
                if not videos:
                    continue
                before, check = self.pending.get(folder, (None, 0))
                now = time.monotonic()
                if files != before:
                    self.pending[folder] = (files, now+15)
                    continue
                if now < check:
                    continue
                self.pending[folder] = (files, now+60)
                if ready(folder, videos):
                    deliver(folder, videos, self.key, files)
                    self.pending.pop(folder, None)
                    return
            except Exception as error:
                print("가져오기 대기", folder.name, type(error).__name__, flush=True)
