"""Exercise the real CLI and MCP transport with a trusted policy and candidate copies."""
import argparse
import json
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory
from xml.etree import ElementTree

from verify_pr import ASSETS, CASES, HERE, check


def edit(doc, *replacements):
    source = doc["source"]
    for old, new in replacements:
        assert source.count(old) == 1, old
        source = source.replace(old, new)
    return dict(doc, source=source)


def load(name):
    return json.loads((ASSETS / (name + ".isotopo.json")).read_text())


def cases():
    for key, (base, target, *_) in CASES.items():
        before, after = load(base), load(target)
        rule = json.loads((HERE / "rules" / (key + ".json")).read_text())
        yield key, before, after, rule, 0
        if key == "store":
            wrong = edit(before, ("old.port-right", "new.port-right"))
        else:
            wrong = edit(after, ("orders.port-right, to: primary.port-left",
                                 "orders.port-back, to: replica.port-back"))
        yield key + "-wrong", before, wrong, rule, 1
    sql = load("field-notes/langchain-sql-agent")
    yield "sql", sql, edit(sql, ("label: Check", "label: Compile")), {
        "version": 1, "nodes": {"labels": {"check": "Compile"}}}, 0
    team = load("field-notes/langchain-multi-agent")
    yield "team", team, edit(team, ("label: Orders", "label: Delivery"),
                             ("label: Returns", "label: Policy FAQ")), {
        "version": 1, "nodes": {"labels": {"orders": "Delivery", "returns": "Policy FAQ"}}}, 0
    yield "queue", load("articles/queue-edit/before"), load("articles/queue-edit/after"), {
        "version": 1, "nodes": {"add": ["queue"]}, "connections": {
            "remove": [{"from": "api.port-front", "to": "worker.port-left"}],
            "add": [{"from": "api.port-front", "to": "queue.port-back"},
                    {"from": "queue.port-right", "to": "worker.port-left"}]}}, 0


def write_examples(directory):
    directory.mkdir(parents=True, exist_ok=False)
    for name, before, after, rule, code in cases():
        key = name.split("-")[0]
        if key not in CASES:
            continue
        folder = directory / key
        folder.mkdir(exist_ok=True)
        documents = {"wrong.isotopo": after} if code else {
            "before.isotopo": before, "approved.isotopo": after, "policy": rule}
        for stem, doc in documents.items():
            (folder / (stem + ".json")).write_text(json.dumps(doc, indent=2) + "\n", encoding="utf-8")


def run(work):
    calls = []
    expected = []
    for name, before, after, rule, code in cases():
        folder = work / name
        folder.mkdir()
        paths = [folder / (stem + ".isotopo.json") for stem in ["before", "after"]]
        policy = folder / "policy.json"
        inputs = {p: json.dumps(doc).encode() for p, doc in zip([*paths, policy], [before, after, rule])}
        for p, data in inputs.items():
            p.write_bytes(data)
        for command in ("review", "verify"):
            args = ["isotopo", command, *paths]
            request = dict(before=before, after=after)
            if command == "verify":
                args.extend(["--expect", policy])
                request["expect"] = rule
            exit_code = code if command == "verify" else 0
            for flags in [[], ["--json"]]:
                invocation = [*args, *flags]
                result = subprocess.run(invocation, capture_output=True)
                assert result.returncode == exit_code, (name, invocation, result.stderr)
                assert result.stdout == subprocess.run(invocation, capture_output=True).stdout
            expected.append(json.loads(result.stdout))
            calls.append(dict(jsonrpc="2.0", method="tools/call", id=len(calls)+1,
                              params=dict(name="iso_review", arguments=request)))
        for p, data in inputs.items():
            assert p.read_bytes() == data
        case = name.split("-")[0]
        if case in CASES:
            out = folder / "artifact"
            assert check(case, paths[1], out, "isotopo") == code
            bounds = []
            for stem in ("before", "after"):
                root = ElementTree.parse(out / (stem + ".svg")).getroot()
                x, y, w, h = map(float, root.get("viewBox").split())
                bounds.append((round(x-float(root.get("data-scene-tx")), 4),
                               round(y-float(root.get("data-scene-ty")), 4), w, h))
            assert bounds[0] == bounds[1], bounds
            assert json.loads((out / "review.json").read_text()) == expected[-1]
            if code:
                assert CASES[case][-1] in (out / "summary.md").read_text().splitlines()[0]
                if case == "store":
                    forged = folder / "rules"
                    forged.mkdir()
                    fake = dict(rule, connections={"remove": expected[-2]["connections"]["removed"],
                                                   "add": expected[-2]["connections"]["added"]},
                                preserve={"routes": False})
                    (forged / "store.json").write_text(json.dumps(fake))
                    subprocess.run(["isotopo","verify",*paths,"--expect",forged / "store.json"],
                                   check=True, capture_output=True)
                    assert check(case, paths[1], folder / "tamper", "isotopo") == 1
        print("PASS", name, "review=0 verify="+str(code))
    # Reuse the same approved rule while handing the corrected copy back to MCP.
    wrong = next(req for req, result in zip(calls, expected)
                 if result.get("status") == "violation" and "lane1.port-left" in str(result["violations"]))
    args = wrong["params"]["arguments"]
    fixed = edit(args["after"], ("new.port-right", "old.port-right"),
                 ("old.port-front\n      to: lane2.port-back", "new.port-right\n      to: lane2.port-left"))
    calls.append(dict(wrong, id=len(calls)+1, params=dict(wrong["params"], arguments=dict(args, after=fixed))))
    expected.append(next(result for req, result in zip(calls, expected)
                         if result.get("status") == "pass" and req["params"]["arguments"]["expect"] == args["expect"]))
    data = "".join(json.dumps(req)+"\n" for req in calls)
    result = subprocess.run(["isotopo-mcp"], input=data, capture_output=True, text=True, check=True, cwd=work)
    responses = [json.loads(s) for s in result.stdout.splitlines()]
    assert len(responses) == len(calls)
    for i, (rpc, want) in enumerate(zip(responses, expected), 1):
        reply = rpc["result"]
        assert rpc["id"] == i and not reply["isError"], rpc
        assert json.loads(reply["content"][0]["text"]) == reply["structuredContent"] == want
    invalid = work / "invalid.json"
    invalid.write_text("{}")
    for command in [["review"], ["verify", "--expect", invalid]]:
        bad = subprocess.run(["isotopo", *command, invalid, invalid], capture_output=True)
        assert bad.returncode == 2 and not bad.stdout
    print("PASS", len(calls), "stdio responses match CLI, forged policy ignored, invalid input exits 2")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--write-examples", type=Path, help="create a new folder of paired review projects and rules")
    parser.add_argument("--evidence", type=Path, help="retain the controlled positive and negative replay fixtures")
    options = parser.parse_args()
    if options.write_examples:
        write_examples(options.write_examples)
    elif options.evidence:
        options.evidence.mkdir(parents=True,exist_ok=False)
        run(options.evidence)
    else:
        with TemporaryDirectory() as tmp:
            run(Path(tmp))
