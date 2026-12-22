import copy
import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

from diff import compare, load

ROOT = Path(__file__).resolve().parents[2] / "docs/assets"


class DiffTests(unittest.TestCase):
    def test_changes(self):
        for base in ("articles/queue-edit", "aws-agent"):
            before, after = [
                load(ROOT / base / (name + ".isotopo.json"))
                for name in ("before", "after")
            ]
            report = compare(before, after)
            self.assertEqual((report["added"], report["moved"]), (["queue"], []))
            self.assertEqual(len(report["connected"]), 2)
            self.assertEqual(len(report["disconnected"]), 1)

    def test_preservation(self):
        a = load(ROOT / "read-routing/primary.isotopo.json")
        b = load(ROOT / "read-routing/replica.isotopo.json")
        self.assertEqual(
            compare(a, b)["connected"], [["reports.port-right", "replica.port-front"]]
        )
        self.assertFalse(compare(b, b)["changes"])
        for field in ("icon", "style", "offset"):
            c = copy.deepcopy(b)
            c["source"]["nodes"]["scene"]["parts"][0][field] = "unexpected"
            self.assertTrue(compare(b, c)["changes"])
        c = copy.deepcopy(b)
        c["layout_state"]["positions"]["orders"]["x"] += 1
        self.assertEqual(compare(b, c)["moved"], ["orders"])
        edges = c["source"]["nodes"]["scene"]["connectors"]
        edges.append(edges[0])
        self.assertEqual(len(compare(b, c)["connected"]), 1)
        edges[-1] = dict(edges[0], to="primary.port-right")
        self.assertEqual(compare(b, c)["connected"][0][1], "primary.port-right")

    def test_strict_review_exit_codes(self):
        start = ROOT / "read-routing/primary.isotopo.json"
        script = Path(__file__).with_name("diff.py")
        with tempfile.TemporaryDirectory() as directory:
            target = Path(directory) / "approved.json"
            candidate = Path(directory) / "proposed.json"
            raw = json.loads(start.read_text())
            source = raw["source"]
            self.assertIn("label: Orders", source)

            def write(path, label):
                text = source.replace("label: Orders", "label: " + label)
                path.write_text(json.dumps(dict(raw, source=text)))

            write(target, "on")
            cmd = [sys.executable, script, start, candidate, "--expect", target]
            for label, code in [(None, 2), ("on", 0), ("yes", 1)]:
                if label:
                    write(candidate, label)
                result = subprocess.run(cmd, capture_output=True)
                self.assertEqual(result.returncode, code, result.stderr)
                if code == 1:
                    diff = json.loads(result.stdout)["unexpected"]
                    self.assertEqual(len(diff), 1)
                    self.assertEqual(diff[0]["path"], ["nodes", "orders", "label"])

    def test_bad_input(self):
        raw = json.loads((ROOT / "read-routing/primary.isotopo.json").read_text())
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "input.json"
            for text in (
                '{"version":1,"version":1}',
                json.dumps(dict(raw, source=raw["source"] + "\nnodes: {}\n")),
                json.dumps(
                    dict(raw, source=raw["source"].replace("id: orders", "id: primary"))
                ),
            ):
                path.write_text(text)
                with self.assertRaises(ValueError):
                    load(path)


class VisualContracts(unittest.TestCase):
    def test_authored_label_spacing(self):
        for name in (
            "architecture-container-view",
            "clickhouse-hub",
            "cases/duckdb-workbench",
            "cases/langchain-agent-loop",
            "cases/star-schema",
            "cases/snowflake-schema",
            "cases/data-pipeline",
            "cases/report-generation",
            "cases/report-retrieve",
            "cases/daytona-dev-workspace",
            "cases/saas-tenant-isolation",
        ):
            with self.subTest(name=name):
                svg = (ROOT / (name + ".svg")).read_text()
                self.assertIn('data-connector-label="', svg)
                self.assertNotIn('data-label-placement="blocked"', svg)
