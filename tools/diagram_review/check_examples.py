"""Replay downloadable examples against the current CLI, MCP server and review script."""

import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parents[2]
ASSETS = ROOT / "docs/assets"


def unpack(tmp, name):
    folder = tmp / name
    with zipfile.ZipFile(ASSETS / "labs" / (name + ".zip")) as archive:
        archive.extractall(folder)
    return folder


def read(file):
    return json.loads(file.read_text(encoding="utf-8"))


def kite(tmp):
    """Prove the Studio edit is local and both projects work without brand/."""
    import base64
    import yaml

    subprocess.run([sys.executable, ROOT / "tools/kite/pack.py"], check=True)
    kit = unpack(tmp, "kite-v1")
    subprocess.run([sys.executable, "embed.py"], check=True, cwd=kit)
    draft, final = [read(kit / f"{stem}.isotopo.json") for stem in ("draft", "kite")]
    assert (kit / "kite.yaml").read_text() == draft["source"]
    assert draft["layout_state"] == final["layout_state"]

    def icon(name):
        data = (kit / f"brand/{name}.svg").read_bytes()
        return "data:image/svg+xml;base64," + base64.b64encode(data).decode("ascii")

    before, after = [yaml.safe_load(p["source"]) for p in (draft, final)]
    nodes = {p["id"]: p for p in before["nodes"]["scene"]["parts"]}
    assert set(nodes) == set(draft["layout_state"]["positions"])
    assert len(nodes) == 7 and len(before["nodes"]["scene"]["connectors"]) == 6
    for name, part in nodes.items():
        assert part["icon"] == icon(name)
    assert nodes["dispatch"]["label"] == "Dispatch"
    nodes["dispatch"].update(label="Kite Hub", icon=icon("kite"))
    assert before == after, "Studio changed more than the hub mark and label"

    (kit / "brand").rename(kit / "originals")
    for stem, project in (("draft", draft), ("kite", final)):
        assert project["source"] == (ASSETS / "kite" / f"{stem}.yaml").read_text()
        folder = tmp / f"standalone-{stem}"
        folder.mkdir()
        file = f"{stem}.isotopo.json"
        (folder / file).write_bytes((kit / file).read_bytes())
        subprocess.run(["isotopo", "design", file, "review"], cwd=folder, check=True)
        reopened = read(folder / "review/project.isotopo.json")
        assert reopened["source"] == project["source"]
        assert reopened["layout_state"]["positions"] == project["layout_state"]["positions"]
        svg = (folder / "review/topology.svg").read_bytes()
        assert svg == (kit / f"{stem}.svg").read_bytes()
        for part in yaml.safe_load(project["source"])["nodes"]["scene"]["parts"]:
            assert part["icon"].encode() in svg
    print("PASS: Kite draft and Studio handoff match the seven embedded marks")


def queue(tmp):
    kit = unpack(tmp, "queue-v3")
    run = [sys.executable, "check.py"]
    subprocess.run(run, cwd=kit, check=True)
    moved = read(kit / "after.isotopo.json")
    moved["layout_state"]["positions"]["worker"]["x"] += 1
    (kit / "moved.isotopo.json").write_text(json.dumps(moved))
    result = subprocess.run(
        run + ["before.isotopo.json", "moved.isotopo.json"],
        cwd=kit,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 1 and "worker moved" in result.stderr, result
    # The explicit source offset restores the rendered position. Comparing
    # images alone would accept a project with the wrong saved coordinate.
    for name, path in (("approved", "after.isotopo.json"), ("moved", "moved.isotopo.json")):
        subprocess.run(["isotopo", "design", path, name], cwd=kit, check=True)
    assert (kit / "approved/topology.svg").read_bytes() == (
        kit / "moved/topology.svg"
    ).read_bytes()

    wrong = read(kit / "after.isotopo.json")
    assert wrong["source"].count("to: worker.port-left") == 1
    wrong["source"] = wrong["source"].replace("to: worker.port-left", "to: db.port-left")
    (kit / "wrong.isotopo.json").write_text(json.dumps(wrong))
    result = subprocess.run(
        run + ["before.isotopo.json", "wrong.isotopo.json"],
        cwd=kit,
        capture_output=True,
        text=True,
    )
    assert result.returncode == 1 and "wrong edges" in result.stderr, result
    assert "('queue', 'db')" in result.stderr, result
    print("PASS: saved drift and a wrong destination rejected independently")


def label_failure(tmp):
    kit = unpack(tmp, "claude-labels-v1")
    (kit / "jobs.db").mkdir()
    result = subprocess.run(
        [sys.executable, "labels.py", "FX-42"], cwd=kit, capture_output=True, text=True
    )
    assert result.returncode == 1 and "sqlite3.OperationalError" in result.stderr, result
    assert "Order FX-42" in (kit / "label.svg").read_text()
    print("PASS: the label exists even when SQLite cannot open the database")


def reporting(tmp):
    kit = unpack(tmp, "read-routing-v2")
    approved = kit / "correct.isotopo.json"
    # Reopen the approved project so the passing input is independently rendered.
    subprocess.run(["isotopo", "design", str(approved), str(tmp / "good")], check=True)
    for name, candidate, status in [
        ("correct", tmp / "good/project.isotopo.json", 0),
        ("wrong", kit / "wrong.isotopo.json", 1),
    ]:
        result = subprocess.run(
            [
                sys.executable,
                str(Path(__file__).with_name("diff.py")),
                str(approved),
                str(candidate),
                "--expect",
                str(approved),
            ],
            capture_output=True,
            text=True,
        )
        assert result.returncode == status, result
        report = json.loads(result.stdout)
        assert bool(report["unexpected"]) == bool(status)
        if status:
            assert report["connected"] == [["orders.port-back", "replica.port-back"]]
            assert report["disconnected"] == [
                ["orders.port-right", "primary.port-left"]
            ]
        print(f"Reporting {name}: exit {status}, new edges={report['connected']}")


def kubernetes(tmp):
    here = Path(__file__).resolve().parent
    scene = subprocess.check_output(
        [sys.executable, str(here / "service_route.py"), str(here / "deployment.yaml")]
    )
    project = ASSETS / "kubernetes-service.isotopo.json"
    assert scene.decode() == read(project)["source"]
    (tmp / "service.yaml").write_bytes(scene)
    subprocess.run(
        ["isotopo", "design", "service.yaml", "service"], cwd=tmp, check=True
    )
    subprocess.run(["isotopo", "design", str(project), "replay"], cwd=tmp, check=True)
    svg = (tmp / "service/topology.svg").read_bytes()
    assert svg == (tmp / "replay/topology.svg").read_bytes()
    assert svg.count(b"data:image/svg+xml;base64,") >= 2
    print("PASS: two Kubernetes resource icons embedded and project reopened")


def handoff(tmp):
    kit = unpack(tmp, "handoff-v1")
    # The kit contains the saved Studio drag. Drive the real stdio server with
    # that snapshot and, separately, with the stale input as a negative control.
    saved = read(kit / "studio.isotopo.json")
    initial = read(kit / "start.isotopo.json")
    expected = read(kit / "finish.isotopo.json")
    calls = [
        dict(
            id=1,
            method="initialize",
            params=dict(
                protocolVersion="2024-11-05",
                capabilities={},
                clientInfo=dict(name="diagram-review", version="1"),
            ),
        ),
        dict(method="notifications/initialized", params={}),
    ]
    example = ASSETS / "articles/queue-edit"
    logo = read(example / "logo.isotopo.json")
    queued = read(example / "logo-queued.isotopo.json")
    for name, project, updated in [
        ("fresh", saved, saved["source"].replace("label: Submit", "label: Receive")),
        (
            "stale",
            initial,
            initial["source"].replace("label: Submit", "label: Receive"),
        ),
        ("logo", logo, queued["source"]),
    ]:
        args = dict(
            format="yaml",
            previous=project["layout_state"],
            dsl=updated,
            output_dir=str(tmp / name),
        )
        calls.append(
            dict(
                id=len(calls),
                method="tools/call",
                params=dict(name="iso_design", arguments=args),
            )
        )
    response = subprocess.run(
        ["isotopo-mcp"],
        cwd=tmp,
        text=True,
        check=True,
        timeout=60,
        input="".join(json.dumps(dict(call, jsonrpc="2.0")) + "\n" for call in calls),
        stdout=subprocess.PIPE,
    )
    replies = [json.loads(line) for line in response.stdout.splitlines()]
    assert [r["id"] for r in replies] == [1, 2, 3, 4], replies
    for reply in replies:
        assert "error" not in reply and not reply["result"].get("isError"), reply
    result = read(tmp / "logo/project.isotopo.json")
    assert result["source"] == queued["source"]
    assert result["layout_state"]["positions"] == queued["layout_state"]["positions"]
    subprocess.run(
        ["isotopo", "design", "logo/project.isotopo.json", "logo-copy"],
        cwd=tmp,
        check=True,
    )
    assert (tmp / "logo/topology.svg").read_bytes() == (
        tmp / "logo-copy/topology.svg"
    ).read_bytes()
    print("PASS: embedded API logo survived MCP queue insertion and CLI reopen")
    fresh = read(tmp / "fresh/project.isotopo.json")
    stale = read(tmp / "stale/project.isotopo.json")
    assert fresh["source"] == expected["source"]
    assert fresh["layout_state"]["positions"] == saved["layout_state"]["positions"]
    assert "Label maker" in fresh["source"] and "Receive" in fresh["source"]
    assert "Label maker" not in stale["source"] and "Receive" in stale["source"]
    assert (
        stale["layout_state"]["positions"]["user"]
        != saved["layout_state"]["positions"]["user"]
    )
    subprocess.run(
        ["isotopo", "design", "fresh/project.isotopo.json", "reopened"],
        check=True,
        cwd=tmp,
    )
    assert (tmp / "fresh/topology.svg").read_bytes() == (
        tmp / "reopened/topology.svg"
    ).read_bytes()
    print("PASS: only the current Studio project retained the drag and label")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as directory:
        tmp = Path(directory).resolve()
        for tool in ("isotopo", "isotopo-mcp"):
            subprocess.run(
                ["go", "build", "-o", str(tmp / tool), "./cmd/" + tool],
                cwd=ROOT,
                check=True,
            )
        os.environ["PATH"] = str(tmp) + os.pathsep + os.environ["PATH"]
        kite(tmp)
        queue(tmp)
        label_failure(tmp)
        reporting(tmp)
        handoff(tmp)
        kubernetes(tmp)
        subprocess.run([sys.executable, str(ROOT / "tools/diagram_review/verify_replay.py")], check=True)
        subprocess.run([sys.executable, str(ROOT / "tools/diagram_review/office_network.py")], check=True)
