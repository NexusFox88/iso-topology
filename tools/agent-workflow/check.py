"""Replay the bilingual handoff through both public binaries, without a model."""
import json
import re
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
ASSETS = ROOT / "docs/assets"
CASE = ASSETS / "agent-workflow"


def read(path):
    return json.loads(path.read_text())


def session(server, directory, calls):
    messages = [
        dict(id=1, method="initialize", params=dict(protocolVersion="2024-11-05",
             capabilities={}, clientInfo=dict(name="workflow", version="1"))),
        dict(method="notifications/initialized"),
    ]
    for i, (name, arguments) in enumerate(calls, 2):
        messages.append(dict(id=i, method="tools/call", params=dict(name=name, arguments=arguments)))
    data = "".join(json.dumps(dict(jsonrpc="2.0", **msg)) + "\n" for msg in messages)
    proc = subprocess.run([server], cwd=directory, input=data, stdout=subprocess.PIPE,
                          text=True, check=True, timeout=60)
    replies = [json.loads(line) for line in proc.stdout.splitlines()]
    assert len(replies) == len(calls) + 1, replies
    for i, reply in enumerate(replies[1:], 2):
        assert reply["id"] == i and not reply["result"].get("isError"), reply
        yield json.loads(reply["result"]["content"][0]["text"])


def check_output(directory, svg):
    report = read(directory / "report.json")
    assert not report["defects"], report["defects"]
    assert (directory / "topology.svg").read_bytes() == svg.read_bytes(), directory
    if "iso_route_crowding" in report:
        assert not report["iso_route_crowding"]["conflicts"]
    target = report["display"]["targets"][0]
    assert not target["below_reference"] and target["minimum_em_px"] >= 12, target


def check(work):
    cli, server = work / "isotopo", work / "isotopo-mcp"
    for binary in (cli, server):
        subprocess.run(["go", "build", "-o", binary, "./cmd/" + binary.name], cwd=ROOT, check=True)

    def run(args):
        return subprocess.check_output([cli, *args.split()], cwd=work, text=True, timeout=60)

    source = (ASSETS / "first-diagram.yaml").read_text()
    first = ASSETS / "first-diagram.svg"
    assert json.loads(run("capabilities --section quickstart"))["example_yaml"] == source
    (work / "input.yaml").write_text(source)
    assert not json.loads(run("validate input.yaml"))["issues"]
    run("design --purpose overview --width 576 input.yaml v1")
    check_output(work / "v1", first)
    start = read(CASE / "start.isotopo.json")
    assert read(work / "v1/project.isotopo.json") == start

    args = dict(dsl=source, format="yaml")
    design = dict(args, purpose="overview", width=576, output_dir=str(work / "initial"))
    caps, validation, result = session(server, work, [
        ("iso_capabilities", dict(section="quickstart")), ("iso_validate", args), ("iso_design", design)])
    assert caps["example_yaml"] == source and not validation["issues"] and not result["defects"]
    assert read(work / "initial/project.isotopo.json") == start
    check_output(work / "initial", first)

    # Actual Studio save. Only the intentional move and lock belong in this step.
    saved = read(CASE / "studio.isotopo.json")
    start["layout_state"]["positions"]["db"].update(y=29, locked=True)
    assert start == saved
    state = saved["layout_state"]
    updated = saved["source"].replace("label: API Gateway", "label: Public API")
    (work / "updated.yaml").write_text(updated)
    (work / "state.json").write_text(json.dumps(state))
    (work / "studio.isotopo.json").write_text(json.dumps(saved))
    assert not json.loads(run("validate updated.yaml"))["issues"]
    run("design --state state.json --purpose overview --width 576 updated.yaml v2")
    final = read(work / "v2/project.isotopo.json")
    assert final == read(CASE / "final.isotopo.json")
    assert final["source"] == updated and final["layout_state"] == state
    expected = read(CASE / "review.json")
    assert expected["nodes"] == {"changed": [{"id": "api", "fields": ["label"]}]}
    assert expected["connections"] == {"preserved": 2} and expected["routes"] == {"unchanged": 2}
    assert json.loads(run("review studio.isotopo.json v2/project.isotopo.json --json")) == expected
    assert json.loads(run("review v1/project.isotopo.json v2/project.isotopo.json --json"))["nodes"]["moved"]

    design.update(dsl=updated, previous=state, output_dir=str(work / "continued"))
    result, review = session(server, work, [
        ("iso_design", design), ("iso_review", dict(before=saved, after=final))])
    assert not result["defects"] and review == expected
    assert read(work / "continued/project.isotopo.json") == final
    for projection, dest in [("top", "plan"), ("iso", "perspective")]:
        run(f"render --projection {projection} --report v2/project.isotopo.json {dest}")
    for dest in ["v2", "continued", "perspective", "plan"]:
        check_output(work / dest, CASE / ("plan.svg" if dest == "plan" else "final.svg"))

    assert (CASE / "workflow.mp4").read_bytes()[4:8] == b"ftyp"
    cues = [re.findall(r"^.* --> .*$", path.read_text(), re.M) for path in (CASE / "en.vtt", CASE / "zh.vtt")]
    assert cues[0] and cues[0] == cues[1]


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as temp:
        check(Path(temp))
    print("Agent workflow: CLI, Studio save, fresh MCP session, review and both views verified.")
