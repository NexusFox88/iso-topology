"""The hosted pair must agree just as strictly as a full native run."""
import json
from pathlib import Path
import tempfile
import unittest

from verify import compare


class NativeReports(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.directory = Path(tmp.name)

    def reports(self, *platforms, drift=None):
        paths = []
        for i, platform in enumerate(platforms):
            path = self.directory / f"{i}.json"
            data = {
                "platform": platform,
                "packs": {"cloud": "v1"},
                "projects": {"network": {"sha256": str(i), "details": {}, "edges": ["a-b"]}},
                "local_pack": {"version": 1},
            }
            if i and drift:
                data[drift] = {}
            path.write_text(json.dumps(data), encoding="utf-8")
            paths.append(path)
        return paths

    def test_pair_and_full_run(self):
        compare(self.reports("Windows", "Linux"), linux_windows=True)
        compare(self.reports("Linux", "Darwin", "Windows"))

    def test_missing_extra_or_duplicate_report(self):
        for platforms in [(), ("Linux",), ("Windows",), ("Linux", "Darwin"),
                          ("Linux", "Windows", "Windows"), ("Linux", "Windows", "Darwin")]:
            with self.subTest(platforms=platforms), self.assertRaisesRegex(RuntimeError, "platform"):
                compare(self.reports(*platforms), linux_windows=True)
        with self.assertRaisesRegex(RuntimeError, "platform"):
            compare(self.reports("Linux", "Windows"))

    def test_logical_drift_still_fails(self):
        for section in ("projects", "packs", "local_pack"):
            with self.subTest(section=section), self.assertRaisesRegex(RuntimeError, "drift"):
                compare(self.reports("Linux", "Windows", drift=section), linux_windows=True)

