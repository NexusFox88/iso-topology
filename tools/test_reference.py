"""Run the published examples in an empty working directory against this checkout."""
import json
import os
from pathlib import Path
import socket
import subprocess
import tempfile
import time
import unittest
from urllib.error import HTTPError
from urllib.request import Request, urlopen
import xml.etree.ElementTree as ET

from reference import ROOT, DOCS, blocks, compare, page, routes


class ReferenceTests(unittest.TestCase):
    def test_missing_page(self):
        config = json.loads((DOCS / "docs.json").read_text())
        nav = config["navigation"]["languages"][1]["tabs"]
        next(t for t in nav if t.get("groups") and t["groups"][0]["pages"][0] == "zh/reference")["groups"][0]["pages"].pop()
        with self.assertRaisesRegex(ValueError, "navigation"):
            routes(config)

    def test_changed_example_and_missing_row(self):
        for name, before, after in [
            ("examples", "validate scene.d2", "validate other.d2"),
            ("options", "| `--layout ENGINE`", "removed"),
        ]:
            slug = "reference/" + name
            cn = page("zh/" + slug).read_text().replace(before, after)
            with self.assertRaisesRegex(ValueError, "differ"):
                compare(slug, page(slug).read_text(), cn)

    def test_examples(self):
        with tempfile.TemporaryDirectory() as folder:
            work = Path(folder)
            env = dict(os.environ, PATH=folder + os.pathsep + os.environ["PATH"], NO_PROXY="localhost,127.0.0.1")
            for name in ("isotopo", "isotopo-mcp"):
                subprocess.run(["go", "build", "-o", str(work / name), "./cmd/" + name], cwd=ROOT, check=True)

            def shell(command):
                return subprocess.check_output(["bash", "-eo", "pipefail", "-c", command],
                                               cwd=work, env=env, timeout=30, text=True)

            def svg(data):
                self.assertEqual(ET.fromstring(data).tag.rsplit("}", 1)[-1], "svg")

            def run_go(source):
                program = work / "main.go"
                program.write_text(source)
                svg(subprocess.check_output(["go", "run", str(program)], cwd=ROOT, timeout=90))

            # The locale gate checks every fenced block byte-for-byte.
            examples = blocks(page("reference/examples").read_text())
            cli, design, serve, curl, mcp, program, setup = (text for _, text in examples)
            self.assertEqual(json.loads(shell(cli.splitlines()[0] + "\n" + cli.splitlines()[1]))["issues"], [])
            shell(cli)
            svg((work / "out/topology.svg").read_bytes())
            self.assertTrue((work / "out/topology.html").stat().st_size)
            report = shell(design)
            self.assertEqual(json.loads(report[report.index("{"):])["connections"]["preserved"], 1)
            result = json.loads(shell(mcp))["result"]
            self.assertFalse(result["isError"])
            self.assertFalse(json.loads(result["content"][0]["text"])["issues"])
            run_go(program)
            self.assertIn("go run . > diagram.svg", setup)
            run_go(next(text for lang, text in blocks(page("reference/api").read_text()) if lang == "go"))

            with socket.socket() as sock:
                sock.bind(("127.0.0.1", 0))
                port = str(sock.getsockname()[1])
            base = "http://127.0.0.1:" + port + "/api/"
            proc = subprocess.Popen(["bash", "-c", serve.strip().replace("8731", port).replace(" isotopo ", " exec isotopo ")],
                                    cwd=work, env=env, stdout=subprocess.DEVNULL)
            try:
                for _ in range(100):
                    try:
                        with urlopen(base + "source", timeout=1) as response:
                            etag = response.headers["ETag"]
                            original = response.read()
                        break
                    except OSError:
                        time.sleep(.1)
                else:
                    self.fail("Studio did not start")
                shell(curl.replace("8731", port))
                svg(json.loads((work / "preview.json").read_text())["svg"])
                self.assertEqual((work / "scene.d2").read_bytes(), original)
                self.assertTrue(etag)
                stale = Request(base + "save", data=b"api -> worker", headers={"If-Match": '"stale"'})
                with self.assertRaises(HTTPError) as error:
                    urlopen(stale, timeout=3)
                self.assertEqual(error.exception.code, 412)
                self.assertEqual((work / "scene.d2").read_bytes(), original)
            finally:
                proc.terminate()
                proc.wait(timeout=5)


if __name__ == "__main__":
    unittest.main()
