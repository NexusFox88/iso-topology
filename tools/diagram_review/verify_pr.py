"""Check a proposed project against a trusted checkout and collect the two drawings."""

import argparse
from html import escape
import json
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory
from xml.etree import ElementTree as ET

HERE = Path(__file__).resolve().parent
ASSETS = HERE.parents[1] / "docs/assets"
CASES = {
    "store": ("solutions/store-current", "solutions/store-pilot", "Till 2", "lane1", "Till 1"),
    "replica": ("read-routing/primary", "read-routing/replica", "Reports", "orders", "Orders"),
}


def describe(case, verdict):
    _, _, expected, other_id, other_name = CASES[case]
    issues = verdict["violations"]
    edges = verdict["report"]["connections"]
    added = edges.get("added", [])
    target = json.loads((HERE / "rules" / (case + ".json")).read_text())["connections"]["add"][0]

    def route(edge):
        return str(edge["from"]) + " → " + str(edge["to"])

    names = {e[key].split(".")[0] for kind in ("added", "removed")
             for e in edges.get(kind, []) for key in ("from", "to")}
    if other_id in names:
        headline = f"{other_name} was rewired outside the approved {expected} change"
    elif verdict["status"] == "pass":
        headline = f"{expected} matches the approved change"
    else:
        headline = f"{expected} needs review ({verdict['status']})"
    actual = ", ".join(map(route, added)) or "no new connection"
    lines = [f"### {headline}", "", "Expected <code>" + escape(route(target)) +
             "</code> · Added <code>" + escape(actual) + "</code>", ""]
    for issue in issues:
        lines.append("- <code>" + escape(issue["rule"] + " " + issue["object"]) + "</code>")
    for item in verdict["unverified"]:
        lines.append("- Unverified <code>" + escape(route(item) + " — " + item["reason"]) + "</code>")
    lines.extend(["", "Download the review artifact for before.svg, after.svg and review.json.", "",
                  f"`isotopo verify before.isotopo.json after.isotopo.json --expect {case}.json --json`", ""])
    return "\n".join(lines)


def align_drawings(out):
    """Use a union viewport in scene coordinates. Never rescale the geometry."""
    ET.register_namespace("", "http://www.w3.org/2000/svg")
    ET.register_namespace("xlink", "http://www.w3.org/1999/xlink")
    frames = []
    bounds = []
    for name in ("before.svg", "after.svg"):
        svg = ET.parse(out / name).getroot()
        tx, ty = (float(svg.get("data-scene-t" + axis, "0")) for axis in "xy")
        x, y, w, h = map(float, svg.get("viewBox").split())
        bounds.append((x - tx, y - ty, x - tx + w, y - ty + h))
        frames.append((name, svg, tx, ty))
    left, top, right, bottom = (fn(values) for fn, values in zip((min, min, max, max), zip(*bounds)))
    for name, svg, tx, ty in frames:
        box = [f"{n:.4f}" for n in (left + tx, top + ty, right - left, bottom - top)]
        svg.set("viewBox", " ".join(box))
        svg.set("width", box[2])
        svg.set("height", box[3])
        bg = svg.find("./*[@data-layer='canvas-bg']")
        if bg is not None:
            bg.attrib.update(zip(("x", "y", "width", "height"), box))
        ET.ElementTree(svg).write(out / name, encoding="utf-8")


def check(case, candidate, out, cli):
    # Only the proposed JSON is read from the PR. Never search the proposed
    # checkout for rules, helpers or executables.
    base = ASSETS / (CASES[case][0] + ".isotopo.json")
    rule = HERE / "rules" / (case + ".json")
    out.mkdir(parents=True, exist_ok=False)
    before, after = [out / (name + ".isotopo.json") for name in ("before", "after")]
    before.write_bytes(base.read_bytes())
    after.write_bytes(candidate.read_bytes())
    (out / rule.name).write_bytes(rule.read_bytes())
    result = subprocess.run([cli, "verify", before, after, "--expect", rule, "--json"],
                            capture_output=True)
    if not result.stdout or result.returncode not in (0, 1, 2):
        print("No verdict. Check the two project files and trusted policy.", file=sys.stderr)
        return 2
    (out / "review.json").write_bytes(result.stdout)
    verdict = json.loads(result.stdout)
    (out / "summary.md").write_text(describe(case, verdict), encoding="utf-8")
    for path, name in ((before, "before"), (after, "after")):
        with TemporaryDirectory() as directory:
            subprocess.run([cli, "design", path, directory], check=True, capture_output=True)
            (out / (name + ".svg")).write_bytes((Path(directory) / "topology.svg").read_bytes())
    align_drawings(out)
    return result.returncode


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("case", choices=CASES)
    parser.add_argument("candidate", type=Path)
    parser.add_argument("out", type=Path, help="new artifact directory")
    parser.add_argument("--cli", default="isotopo")
    args = parser.parse_args()
    raise SystemExit(check(args.case, args.candidate, args.out, args.cli))
