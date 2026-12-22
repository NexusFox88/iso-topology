"""Replay the maintainer fixtures with the installed CLI and no model calls."""
import base64
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
from xml.etree import ElementTree as ET

ROOT = Path(__file__).resolve().parent


def require(condition, message):
    if not condition:
        raise SystemExit(message)


def run(folder, *command):
    result = subprocess.run(command, cwd=folder, capture_output=True)
    require(result.returncode == 0, f"{command[0]} failed: " + result.stderr.decode(errors="replace"))
    return result.stdout


def review_queue():
    folder = ROOT / "queue"
    run(folder, sys.executable, "check.py")

    def review(name):
        return json.loads(run(folder, "isotopo", "review", "before.isotopo.json",
                              name + ".isotopo.json", "--json"))

    clean = review("after")
    require(clean["nodes"] == {"added": ["queue"]}, "Unexpected node change")
    require(clean["routes"] == {"unchanged": 4}, "An original route changed")
    require(clean["connections"]["preserved"] == 4, "Lost a connection")
    require(len(clean["connections"]["removed"]) == 1, "Expected one removal")
    added = clean["connections"]["added"]
    require(len(added) == 2, "Expected two additions")
    print("PASS  Queue added. Five original positions and four routes preserved.")
    for issue in clean["after"].get("defects", []):
        print("      Reference diagnostic:", issue["kind"], issue["message"])

    moved = review("moved-worker")["nodes"]["moved"]
    require(len(moved) == 1 and moved[0]["id"] == "worker" and
            moved[0]["after"][0] - moved[0]["before"][0] == 1, "Missing Worker shift")
    with tempfile.TemporaryDirectory() as tmp:
        for name in ["after", "moved-worker"]:
            run(folder, "isotopo", "design", name + ".isotopo.json", Path(tmp) / name)
        def svg(name):
            return (Path(tmp) / name / "topology.svg").read_bytes()

        require(svg("after") == svg("moved-worker"), "Expected byte-identical renders")
    print("PASS  Worker moved one saved unit. Both SVGs still match byte for byte.")

    wrong = review("wrong-target")["connections"]
    require(len(wrong["added"]) == len(added) and wrong["preserved"] == 4 and
            wrong["removed"] == clean["connections"]["removed"] and
            {"from": "queue.port-right", "to": "db.port-front"} in wrong["added"],
            "Expected the same count with Queue pointing to Postgres")
    print("PASS  Same edge count. Queue sends jobs to Postgres instead of Worker.")

    changes = review("detour")["routes"]["changed"]
    require(len(changes) == 1 and changes[0]["from"] == "client.port-right" and
            changes[0]["to"] == "api.port-left" and changes[0]["before"]["bends"] == 0
            and changes[0]["after"]["bends"] == 4, "Missing Client to API detour")
    print("PASS  Client to API acquired four bends.")


def handoff():
    folder = ROOT / "kite"
    with tempfile.TemporaryDirectory() as tmp:
        isolated = Path(tmp)
        for name in ["draft", "kite"]:
            project = shutil.copy(folder / (name + ".isotopo.json"), isolated)
            run(isolated, "isotopo", "design", project, name)
            svg = ET.parse(isolated / name / "topology.svg")
            nodes = svg.findall(".//*[@data-part-id]")
            require(len(nodes) == 7, "Expected seven parcel services")
            for node in nodes:
                key = node.get("data-part-id")
                if key == "dispatch" and name == "kite":
                    key = "kite"
                    require("Kite Hub" in "".join(node.itertext()), "Missing new hub name")
                mark = (folder / "brand" / (key + ".svg")).read_bytes()
                expected = "data:image/svg+xml;base64," + base64.b64encode(mark).decode()
                require(node.find(".//{*}image").get("href") == expected, f"Wrong logo on {key}")
    print("PASS  Seven embedded logos in each isolated render, including the hub replacement.")


def main():
    require(shutil.which("isotopo"), "Install the native isotopo CLI (v0.26.0 or newer) on PATH.")
    print(run(ROOT, "isotopo", "version").decode().strip())
    for line in (ROOT / "SHA256SUMS").read_text(encoding="utf-8").splitlines():
        digest, name = line.split("  ", 1)
        path = ROOT / name
        require(path.is_file() and hashlib.sha256(path.read_bytes()).hexdigest() == digest,
                f"{name} changed. Run the checks on a fresh copy.")
    run(ROOT / "aws", sys.executable, "check.py", "--render")
    print("PASS  AWS redrive from Jobs to DLQ. Four original positions preserved.")
    review_queue()
    handoff()


if __name__ == "__main__":
    main()
