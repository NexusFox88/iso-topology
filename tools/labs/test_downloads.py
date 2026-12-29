"""Run the shipped exercises outside the checkout, including stale export cases."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from zipfile import ZipFile

ROOT = Path(__file__).resolve().parents[2]


class Downloads(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        tmp = tempfile.TemporaryDirectory()
        cls.addClassCleanup(tmp.cleanup)
        binary = Path(tmp.name) / ("isotopo.exe" if os.name == "nt" else "isotopo")
        subprocess.run(["go", "build", "-o", binary, "./cmd/isotopo"], cwd=ROOT, check=True)
        cls.env = dict(os.environ, PATH=tmp.name + os.pathsep + os.environ["PATH"])

    def unpack(self, name):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.folder = Path(tmp.name)
        with ZipFile(ROOT / "docs/assets/labs" / (name + ".zip")) as exercise:
            exercise.extractall(self.folder)

    def check(self, *args, error=None):
        result = subprocess.run([sys.executable, "check.py", *args], env=self.env,
                                cwd=self.folder, text=True, capture_output=True)
        if error:
            self.assertNotEqual(result.returncode, 0)
            self.assertIn(error, result.stderr)
        else:
            self.assertEqual(result.returncode, 0, result.stderr)

    def test_review_edits(self):
        self.unpack("reviewer-v2")
        self.check()
        for task, name, error in [("reads", "wrong-writer", "orders.port-right"),
                                  ("queue", "moved-worker", "worker moved"),
                                  ("queue", "wrong-target", "db.port-front")]:
            self.check(task, f"answers/{name}.isotopo.json", error=error)
        candidate = self.folder / "mine.isotopo.json"
        original = (self.folder / "answers/queue.isotopo.json").read_bytes()
        candidate.write_bytes(original.replace(b"#263D50", b"#243D58"))
        self.assertNotEqual(original, candidate.read_bytes())
        (self.folder / "answers").rename(self.folder / "hidden")
        snapshot = candidate.read_bytes()
        self.check("queue", candidate.name)
        self.assertEqual(snapshot, candidate.read_bytes())

    def test_field_notes(self):
        self.unpack("field-notes-v1")
        for script, expected in [
            ("sql_agent/totals.py", "60   matches"),
            ("network/check.py", "physical jack differs"),
        ]:
            result = subprocess.run([sys.executable, script], cwd=self.folder,
                                    text=True, capture_output=True, check=True)
            self.assertIn(expected, result.stdout)
        for name in ("sql_agent/langchain-sql-agent", "supervisor/langchain-multi-agent"):
            output = self.folder / (name + "-render")
            subprocess.run(["isotopo", "render", "--projection", "iso", name + ".isotopo.json", output],
                           env=self.env, cwd=self.folder, check=True)
            self.assertEqual((output / "topology.svg").read_bytes(), (self.folder / (name + ".svg")).read_bytes())

    def test_aws_original_and_reopened(self):
        self.unpack("aws-v2")
        self.check()
        self.check("--render")

    def test_swapped_buckets_with_stale_svg(self):
        self.unpack("aws-v2")
        source = self.folder / "iso-after.yaml"
        project = self.folder / "iso-after.isotopo.json"
        doc = json.loads(project.read_bytes())
        swapped = source.read_text().replace("S3 Uploads", "TEMP").replace(
            "S3 Results", "S3 Uploads").replace("TEMP", "S3 Results")
        source.write_text(swapped)
        doc["source"] = swapped
        project.write_text(json.dumps(doc))
        self.check(error="iso-after.isotopo.json changed")
        # Check semantics even if someone regenerated the checksums and source diff.
        from check_aws import EDGES, NAMES, check_svg
        icons = json.loads((self.folder / "axo-after.json").read_bytes())["icons"]
        with tempfile.TemporaryDirectory() as out:
            subprocess.run(["isotopo", "design", project, out], env=self.env,
                           cwd=self.folder, check=True, capture_output=True)
            with self.assertRaisesRegex(ValueError, "wrong node labels"):
                check_svg(Path(out) / "topology.svg", NAMES, EDGES,
                          {i["name"]: i["url"] for i in icons})

    def test_claude_replay_and_wrong_write(self):
        self.unpack("claude-labels-v1")
        self.check()
        svg = self.folder / "queued.svg"
        svg.write_text(svg.read_text().replace('data-from="render" data-to="log"',
                                               'data-from="file" data-to="log"'))
        self.check(error="('file', 'log')")

    def test_reviewer_kit_replays_and_rejects_tampering(self):
        self.unpack("reviewer-v1")
        self.check()
        source = self.folder / "queue" / "wrong-target.isotopo.json"
        source.write_bytes((self.folder / "queue" / "after.isotopo.json").read_bytes())
        self.check(error="queue/wrong-target.isotopo.json changed")
