"""Reproduce the label example offline and check each editable handoff."""
import json
import re
import sqlite3
import subprocess
import sys
import tempfile
from pathlib import Path
from xml.etree import ElementTree as ET

HERE = Path(__file__).resolve().parent
BUNDLED = (HERE / "original.yaml").is_file()
ROOT = HERE.parents[1] if not BUNDLED else HERE
ASSETS = HERE if BUNDLED else ROOT / "docs/assets/claude-code"


def project(name):
    return json.loads((ASSETS / (name + ".isotopo.json")).read_text())


def positions(doc):
    return doc["layout_state"]["positions"]


def edges(doc):
    # The original reply uses flow mappings. Studio uses block mappings.
    return sorted(re.findall(r"from: (\w+),?\s+to: (\w+)", doc["source"]))


def check_handoff():
    original, start, saved, queued = map(project, ["original", "start", "studio", "queued"])
    assert original["source"] == (ASSETS / "original.yaml").read_text()
    expected = [("render", "file"), ("render", "log"), ("submit", "render"), ("user", "submit")]
    for doc in original, start, saved:
        assert edges(doc) == expected
        assert set(positions(doc)) == {"user", "submit", "render", "file", "log"}
    assert 'label: Renderer' in start["source"]
    assert 'label: "Label maker"' in saved["source"] and 'label: "Label maker"' in queued["source"]
    assert positions(saved)["user"]["locked"]
    assert positions(saved)["user"]["y"] != positions(start)["user"]["y"]
    for key, pos in positions(saved).items():
        if key != "user":
            assert positions(start)[key] == pos
        assert positions(queued)[key] == pos
    expected.remove(("submit", "render"))
    assert edges(queued) == sorted(expected + [("submit", "queue"), ("queue", "render")])


def check_render(path, doc, name):
    svg = ET.parse(path)
    actual = sorted((e.get("data-from"), e.get("data-to"))
                    for e in svg.findall(".//*[@data-connector]"))
    assert actual == edges(doc), (name, actual)
    if name in ("studio", "queued"):
        text = svg.find(".//*[@data-part-id='render']//{*}text")
        assert "".join(text.itertext()) == "Label maker", name


def replay(out):
    subprocess.run([sys.executable, Path(__file__).with_name("labels.py").resolve(), "FX-42"],
                   cwd=out, check=True)
    assert "Order FX-42" in (out / "label.svg").read_text()
    with sqlite3.connect(out / "jobs.db") as db:
        assert db.execute("SELECT * FROM jobs").fetchall() == [("FX-42", "label.svg")]
    if BUNDLED:
        cli = "isotopo"
    else:
        cli = out / "isotopo"
        subprocess.run(["go", "build", "-o", cli, "./cmd/isotopo"], cwd=ROOT, check=True)
    subprocess.run([cli, "design", "--width", "1100", "--purpose", "explanation",
                    ASSETS / "original.yaml", out / "first"], check=True)
    for name in ("original", "start", "studio", "queued"):
        src = ASSETS / (name + ".isotopo.json")
        dest = out / name
        subprocess.run([cli, "design", src, dest], check=True)
        reopened = json.loads((dest / "project.isotopo.json").read_text())
        assert positions(reopened) == positions(project(name)), name
        assert reopened["source"] == project(name)["source"], name
        check_render(dest / "topology.svg", reopened, name)
    check_render(ASSETS / "queued.svg", project("queued"), "queued")
    # Standalone YAML encodes the drag as an offset. Studio keeps it in layout_state.
    subprocess.run([cli, "design", ASSETS / "queued.yaml", out / "standalone"], check=True)
    assert (out / "standalone/topology.svg").read_bytes() == (out / "queued/topology.svg").read_bytes()
    if not BUNDLED:
        assert (out / "queued/topology.svg").read_bytes() == (ASSETS / "queued.svg").read_bytes()


if __name__ == "__main__":
    if not __debug__:
        sys.exit("Please run without -O so the checks are enabled.")
    check_handoff()
    with tempfile.TemporaryDirectory() as directory:
        replay(Path(directory))
    print("PASS. FX-42 wrote label.svg and one SQLite row. Four projects reopened with expected endpoints and positions.")
