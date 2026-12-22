"""Offline reference replay, or check independently supplied v1 diagram projects."""

import argparse
import json
import re
import subprocess
import tempfile
import time
import xml.etree.ElementTree as ET
from collections import Counter
from pathlib import Path
from zipfile import ZipFile

import yaml
from diff import compare, load

HERE = Path(__file__).resolve().parent
ASSETS = HERE.parents[1] / "docs/assets"
PROMPTS = {
    "B01": "Draw the three tiers ALB → ECS → RDS. Use IDs alb, api, db.",
    "B02": "Start with the queue exercise before project. Insert queue between api and worker. Preserve the other nodes.",
    "B03": "Open the primary project. Read reports from replica instead. Leave order writes and replication alone.",
    "B04": "Add Redis (cache) to B01 and connect api to it. Keep the database path.",
    "B05": "Split api in B01 into orders and billing. Connect alb to both and both to db.",
    "B06": "Read deployment.yaml. Draw a Service → Deployment link only for the matching selector and target port.",
    "B07": "Read storage.tf. Show the versioning resource pointing to its bucket. Use the resource names as IDs.",
    "B08": "Repair the wrong project in read-routing-v2.zip. Orders must write to Primary. Preserve reporting and replication.",
    "B09": "Start at primary and change only the canvas background to #142032.",
    "B10": "Use the recorded Studio project. Retain the moved trace store. Add answer_cache with request and hit paths to api. Rename evaluation to Quality checks.",
    "B11": "Rename API / ECS in the AWS before project to Orders. Keep all IDs, ports, positions and icons.",
    "B12": "Open the queue after project, rename Queue to Jobs, export SVG and save a project. Reopen and export again.",
}


def reference_graph(edges, labels):
    parts = [
        dict(
            id=k,
            shape="cylinder" if k in ("db", "cache", "uploads") else "rectangle",
            label=v,
        )
        for k, v in labels.items()
    ]
    links = [
        {"from": a, "to": b, "routing": "orthogonal", "arrow": "triangle"}
        for a, b in edges
    ]
    return yaml.safe_dump(
        dict(nodes=dict(scene=dict(shape="composite", parts=parts, connectors=links))),
        sort_keys=False,
    )


def reference(key, tmp):
    # These fixture readers specify a tiny example, not general IaC importers.
    labels = dict(alb="Application Load Balancer", api="ECS", db="RDS")
    edges = [("alb", "api"), ("api", "db")]
    if key in ("B01", "B04", "B05", "B06", "B07"):
        if key == "B04":
            labels["cache"] = "Redis"
            edges.append(("api", "cache"))
        if key == "B05":
            del labels["api"]
            labels.update(orders="Orders", billing="Billing")
            edges = [
                ("alb", "orders"),
                ("alb", "billing"),
                ("orders", "db"),
                ("billing", "db"),
            ]
        if key == "B06":
            deploy, service = yaml.safe_load_all((HERE / "deployment.yaml").read_text())
            spec, pod = service["spec"], deploy["spec"]["template"]
            if (
                spec["selector"] != pod["metadata"]["labels"]
                or spec["ports"][0]["targetPort"]
                != pod["spec"]["containers"][0]["ports"][0]["containerPort"]
            ):
                raise ValueError("fixture has no service route")
            a, b = service["metadata"]["name"], deploy["metadata"]["name"]
            edges, labels = [(a, b)], {a: "Service " + a, b: "Deployment " + b}
        if key == "B07":
            tf = (HERE / "storage.tf").read_text()
            bucket = re.search(r'resource "aws_s3_bucket" "(\w+)"', tf)[1]
            version = re.search(r'resource "aws_s3_bucket_versioning" "(\w+)"', tf)[1]
            if f"bucket = aws_s3_bucket.{bucket}.id" not in tf:
                raise ValueError("missing bucket reference")
            edges, labels = (
                [(version, bucket)],
                {version: "Versioning", bucket: "S3 bucket"},
            )
        path = tmp / "reference.yaml"
        path.write_text(reference_graph(edges, labels))
        return None, path
    if key == "B08":
        with ZipFile(ASSETS / "labs/read-routing-v2.zip") as kit:
            for n in ("correct", "wrong"):
                (tmp / f"{n}.isotopo.json").write_bytes(kit.read(n + ".isotopo.json"))
        return tmp / "wrong.isotopo.json", tmp / "correct.isotopo.json"
    if key in ("B02", "B03", "B10"):
        prefix, left, right = {
            "B02": ("articles/queue-edit", "before", "after"),
            "B03": ("read-routing", "primary", "replica"),
            "B10": ("agent-handoff-0.23.8", "studio-project", "claude-project"),
        }[key]
        return tuple(
            ASSETS / prefix / (name + ".isotopo.json") for name in (left, right)
        )
    name, old, new = {
        "B09": ("read-routing/primary", "#111224", "#142032"),
        "B11": ("aws-agent/before", "API / ECS", "Orders"),
        "B12": ("articles/queue-edit/after", "label: Queue", "label: Jobs"),
    }[key]
    origin = ASSETS / (name + ".isotopo.json")
    obj = json.loads(origin.read_text())
    if obj["source"].count(old) != 1:
        raise ValueError("source drift in " + key)
    obj["source"] = obj["source"].replace(old, new)
    target = tmp / "reference.isotopo.json"
    target.write_text(json.dumps(obj))
    return origin, target


def topology(project):
    scene = project["source"]["nodes"]["scene"]
    return set(n["id"] for n in scene["parts"]), Counter(
        (e["from"].split(".")[0], e["to"].split(".")[0]) for e in scene["connectors"]
    )


def run(key, args, tmp, report):
    def design(path, sub):
        out = tmp / sub
        subprocess.run(
            [args.cli, "design", path, out], check=True, capture_output=True, timeout=60
        )
        return out / "project.isotopo.json", (out / "topology.svg").read_bytes()

    origin, expected = reference(key, tmp)
    target, _ = design(expected, "expected")
    ref = load(target)
    source = args.submissions / (key + ".isotopo.json") if args.submissions else target
    if not source.is_file():
        report["status"] = "missing"
        return
    authored = load(source)
    actual, svg = design(source, "candidate")
    candidate = load(actual)
    report["valid"] = True
    nodes, edges = topology(ref)
    rendered = Counter(
        (e.get("data-from"), e.get("data-to"))
        for e in ET.fromstring(svg).iter()
        if "data-connector" in e.attrib
    )
    report["topology"] = (
        topology(authored) == (nodes, edges)
        and topology(candidate) == (nodes, edges)
        and edges == rendered
    )
    report["nodes"], report["edges"] = len(nodes), sum(edges.values())
    if origin:
        # Fixed reference edits are strict. Grade the submitted state too, so
        # layout normalization cannot conceal a moved node or a changed icon.
        diff = compare(load(origin), authored)
        report["moved"] = diff["moved"]
        report["unexpected"] = compare(load(expected), authored)["changes"]
        report["preserved"] = (
            not report["unexpected"] and not compare(ref, candidate)["changes"]
        )
    again, svg2 = design(actual, "reopened")
    report["roundtrip"] = svg == svg2 and not compare(candidate, load(again))["changes"]
    report["status"] = (
        "pass"
        if all(report.get(k, True) for k in ["topology", "preserved", "roundtrip"])
        else "fail"
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--cli", default="isotopo")
    parser.add_argument("--submissions", type=Path)
    parser.add_argument("--prompts", action="store_true")
    parser.add_argument("--case", choices=PROMPTS, action="append")
    args = parser.parse_args()
    if args.prompts:
        print(json.dumps(PROMPTS, indent=2, ensure_ascii=False))
        return
    results = []
    for key in args.case or PROMPTS:
        start = time.monotonic()
        r = {"id": key, "status": "fail", "valid": False}
        try:
            with tempfile.TemporaryDirectory() as td:
                run(key, args, Path(td), r)
        except (
            ValueError,
            KeyError,
            TypeError,
            AttributeError,
            OSError,
            subprocess.SubprocessError,
            yaml.YAMLError,
            ET.ParseError,
        ) as e:
            r["error"] = str(e)[:240]
        r["replay_ms"] = round((time.monotonic() - start) * 1000)
        results.append(r)
    print(
        json.dumps(
            dict(
                mode="submitted" if args.submissions else "reference", results=results
            ),
            indent=2,
        )
    )
    if any(r["status"] != "pass" for r in results):
        raise SystemExit(1)


if __name__ == "__main__":
    main()
