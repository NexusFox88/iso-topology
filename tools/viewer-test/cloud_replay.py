"""Verify the AWS Studio → MCP → CLI handoff with real local processes."""
from pathlib import Path
from xml.etree import ElementTree
import json
import subprocess


def paths(path):
    return {(e.get("data-from"), e.get("data-to")): e.get("d")
            for e in ElementTree.parse(path).iter()
            if e.get("data-connector") is not None and e.get("d")}


def replay(binary, project):
    original = json.loads(Path("docs/assets/aws-agent/before.isotopo.json").read_text())
    studio = json.loads(project.read_text())
    source = studio["source"]
    assert source == original["source"].replace('label: "API / ECS"', "label: Orders", 1)
    assert source != original["source"]
    previous = studio["layout_state"]
    assert previous["positions"] == original["layout_state"]["positions"]
    root = project.parent
    # Apply the same additive edit as the published AWS tutorial to the
    # Studio source. Never start from the published after-project.
    patch = Path("tools/aws-example")
    a = source.index("    - from: api.port-front\n")
    b = source.index("    - from: worker.port-back\n", a)
    source = source[:a] + (patch / "queue-edges.yaml").read_text() + source[b:]
    source = source.replace("    - id: worker\n",
                            (patch / "queue-node.yaml").read_text() + "    - id: worker\n", 1)

    def design(path, destination):
        subprocess.run([binary, "design", path, destination], check=True,
                       capture_output=True, timeout=45)
        return destination / "topology.svg"

    before = paths(design(project, root / "original"))
    server = root / "isotopo-mcp"
    subprocess.run(["go", "build", "-o", server, "./cmd/isotopo-mcp"], check=True)
    init = dict(jsonrpc="2.0", id=1, method="initialize", params=dict(
        protocolVersion="2024-11-05", capabilities={},
        clientInfo=dict(name="studio-replay", version="1")))
    ready = dict(jsonrpc="2.0", method="notifications/initialized")
    for step in ("queue", "rename"):
        if step == "rename":
            source = source.replace('label: "Worker / ECS"', "label: Billing", 1)
            assert "label: Billing" in source
        out = root / step
        request = dict(jsonrpc="2.0", id=2, method="tools/call", params=dict(
            name="iso_design", arguments=dict(dsl=source, format="yaml",
                output_dir=str(out.resolve()), previous=previous, width=960)))
        messages = "".join(json.dumps(m) + "\n" for m in (init, ready, request))
        proc = subprocess.run([server], input=messages, capture_output=True,
                              text=True, check=True, timeout=45)
        result = next(msg["result"] for msg in map(json.loads, proc.stdout.splitlines())
                      if msg.get("id") == 2)
        assert not result.get("isError"), result["content"][0]["text"][:200]
        saved = json.loads((out / "project.isotopo.json").read_text())
        assert saved["source"] == source
        positions = saved["layout_state"]["positions"]
        assert len(positions) == 7 and "queue" in positions
        for key, value in previous["positions"].items():
            assert positions[key] == value, key
        previous = saved["layout_state"]
        reopened = design(out / "project.isotopo.json", root / (step + "-reopen"))
        assert (out / "topology.svg").read_bytes() == reopened.read_bytes()
    queued = paths(root / "queue/topology.svg")
    common = before.keys() & queued.keys()
    assert (len(before), len(queued), len(common)) == (6, 7, 5)
    assert all(queued[k] == before[k] for k in common)
    assert paths(root / "rename/topology.svg") == queued
