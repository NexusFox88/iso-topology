"""Build or verify the reproducible C17 download. Uses the CLI and MCP on PATH."""
import argparse
from difflib import unified_diff
import json
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory
from zipfile import ZipFile, ZipInfo, ZIP_DEFLATED

CASE = Path(__file__).resolve().parents[2] / "docs/assets/office-network"
PACK = CASE / "office-network.zip"
BEFORE = "before.isotopo.json"
AFTER = "office-network.isotopo.json"
FILES = (BEFORE, AFTER, "ticket.json", "wrong.isotopo.json", "replay.py", "README.txt",
         "c17.mp4", "c17-en.vtt", "c17-zh.vtt", "office-network-flat.svg",
         "office-network-flat.png", "office-network.svg", "office-network.png")


def run(*cmd, status=0):
    result = subprocess.run(cmd, capture_output=True, timeout=90)
    if result.returncode != status:
        raise RuntimeError((cmd, result.returncode, result.stdout[-500:], result.stderr[-500:]))
    return result.stdout


def build(tmp):
    files = {name: (CASE / name).read_bytes() for name in FILES}
    before, after = [json.loads(files[name])["source"] for name in (BEFORE, AFTER)]
    files["before.yaml"] = before.encode()
    files["office-network.yaml"] = after.encode()
    files["c17.diff"] = "".join(unified_diff(
        before.splitlines(True), after.splitlines(True), "a/network.yaml", "b/network.yaml"
    )).encode()
    for projection, suffix in [("top", "-flat"), ("iso", "")]:
        run("isotopo", "render", "--projection", projection, CASE / AFTER, tmp / projection)
        assert (tmp / projection / "topology.svg").read_bytes() == files["office-network" + suffix + ".svg"]
    motion = tmp / "motion"
    run("isotopo", "motion", "changes", CASE / BEFORE, CASE / AFTER, motion,
        "--expect", CASE / "ticket.json")
    for path in sorted(motion.iterdir()):
        files["motion/" + path.name] = path.read_bytes()
    review = json.loads(files["motion/review.json"])
    assert review["status"] == "pass"
    assert review["report"]["connections"]["preserved"] == 8
    assert review["report"]["routes"] == {"unchanged": 8}
    return files


def exercise(folder):
    script = folder / "replay.py"
    run(sys.executable, script)
    run(sys.executable, script, "--check", folder / "wrong.isotopo.json", status=1)
    # Correct graph, wrong jack. A geometric connection policy cannot distinguish them.
    wrong = folder / "jack.isotopo.json"
    wrong.write_bytes((folder / AFTER).read_bytes().replace(b"B08", b"B07"))
    run("isotopo", "verify", folder / BEFORE, wrong, "--expect", folder / "ticket.json")
    result = run(sys.executable, script, "--check", wrong, status=1)
    assert b"C17 mismatch" in result


def main(write):
    with TemporaryDirectory() as name:
        tmp = Path(name)
        files = build(tmp)
        if write:
            with ZipFile(PACK, "w") as z:
                for key, data in sorted(files.items()):
                    z.writestr(ZipInfo(key), data, compress_type=ZIP_DEFLATED)
            for key in ("c17.diff", "office-network.yaml"):
                (CASE / key).write_bytes(files[key])
        for key in ("c17.diff", "office-network.yaml"):
            assert (CASE / key).read_bytes() == files[key]
        with ZipFile(PACK) as z:
            assert sorted(z.namelist()) == sorted(files)
            for key, data in files.items():
                actual = z.read(key)
                if key == "motion/manifest.json":
                    # Local builds identify themselves as dev. Compare all content hashes.
                    x, y = json.loads(actual), json.loads(data)
                    x.pop("isotopo")
                    y.pop("isotopo")
                    assert x == y
                else:
                    assert data == actual, key
            z.extractall(tmp / "offline")
        exercise(tmp / "offline")
    print("PASS C17 projections, MCP edit, review, offline replay and two negative controls")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--write", action="store_true")
    main(parser.parse_args().write)
