import json
import shutil
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import coach
import inbox


def answer(root, tools, instructions, prompt, handler, practice):
    videos=handler.data["videos"]
    for name, video in videos.items():
        handler("video_view",dict(file=name,start=0,end=video["length"],count=3))
    handler("save_review",report(bool(videos)))
    return "10분 CS 60개"


def report(has_video):
    return dict(previous="평가 보류", overview="합성 데이터", strength="좋은 장면",
                mistake="판단 보류", alternative="근거 부족", trend="", goal="10분 CS 60개",
                scenes=[dict(frame=0, caption="미니언 체력 확인 · 100%") ] if has_video else [])


class Coaching(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        patcher = patch.object(coach, "HISTORY", Path(self.temp.name)/"mock-history.json")
        patcher.start()
        self.addCleanup(patcher.stop)
        self.folder = Path(self.temp.name)/"20260101-020304-123"
        self.folder.mkdir()
        (self.folder/"match_data.json").write_text('{"lastObserved":{"creepScore":42}}')
        self.job = self.folder/"job"
        self.job.write_text("queued")

    def test_inbox_waits_for_stable_complete_files(self):
        root = Path(self.temp.name)/"receiver"
        root.mkdir()
        queue = inbox.Inbox(root, "test")
        folder = queue.path/"20260102-120000-123"
        folder.mkdir()
        (folder/"match_data.json").write_text('{"champion":"Sample"}')
        (folder/"timeline.json").write_text('{"segments":[{"file":"game_001_000.mp4","videoStart":0,"videoEnd":42}]}')
        (folder/"game_001_000.mp4").write_bytes(b"synthetic")
        with patch("inbox.deliver") as deliver, patch("inbox.duration", return_value=20) as probe, patch("inbox.time.monotonic") as now:
            now.return_value = 0
            queue.scan()
            now.return_value = 16
            queue.scan()
            deliver.assert_not_called()
            probe.return_value = 42
            now.return_value = 80
            queue.scan()
            deliver.assert_called_once()

    def test_history_and_homework(self):
        previous = {"rule": "deaths10to20", "goal": "10~20분 데스 1회 이하"}
        coach.HISTORY.write_text(json.dumps({"lastMatch": 18, "recentNewestFirst": [previous] * 4}))
        rows = [{"gameTime": 600, "deaths": 2}, {"gameTime": 1200, "deaths": 3}]
        self.assertIn("평가 보류", coach.homework([previous], rows[:1]))
        for delta, grade in enumerate(["S", "A", "C", "F", "F"]):
            rows[1]["deaths"] = 2 + delta
            self.assertIn(f"· {grade} ·", coach.homework([previous], rows))
        (self.folder/"timeline.json").write_text(json.dumps({"samples": rows}))
        with patch.object(coach.session, "request", side_effect=answer):
            coach.process(self.folder)
        a = coach.read(self.folder/"analysis.json")
        self.assertEqual(a["number"], 19)
        self.assertEqual(a["goal"], previous["goal"])
        self.assertIn("미달성", a["previous"])
        following = self.folder.parent/"20260101-040000-123"
        following.mkdir()
        (following/"match_data.json").write_text('{"lastObserved":{"creepScore":62}}')
        data = coach.evidence(following, following)
        self.assertTrue(data["fiveGameReview"])
        self.assertEqual(data["number"], 20)
        self.assertEqual(data["recentNewestFirst"][0]["number"], 19)
        self.assertEqual(coach.continuity(following, True), (None, []))

    def test_prior_review(self):
        (self.folder.parent/".previous-reviews.json").write_text('{"1":"이전 피드백"}')
        self.assertEqual(coach.prior_review(self.folder.parent,1),"이전 피드백")
        with self.assertRaises(ValueError):
            coach.prior_review(self.folder.parent,"../../.access.json")

    def test_only_trusted_frame_paths(self):
        result = report(True)
        result["scenes"][0].update(file="../../other.mp4", frame=-1)
        with self.assertRaises(ValueError):
            coach.validated(result, [{"file": "game_001_000.mp4"}])
        video="game_001_000.mp4"
        review=coach.Review(self.folder,{"videos":{video:{"length":10}}})
        for name, start, end, count in [(video,-1,4,4),(video,4,2,3),(video,3,11,4),
                                        (video,2,3,17),("../other.mp4",0,1,1)]:
            with self.assertRaises(ValueError):
                review.view(name,start,end,count)
        with self.assertRaises(ValueError):
            review("save_review",report(False))

    def test_originals_on_demand(self):
        one,two="game_001_000.mp4","game_001_001.mp4"
        for name in [one,two]:
            (self.folder/name).write_bytes(b"mock")
        with patch.object(coach,"duration",return_value=600), patch.object(coach,"run",return_value=b"\xff\xd8mock") as run:
            data=coach.evidence(self.folder,self.folder)
            run.assert_not_called()
            r=coach.Review(self.folder,data)
            r.view(two,0,600,10)
            with self.assertRaises(ValueError):
                r("save_review",report(True))
            r.view(one,0,600,12)
            with self.assertRaises(ValueError):
                r("save_review",report(True))
            items=r.view(two,237,241,16)
            self.assertEqual(run.call_count,38)
            self.assertTrue(items[1]["imageUrl"].startswith("data:image/jpeg;base64,"))
            self.assertAlmostEqual(r.frames[-1]["seconds"],240.875)
            self.assertEqual(r.frames[-1]["file"],two)
            a=report(True)
            a["scenes"].append({"frame":13,"caption":"첫 번째 원본"})
            r("save_review",a)
            self.assertEqual([s["file"] for s in r.report["scenes"]],[one,two])

    def test_stats_and_partial_failure(self):
        with patch.object(coach.session, "request", side_effect=ValueError):
            coach.process(self.folder)
        self.assertEqual(self.job.read_text(), "failed")
        with patch.object(coach.session, "request", side_effect=answer):
            coach.process(self.folder)
        self.assertEqual(self.job.read_text(), "stats")
        self.assertIn("10분 CS", (self.folder/"feedback.txt").read_text())

    @unittest.skipUnless(shutil.which("ffmpeg") and shutil.which("ffprobe") and
                         Path(coach.FONT).exists(), "macOS video tools required")
    def test_render_retry_without_second_request(self):
        coach.run(["ffmpeg", "-v", "error", "-f", "lavfi", "-i",
                   "testsrc2=size=960x540:rate=20:duration=3", "-c:v", "libx264",
                   "game_001_000.mp4"], self.folder)
        with patch.object(coach.session, "request", side_effect=answer) as model:
            with patch.object(coach, "render", side_effect=OSError):
                coach.process(self.folder)
            self.assertEqual(self.job.read_text(), "partial")
            self.assertTrue((self.folder/"feedback.txt").exists())
            coach.process(self.folder)
            self.assertEqual(model.call_count, 1)
        self.assertEqual(self.job.read_text(), "done")
        self.assertAlmostEqual(coach.duration(self.folder/"coach.mp4"), 6, places=1)
        self.assertEqual(json.loads((self.folder/"analysis.json").read_text())["count"], 3)


if __name__ == "__main__":
    unittest.main()
