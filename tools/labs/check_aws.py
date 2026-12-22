"""Check the six supplied AWS projects. Use --render to reopen both iso projects."""
import argparse
from collections import Counter
from difflib import unified_diff
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile
from xml.etree import ElementTree as ET

ROOT = Path(__file__).resolve().parent
NAMES = {"src": "S3 Uploads", "sqs": "SQS Jobs", "resize": "Lambda", "dst": "S3 Results", "dlq": "SQS DLQ"}
EDGES = [("src", "sqs"), ("sqs", "resize"), ("resize", "dst"), ("sqs", "dlq")]


def require(ok, msg):
    if not ok:
        raise ValueError(msg)


def unique(rows, field):
    result = {row["id"]: row[field] for row in rows}
    require(len(result) == len(rows), "duplicate item ID")
    return result


def check_svg(path, names, edges, icons):
    root = ET.parse(path)
    parts = root.findall(".//*[@data-part-id]")
    labels = {e.get("data-part-id"): "".join(e.find(".//{*}text").itertext()) for e in parts}
    require(len(parts) == len(names) and labels == names, f"{path.name}: wrong node labels {labels}")
    for e in parts:
        key = e.get("data-part-id")
        require(e.find(".//{*}image").get("href") == icons[key], f"{path.name}: wrong icon on {key}")
    links = [(e.get("data-from"), e.get("data-to")) for e in root.findall(".//*[@data-connector]")]
    require(Counter(links) == Counter(edges), f"{path.name}: wrong edges {links}")


def inspect(tool, revision, names, edges, icons, cli):
    stem = ROOT / f"{tool}-{revision}"
    if tool == "iso":
        project = stem.with_suffix(".isotopo.json")
        doc = json.loads(project.read_bytes())
        text = stem.with_suffix(".yaml").read_text(encoding="utf-8")
        require(doc["source"] == text, f"{revision}: project differs from YAML")
        points = doc["layout_state"]["positions"]
        check_svg(stem.with_suffix(".svg"), names, edges, icons)
        if cli:
            with tempfile.TemporaryDirectory() as tmp:
                subprocess.run([cli, "design", project, tmp], check=True)
                out = Path(tmp)
                saved = json.loads((out / "project.isotopo.json").read_bytes())
                require(saved["layout_state"]["positions"] == points, f"{revision}: layout drift")
                require(saved["source"] == text, f"{revision}: source drift")
                check_svg(out / "topology.svg", names, edges, icons)
    else:
        doc = json.loads(stem.with_suffix(".json").read_bytes())
        view, = doc["views"]
        points = unique(view["items"], "tile")
        require(unique(doc["items"], "name") == names, f"{stem.name}: wrong node names")
        sprites = unique(doc["icons"], "url")
        for item in doc["items"]:
            key = item["id"]
            require(item.get("label", item["name"]) == names[key], f"{stem.name}: wrong label on {key}")
            require(sprites[item["icon"]] == icons[key], f"{stem.name}: wrong icon on {key}")
        links = [tuple(a["ref"]["item"] for a in c["anchors"]) for c in view["connectors"]]
        require(Counter(links) == Counter(edges), f"{stem.name}: wrong edges {links}")
        text = json.dumps(doc, indent=2, sort_keys=True, ensure_ascii=False)
    require(points.keys() == names.keys(), f"{stem.name}: wrong positions")
    return points, text


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--render", action="store_true", help="also run the installed isotopo CLI")
    args = parser.parse_args()
    # A stale export cannot prove that its edited project is correct. Bind each
    # supplied input and output to the published exercise before inspecting it.
    for line in (ROOT / "SHA256SUMS").read_text().splitlines():
        digest, name = line.split("  ", 1)
        require(Path(name).name == name and hashlib.sha256((ROOT / name).read_bytes()).hexdigest() == digest,
                f"{name} changed. Use an unchanged copy of this exercise.")
    catalog = json.loads((ROOT / "axo-after.json").read_bytes())
    icons = {i["name"]: i["url"] for i in catalog["icons"]}
    for tool in ("axo", "foss", "iso"):
        before, after = [
            inspect(tool, revision, names, edges, icons, "isotopo" if args.render else None)
            for revision, names, edges in [
                ("before", {k: v for k, v in NAMES.items() if k != "dlq"}, EDGES[:-1]),
                ("after", NAMES, EDGES),
            ]
        ]
        require(all(after[0][k] == v for k, v in before[0].items()), f"{tool}: existing node moved")
        diff = list(unified_diff(before[1].splitlines(), after[1].splitlines(),
                                 fromfile="before", tofile="after", lineterm=""))
        require(diff == (ROOT / f"{tool}.diff").read_text(encoding="utf-8").splitlines(),
                f"{tool}: unexpected source diff")
        print(tool, "PASS. Four original positions preserved. Diff lines added/removed:",
              sum(s.startswith("+") for s in diff[2:]), sum(s.startswith("-") for s in diff[2:]))
    print("Checked supplied files." if not args.render else "Reopened both iso projects and checked their rendered diagrams.")


if __name__ == "__main__":
    main()
