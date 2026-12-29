"""Build and verify the downloadable exercises. Run with --write after source changes."""
import argparse
import hashlib
import json
from pathlib import Path
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

ROOT = Path(__file__).resolve().parents[2]
ASSETS = ROOT / "docs/assets"
LABS = ASSETS / "labs"


def aws():
    with ZipFile(LABS / "aws-v1.zip") as old:
        files = {name: old.read(name) for name in old.namelist() if name != "SHA256SUMS"}
    files["check.py"] = Path(__file__).with_name("check_aws.py").read_bytes()
    files["README.md"] = files["README.md"].replace(
        b"It regenerates three text diffs.", b"It verifies the three text diffs."
    ) + b"""
Version 2 keeps the six original projects. Use Python 3.10 or later.
Run python3 check.py on the pristine files before trying your own edits.
It verifies checksums, compares the two web editors' native data with the
labels, icons and directed endpoints in the supplied SVGs, and checks the
saved positions. It does not open either web application.
Run python3 check.py --render with isotopo on PATH to additionally reopen
both iso projects offline, checking rendered labels, icons and endpoints.
Edit a separate copy so you can still check the original results.
"""
    return files


def claude():
    names = ("original.yaml", "queued.yaml", "queued.svg", "queued.png", "studio.png",
             "prompt.txt", "flow.mp4", "en.vtt", "zh.vtt", "original.isotopo.json",
             "start.isotopo.json", "studio.isotopo.json", "queued.isotopo.json")
    files = {name: (ASSETS / "claude-code" / name).read_bytes() for name in names}
    for name in ("README.md", "check.py", "labels.py"):
        files[name] = (ROOT / "tools/claude-example" / name).read_bytes()
    files["LICENSE"] = (ROOT / "LICENSE").read_bytes()
    return files


def field_notes():
    root = Path(__file__).with_name("field_notes")
    files = {
        path.relative_to(root).as_posix(): path.read_bytes()
        for path in root.rglob("*")
        if path.suffix in {".py", ".csv", ".md", ".txt"} and path.is_file()
    }
    for folder, name in (("sql_agent", "langchain-sql-agent"), ("supervisor", "langchain-multi-agent")):
        for ext in ("isotopo.json", "svg"):
            path = ASSETS / "field-notes" / f"{name}.{ext}"
            files[f"{folder}/{path.name}"] = path.read_bytes()
    for state in ("current", "pilot"):
        path = ASSETS / "solutions" / f"store-{state}.isotopo.json"
        files[f"network/{path.name}"] = path.read_bytes()
    files["LICENSE"] = (ROOT / "LICENSE").read_bytes()
    return files


def reviewer():
    files = {}
    for folder, name in [("aws", "aws-v2"), ("queue", "queue-v3"), ("kite", "kite-v1")]:
        with ZipFile(LABS / (name + ".zip")) as archive:
            for path in archive.namelist():
                files[f"{folder}/{path}"] = archive.read(path)
    for path in Path(__file__).with_name("reviewer").glob("*"):
        if path.is_file() and path.suffix in (".md", ".py", ".csv"):
            files[path.name] = path.read_bytes()

    def variant(name, target=None, replacement=None):
        doc = json.loads(files["queue/after.isotopo.json"])
        if target is None:
            doc["layout_state"]["positions"]["worker"]["x"] += 1
        else:
            if doc["source"].count(target) != 1:
                raise ValueError(f"{name}: expected exactly one {target}")
            doc["source"] = doc["source"].replace(target, replacement)
        files[f"queue/{name}.isotopo.json"] = (json.dumps(doc, indent=2) + "\n").encode()

    variant("moved-worker")
    variant("wrong-target", "to: worker.port-left", "to: db.port-front")
    variant("detour", "to: api.port-left", """to: api.port-left
      waypoints:
      - {wx: -210, wy: -19}
      - {wx: -210, wy: -115}
      - {wx: -175, wy: -115}
      - {wx: -175, wy: -19}""")
    return files


def review_edits():
    root = Path(__file__).with_name("review_edits")
    files = {name: (root / name).read_bytes() for name in ("check.py", "README.md", "results.csv")}
    files["LICENSE"] = (ROOT / "LICENSE").read_bytes()
    with ZipFile(ASSETS / "read-routing/handoff.zip") as archive:
        files["reads/start.isotopo.json"] = archive.read("studio.isotopo.json")
        files["answers/reads.isotopo.json"] = archive.read("proposed.isotopo.json")
    project = json.loads(files["answers/reads.isotopo.json"])
    write = "orders.port-right, to: primary.port-left"
    if project["source"].count(write) != 1:
        raise ValueError("Expected one order write")
    project["source"] = project["source"].replace(write, "orders.port-right, to: replica.port-left")
    files["answers/wrong-writer.isotopo.json"] = (json.dumps(project, indent=2) + "\n").encode()
    with ZipFile(LABS / "reviewer-v1.zip") as archive:
        for src, dst in [("before", "queue/start"), ("after", "answers/queue"),
                         ("moved-worker", "answers/moved-worker"), ("wrong-target", "answers/wrong-target")]:
            files[dst + ".isotopo.json"] = archive.read("queue/" + src + ".isotopo.json")
    return files


def check_bundle(name, files, write):
    files["SHA256SUMS"] = "".join(
        f"{hashlib.sha256(data).hexdigest()}  {path}\n" for path, data in sorted(files.items())
    ).encode()
    if write:
        with ZipFile(LABS / name, "w") as archive:
            for path, data in sorted(files.items()):
                archive.writestr(ZipInfo(path), data, compress_type=ZIP_DEFLATED)
    with ZipFile(LABS / name) as archive:
        if sorted(archive.namelist()) != sorted(files) or any(
            archive.read(path) != data for path, data in files.items()
        ):
            raise SystemExit(f"{name} differs from sources. Run python3 tools/labs/pack.py --write")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--write", action="store_true")
    options = parser.parse_args()
    check_bundle("aws-v2.zip", aws(), options.write)
    check_bundle("claude-labels-v1.zip", claude(), options.write)
    check_bundle("reviewer-v1.zip", reviewer(), options.write)
    check_bundle("field-notes-v1.zip", field_notes(), options.write)
    check_bundle("reviewer-v2.zip", review_edits(), options.write)
