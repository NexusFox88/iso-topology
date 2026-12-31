from pathlib import Path
import subprocess
import sqlite3
import sys
import tempfile
import unittest
import json

from inspect_export import inspect

ROOT = Path(__file__).resolve().parent


class SchemaTest(unittest.TestCase):
    def test_change(self):
        with tempfile.TemporaryDirectory() as folder:
            out = Path(folder) / "example"
            subprocess.run([sys.executable, ROOT / "examples/example.py", out], check=True)
            sample = out / "payments.sqlite"
            db = sqlite3.connect(sample)
            db.execute("INSERT INTO payments VALUES(99,'PRIVATE_FIELD',23)")
            db.commit()
            db.close()
            original = sample.read_bytes()
            subprocess.run([sys.executable, ROOT / "capture.py", sample, out / "check.json"], check=True)
            self.assertEqual(original, sample.read_bytes())
            self.assertNotIn("PRIVATE_FIELD", (out / "check.json").read_text())
            tool = ["node", ROOT / "cli.mjs"]
            subprocess.run(tool + ["catalog", out / "base.json", out / "schema"], check=True)
            subprocess.run(tool + ["drizzle", out / "base.json", out / "next.json", out / "review"], check=True)
            doc = json.loads((out / "review/evidence.json").read_text())
            self.assertEqual([doc["foreignKeysRemoved"], doc["foreignKeysAdded"]], [1, 1])
            old, new = doc["relations"]
            self.assertEqual(old["left"], ["org", "customer"])
            self.assertEqual(old["right"], ["org", "account"])
            self.assertNotEqual(old["to"], new["to"])
            self.assertEqual(new["onDelete"], "restrict")
            tables = {t["id"]: t["name"] for t in doc["tables"]}
            for kind in ["erd", "graphml"]:
                meta = inspect((ROOT / ("examples/payment." + kind)).read_bytes())
                link = meta["relationships"][0]
                names = lambda k: meta["entities"][link[k]]["name"]
                self.assertEqual((names("source"), names("target")), (tables[old["from"]], tables[old["to"]]))
                self.assertEqual(meta["entities"][link["source"]]["xy"], [70, 100])
                self.assertEqual(link["pairs"], [["org", "org"], ["customer", "account"]] if kind == "erd" else None)

    def test_xml(self):
        for value in ['<!DOCTYPE schema [<!ENTITY a SYSTEM "file:///not-here">]><diagram>&a;</diagram>',
                      '<!DOCTYPE diagram><diagram/>', '<!ENTITY b "x">']:
            for charset in ["utf-8", "utf-16"]:
                with self.assertRaises(ValueError):
                    inspect(value.encode(charset))


if __name__ == "__main__":
    unittest.main()
