import json
import shutil
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import coach


def answer(data, work):
    return dict(previous="평가 보류", overview="합성 데이터", strength="좋은 장면",
                mistake="판단 보류", alternative="근거 부족", trend="", goal="10분 CS 60개",
                scenes=[dict(frame=0, caption="미니언 체력 확인 · 100%") ] if data["frames"] else [])


class Coaching(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.folder = Path(self.temp.name)/"20260101-020304-123"
        self.folder.mkdir()
        (self.folder/"match_data.json").write_text('{"lastObserved":{"creepScore":42}}')
        self.job = self.folder/"job"
        self.job.write_text("queued")

    def test_selection(self):
        events = [{"playerRole": "victim", "video": {"file": "b", "seconds": 41}}]
        points = coach.samples({"a": 600, "b": 600, "c": 155}, events)
        self.assertIn(("b", 35), points)
        self.assertIn(("b", 40), points)
        self.assertEqual({n for n, _ in points}, {"a", "b", "c"})
        self.assertLessEqual(len(points), 28)
        self.assertEqual(coach.samples({}, events), [])

    def test_only_trusted_frame_paths(self):
        result = answer({"frames": [1]}, None)
        result["scenes"][0].update(file="../../other.mp4", frame=-1)
        with self.assertRaises(ValueError):
            coach.validated(result, [{"file": "game_001_000.mp4"}])

    def test_stats_and_partial_failure(self):
        with patch.object(coach, "analyze", side_effect=ValueError):
            coach.process(self.folder)
        self.assertEqual(self.job.read_text(), "failed")
        with patch.object(coach, "analyze", side_effect=answer):
            coach.process(self.folder)
        self.assertEqual(self.job.read_text(), "stats")
        self.assertIn("10분 CS", (self.folder/"feedback.txt").read_text())

    @unittest.skipUnless(shutil.which("ffmpeg") and shutil.which("ffprobe") and
                         Path(coach.FONT).exists(), "macOS video tools required")
    def test_render_retry_without_second_request(self):
        coach.run(["ffmpeg", "-v", "error", "-f", "lavfi", "-i",
                   "testsrc2=size=960x540:rate=20:duration=3", "-c:v", "libx264",
                   "game_001_000.mp4"], self.folder)
        with patch.object(coach, "analyze", side_effect=answer) as model:
            with patch.object(coach, "render", side_effect=OSError):
                coach.process(self.folder)
            self.assertEqual(self.job.read_text(), "partial")
            self.assertTrue((self.folder/"feedback.txt").exists())
            coach.process(self.folder)
            self.assertEqual(model.call_count, 1)
        self.assertEqual(self.job.read_text(), "done")
        self.assertAlmostEqual(coach.duration(self.folder/"coach.mp4"), 6, places=1)
        self.assertEqual(json.loads((self.folder/"analysis.json").read_text())["count"], 1)


if __name__ == "__main__":
    unittest.main()
