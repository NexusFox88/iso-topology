import json
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from xml.etree import ElementTree as ET
from paths import animate
from passive import load, NS


class TestVector(unittest.TestCase):
    def test_selected_only(self):
        root = load("payment.svg")
        before = [(x.get("d"), x.text) for x in root.iter()]
        steps = json.loads(Path("steps.json").read_text())
        steps[-1]["direction"] = "reverse"
        tree = ET.fromstring(animate(root, steps))
        groups = {x.get("id"): x for x in tree.iter(f"{{{NS}}}g") if x.get("class")=="edge"}
        paths = set()
        for key, group in groups.items():
            rails = group.findall(f"{{{NS}}}path")
            paths.add(rails[0].get("d"))
            if key == "hold":
                self.assertEqual(1, len(rails))
            else:
                self.assertEqual(rails[0].get("d"),rails[1].get("d"))
                group.remove(rails[1])
        self.assertEqual(3, len(paths))
        tree.remove(tree.find(f"{{{NS}}}style"))
        self.assertEqual(before, [(x.get("d"), x.text) for x in tree.iter()])

    def test_fail_closed(self):
        steps = json.loads(Path("steps.json").read_text())
        with self.assertRaises(ValueError):
            animate(load("payment.svg"), steps*2)
        with TemporaryDirectory() as directory:
            f = Path(directory) / "export.svg"
            for block in ('<script/>','<path onload="x"/>','<g id="x"/><g id="x"/>','<image/>','<path fill="url(x)"/>'):
                f.write_text(f'<svg xmlns="{NS}">{block}</svg>')
                with self.assertRaises(ValueError):
                    load(f)


if __name__ == "__main__":
    unittest.main()
