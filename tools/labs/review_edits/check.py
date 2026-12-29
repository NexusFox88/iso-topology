"""Check a proposed edit against the task, without opening a reference answer."""
import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parent
TASKS = {
    "reads": ([], [("reports.port-back", "primary.port-front")],
              [("reports.port-right", "replica.port-front")]),
    "queue": (["queue"], [("api.port-front", "worker.port-left")],
              [("api.port-front", "queue.port-back"), ("queue.port-right", "worker.port-left")]),
}


def check(task, candidate):
    before = ROOT / task / "start.isotopo.json"
    result = subprocess.run(["isotopo", "review", before, candidate.resolve(), "--json"],
                            capture_output=True, text=True, timeout=90)
    if result.returncode:
        raise ValueError(result.stderr or result.stdout or "Review failed")
    report = json.loads(result.stdout)
    nodes, edges = report["nodes"], report["connections"]
    added, remove, add = TASKS[task]
    errors = []
    if nodes.get("added", []) != added or nodes.get("removed"):
        errors.append(f"Keep the original node IDs. Expected additions: {added}")
    for move in nodes.get("moved", []):
        errors.append(f"{move['id']} moved from {move['before']} to {move['after']}")
    for item in nodes.get("changed", []):
        for field in item["fields"]:
            if not field.startswith("style"):
                errors.append(f"{item['id']} changed {field}")
    for action, expected in [("added", add), ("removed", remove)]:
        actual = Counter((e["from"], e["to"]) for e in edges.get(action, []))
        if actual != Counter(expected):
            errors.append(f"Expected {action} endpoints {expected}, got {list(actual.elements())}")
    if edges["preserved"] != 4 or report["routes"]["unchanged"] != 4:
        errors.append("Keep the four other routes unchanged.")
    for change in edges.get("changed", []):
        if any(not field.startswith(("style", "stroke")) for field in change["fields"]):
            errors.append(f"Unexpected connection change: {change}")
    for problem in report["after"].get("defects", []):
        print("Inspect:", problem["kind"], problem["message"])
    return errors


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("task", choices=TASKS, nargs="?")
    parser.add_argument("candidate", type=Path, nargs="?")
    args = parser.parse_args()
    if bool(args.task) != bool(args.candidate):
        parser.error("Supply both task and candidate, or neither for a self-test.")
    for line in (ROOT / "SHA256SUMS").read_text().splitlines():
        digest, name = line.split("  ", 1)
        if args.task and name.startswith("answers/"):
            continue
        if hashlib.sha256((ROOT / name).read_bytes()).hexdigest() != digest:
            raise ValueError(f"Changed kit file: {name}. Start again and edit a copy.")
    if args.task:
        errors = check(args.task, args.candidate)
        if errors:
            print(*errors, file=sys.stderr, sep="\n")
            return 1
        print("PASS", args.task, "Edit matches the task. Check legibility separately.")
        return 0
    for task, name, reason in [
        ("reads", "reads", ""), ("queue", "queue", ""),
        ("reads", "wrong-writer", "orders.port-right"),
        ("queue", "moved-worker", "worker moved"),
        ("queue", "wrong-target", "db.port-front"),
    ]:
        errors = check(task, ROOT / "answers" / (name + ".isotopo.json"))
        if (not reason and errors) or (reason and reason not in " ".join(errors)):
            raise ValueError(f"Unexpected verdict for {name}: {errors}")
        print(name, "rejected as expected" if reason else "passed")
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (KeyError, ValueError, OSError, subprocess.SubprocessError) as exc:
        sys.exit(f"Cannot grade: {exc}")
