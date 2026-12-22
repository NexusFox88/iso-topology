"""Check two diagram revisions. Python 3.10+, installed isotopo CLI. No network."""

from pathlib import Path
from collections import Counter
import json, subprocess, tempfile, sys
from xml.etree import ElementTree as ET

base = {("client", "api"), ("api", "cache"), ("api", "db"), ("worker", "db")}
expected = [base | {("api", "worker")}, base | {("api", "queue"), ("queue", "worker")}]


def render(src, out, edges):
    subprocess.run(["isotopo", "design", str(src), str(out)], check=True)
    svg = (out / "topology.svg").read_bytes()
    actual = Counter(
        (e.get("data-from"), e.get("data-to"))
        for e in ET.fromstring(svg).iter()
        if "data-connector" in e.attrib
    )
    if actual != Counter(edges):
        raise ValueError(f"wrong edges in {src}: {actual}")
    project = json.loads((out / "project.isotopo.json").read_text())
    positions = project["layout_state"]["positions"]
    if set(positions) != {x for edge in edges for x in edge}:
        raise ValueError(f"unexpected node IDs in {src}")
    return positions, svg


if len(sys.argv) not in (1, 3):
    sys.exit("python3 check.py [before.isotopo.json after.isotopo.json]")
with tempfile.TemporaryDirectory() as tmp:
    paths = sys.argv[1:] or ["before.isotopo.json", "after.isotopo.json"]

    # A render may restore authored offsets and hide a stale saved position.
    saved = [
        json.loads(Path(src).read_text(encoding="utf-8"))["layout_state"]["positions"]
        for src in paths
    ]
    for i, positions in enumerate(saved):
        if set(positions) != {node for edge in expected[i] for node in edge}:
            sys.exit(f"unexpected saved node IDs in {paths[i]}")
    for key, old in saved[0].items():
        if saved[1][key] != old:
            sys.exit(f"{key} moved or changed dimensions in the saved project")

    for i, src in enumerate(paths):
        out = Path(tmp) / str(i)
        original = render(src, out, expected[i])
        if (
            render(out / "project.isotopo.json", Path(tmp) / f"repeat{i}", expected[i])
            != original
        ):
            sys.exit(f"output changed after reopening {src}")
        if saved[i] != original[0]:
            sys.exit(f"saved positions disagree with rendered positions in {src}")
    print("PASS: 5 original positions, 5 then 6 edges, both SVGs stable after reopen.")
