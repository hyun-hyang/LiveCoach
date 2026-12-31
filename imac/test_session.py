"""Exercise the installed Codex transport against a local, scripted Responses API."""
import http.server
import json
import os
from pathlib import Path
import shutil
import tempfile
import threading
import unittest
from unittest.mock import patch

import coach
from test_coach import report


class Model(http.server.BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_POST(self):
        self.server.calls += 1
        seq = self.server.calls
        part = (seq-1) % 3
        payload = self.rfile.read(int(self.headers["Content-Length"]))
        if self.headers.get("Authorization") or b"video_view" not in payload or b"save_review" not in payload:
            self.send_error(400)
            return
        self.server.images.append(payload.count(b"data:image/jpeg;base64"))
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.end_headers()

        def send(event, **fields):
            data = json.dumps(dict(type="response."+event, **fields))
            self.wfile.write(("data: "+data+"\n\n").encode())

        rid = f"resp_{seq}"
        send("created", response=dict(id=rid, status="in_progress", output=[]))
        if part < 2:
            args = dict(file="game_001_000.mp4", start=0, end=4, count=4) if part == 0 else report(True)
            item = dict(type="function_call", id=f"fc_{seq}", name="video_view" if part == 0 else "save_review",
                        arguments=json.dumps(args), call_id=f"call_{seq}")
        else:
            item = dict(type="message", id=f"msg_{seq}", role="assistant", phase="final_answer",
                        content=[dict(type="output_text", text="합성 경기 코칭 완료")])
        send("output_item.added", output_index=0, item=item)
        send("output_item.done", output_index=0, item=item)
        send("completed", response=dict(id=rid, status="completed", output=[item]))


class AppServer(unittest.TestCase):
    @unittest.skipUnless(os.environ.get("LIVECOACH_TEST_CODEX") == "1" and shutil.which("codex"),
                         "set LIVECOACH_TEST_CODEX=1 for local transport integration")
    def test_two_games(self):
        with tempfile.TemporaryDirectory() as td, http.server.ThreadingHTTPServer(("127.0.0.1", 0), Model) as srv:
            root = Path(td)
            home = root/"home"
            home.mkdir()
            (home/"config.toml").write_text(
                'model="gpt-5.4"\nmodel_provider="livecoachmock"\n[model_providers.livecoachmock]\n'
                'name="Mock"\nwire_api="responses"\nrequires_openai_auth=false\n'
                f'base_url="http://127.0.0.1:{srv.server_port}/v1"\n')
            srv.calls, srv.images = 0, []
            threading.Thread(target=srv.serve_forever, daemon=True).start()
            try:
                with patch.dict(os.environ, CODEX_HOME=str(home)), patch.object(coach, "HISTORY", root/"mock.json"):
                    for i in range(2):
                        game = root/f"20261231-12000{i}-123"
                        game.mkdir()
                        coach.run(["ffmpeg", "-v", "error", "-f", "lavfi", "-i",
                                   "testsrc2=size=960x540:rate=20:duration=4", "-c:v", "libx264",
                                   "game_001_000.mp4"], game)
                        (game/"match_data.json").write_text('{"champion":"Mock"}')
                        (game/"job").write_text("queued")
                        coach.process(game)
                        self.assertEqual((game/"job").read_text(), "done")
                        if i == 0:
                            thread = (root/".coach-thread").read_text()
                        self.assertEqual((root/".coach-thread").read_text(), thread)
                        self.assertIn("합성 경기 코칭 완료", (game/"feedback.txt").read_text())
                        self.assertGreater(coach.duration(game/"coach.mp4"), 4)
                        self.assertEqual(coach.read(game/"analysis.json")["number"], i+1)
                    self.assertEqual(srv.images[0], 0)
                    self.assertGreaterEqual(srv.images[1], 4)
                    self.assertGreaterEqual(srv.images[4], 4)
            finally:
                srv.shutdown()
