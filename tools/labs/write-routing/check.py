"""Check one database cluster in a saved JSON project, offline."""
import argparse
from collections import Counter
import json
from pathlib import Path
import subprocess
import tempfile
import xml.etree.ElementTree as ET

HERE = Path(__file__).resolve().parent
TARGETS = {"read": ("primary", "replica"), "write": ("primary",), "replicate": ("replica",)}


def inspect(project, policy, svg=None):
    if project["version"] != 1 or project["format"] != "json":
        raise ValueError("Use a version 1 project with JSON source for this lab.")
    scene = json.loads(project["source"])["nodes"]["scene"]
    nodes = {part["id"] for part in scene["parts"]}
    if len(nodes) != len(scene["parts"]):
        raise ValueError("Duplicate node ID")
    findings = []
    pairs, seen = Counter(), Counter()
    for edge in scene["connectors"]:
        port = edge["from"]
        source, target = port.split(".")[0], edge["to"].split(".")[0]
        pairs[source, target] += 1
        seen[port] += 1
        operation = policy["operations"].get(port)
        role = policy["roles"].get(target)
        required = TARGETS.get(operation, ())
        # Only a primary can originate replication. A missing binding must
        # never turn a write into a read by default.
        if (not required or role not in ("primary", "replica") or
                source not in nodes or target not in nodes):
            reason = "unclassified"
        elif operation == "replicate" and policy["roles"].get(source) != "primary":
            reason = "replication requires a primary source"
        elif role not in required:
            reason = "wrong target"
        else:
            continue
        findings.append(dict(reason=reason, source=source, operation=operation,
                             destination=target, actual_role=role, required_roles=required))
    for port in sorted(set(policy["operations"]) | set(seen)):
        if seen[port] != 1:
            findings.append(dict(reason="missing or ambiguous binding", port=port, count=seen[port]))
    export = "unchecked"
    if svg is not None:
        drawn = Counter((e.get("data-from"), e.get("data-to"))
                        for e in ET.parse(svg).iter() if "data-connector" in e.attrib)
        export = "match" if drawn == pairs else "stale"
    return dict(routing="fail" if findings else "pass", findings=findings, export=export)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("project", type=Path, nargs="?")
    parser.add_argument("--svg", type=Path)
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args()
    if args.svg and not args.project:
        parser.error("--svg needs a project")
    policy = json.loads((HERE / "access.json").read_text())
    results = {}
    ok = True
    cases = [(args.project, "pass")] if args.project else [
        (HERE / "correct.isotopo.json", "pass"), (HERE / "misrouted.isotopo.json", "fail")]
    for path, expected in cases:
        with tempfile.TemporaryDirectory() as tmp:
            svg = args.svg
            if not args.project:
                subprocess.run(["isotopo", "render", "--report", path, tmp], check=True,
                               stdout=subprocess.DEVNULL)
                svg = Path(tmp) / "topology.svg"
            result = inspect(json.loads(path.read_text()), policy, svg)
        results[path.name] = result
        ok &= result["routing"] == expected and result["export"] != "stale"
        if expected == "fail":
            ok &= (len(result["findings"]) == 1 and result["findings"][0] == dict(
                reason="wrong target", source="billing", operation="write",
                destination="replica", actual_role="replica", required_roles=("primary",)))
        if not args.json:
            print(path.name, "routing", result["routing"], "export", result["export"])
            for issue in result["findings"]:
                print(" ", issue["reason"], *(f"{k}={v}" for k, v in issue.items() if k != "reason"))
    if args.json:
        print(json.dumps(results, indent=2))
    return 0 if ok else 1


if __name__ == "__main__":
    raise SystemExit(main())
