"""Reproduce the C17 ticket locally. Requires Python 3.9+, isotopo and isotopo-mcp."""
import argparse
import json
from pathlib import Path
import subprocess
import tempfile

HERE = Path(__file__).resolve().parent


def load(path):
    return json.loads(path.read_text(encoding="utf-8"))


def patch(source):
    # These literal edits are specific to this frozen exercise. Fail on drift.
    for old, new in [
        ("from: sw_a.port-front\n      to: build.port-back",
         "from: sw_b.port-right\n      to: build.port-left"),
        ("label: C17 · A08", "label: C17 · B08"),
    ]:
        if source.count(old) != 1:
            raise ValueError("Expected one occurrence of " + old)
        source = source.replace(old, new)
    return source


def mcp(name, **arguments):
    request = dict(jsonrpc="2.0", id=1, method="tools/call",
                   params=dict(name=name, arguments=arguments))
    raw = subprocess.check_output(["isotopo-mcp"], input=json.dumps(request) + "\n",
                                  encoding="utf-8", timeout=90)
    result = json.loads(raw)["result"]
    text = result["content"][0]["text"]
    if result.get("isError"):
        raise RuntimeError(text)
    return json.loads(text)


def check(candidate):
    base = HERE / "before.isotopo.json"
    rule = HERE / "ticket.json"
    outcome = subprocess.run(["isotopo", "verify", base, candidate, "--expect", rule])
    if outcome.returncode:
        return outcome.returncode
    before, after = load(base), load(candidate)
    if after["source"] != patch(before["source"]) or after["layout_state"] != before["layout_state"]:
        print("C17 mismatch. Only the endpoint pair and A08 → B08 label may change.")
        return 1
    print("C17 source and saved layout match the ticket.")
    return 0


def replay():
    base = load(HERE / "before.isotopo.json")
    with tempfile.TemporaryDirectory() as folder:
        out = Path(folder).resolve()
        result = mcp("iso_design", dsl=patch(base["source"]), format=base["format"],
                     previous=base["layout_state"], output_dir=str(out))
        if result.get("defects") or result.get("issues"):
            raise RuntimeError((result.get("defects"), result.get("issues")))
        candidate = out / "project.isotopo.json"
        if check(candidate):
            return 1
        for path, expected in [(candidate, "pass"), (HERE / "wrong.isotopo.json", "violation")]:
            report = mcp("iso_review", before=base, after=load(path), expect=load(HERE / "ticket.json"))
            print("iso_review", path.name, report["status"])
            if report["status"] != expected:
                raise RuntimeError(report)
        if load(candidate) != load(HERE / "office-network.isotopo.json"):
            raise RuntimeError("Replayed project differs from the published project")
    return 0


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", type=Path, help="Check your proposed project instead of replaying the edit")
    args = parser.parse_args()
    raise SystemExit(check(args.check) if args.check else replay())
