"""Check the illustration inputs, diagram geometry and the published jq exercise."""

import hashlib
import json
import re
import struct
import subprocess
import tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
DOCS = HERE.parents[3] / "docs"
ASSETS = DOCS / "assets/eks"
pages = [(DOCS / p / "examples/eks-failure-domains.md").read_text() for p in ("", "zh")]
manifest = json.loads((HERE / "manifest.json").read_text())
for name, expected in manifest.items():
    data = (ASSETS / name).read_bytes()
    assert hashlib.sha256(data).hexdigest() == expected, name
    if name.endswith(".png"):
        assert struct.unpack(">II", data[16:24]) == (2112, 1188)
    if name.endswith(".vtt"):
        url = f"https://nexusfox88.github.io/iso-topology/files/{expected}/{name}"
        assert all(f'src="{url}"' in page for page in pages), name
    elif not name.endswith(".svg"):
        assert all("/assets/eks/" + name in page for page in pages), name


def extract(page):
    return re.search(
        r"jq --slurpfile nodes nodes.json '\n(.*?)\n' pods.json", page, re.DOTALL
    )[1]


query = extract(pages[0])
assert query == extract(pages[1])


def check_count(nodes, pods, expected):
    with tempfile.TemporaryDirectory() as tmp:
        snapshot = Path(tmp) / "nodes.json"
        snapshot.write_text(json.dumps({"items": nodes}))
        proc = subprocess.run(
            ["jq", "--slurpfile", "nodes", str(snapshot), query],
            input=json.dumps({"items": pods}),
            text=True,
            capture_output=True,
            check=False,
        )
        if isinstance(expected, str):
            assert proc.returncode and expected in proc.stderr
        else:
            assert proc.returncode == 0, proc.stderr
            answer = json.loads(proc.stdout)
            assert [z["ready"] for z in answer["by_zone"]] == expected
            assert answer["worst_case_remaining"] == sum(expected) - max(expected)


def contains(base, item):
    return all(
        base[axis] <= item[axis] and item[axis] + item[dim] <= base[axis] + base[dim]
        for axis, dim in [("x", "w"), ("y", "d")]
    )


def owner(choices, item):
    [match] = [key for key, base in choices.items() if contains(base, item)]
    return match


projects = sorted(ASSETS.glob("0*.isotopo.json"))
assert len(projects) == 4
previous = None
for i, project in enumerate(projects):
    layout = json.loads(project.read_text())["layout_state"]["positions"]
    zones = {k: v for k, v in layout.items() if k.startswith("zone_")}
    workers = {k: v for k, v in layout.items() if k.startswith("worker_")}
    assert len(zones) == 3 and len(workers) == 6
    if i % 2:
        assert layout == previous
    previous = layout
    nodes = [
        {
            "metadata": {
                "name": k,
                "labels": {"topology.kubernetes.io/zone": owner(zones, v)},
            }
        }
        for k, v in workers.items()
    ]
    pods = []
    levels = {k: [] for k in workers}
    for name, pos in layout.items():
        if not name.startswith("pod_"):
            continue
        host = owner(workers, pos)
        levels[host].append(pos["z"])
        pods.append(
            {
                "spec": {"nodeName": host},
                "status": {"conditions": [{"type": "Ready", "status": "True"}]},
            }
        )
    assert all(
        sorted(v) == [39 + 56 * j for j in range(len(v))] for v in levels.values()
    )
    pods.extend(
        [
            dict(pods[0], metadata={"deletionTimestamp": "now"}),
            {"status": {"conditions": [{"type": "Ready", "status": "False"}]}},
        ]
    )
    check_count(nodes, pods, [8, 2, 2] if i < 2 else [4, 4, 4])
check_count([], pods, "without a known zone")
check_count(nodes, [], "No ready pods")
# A target disappearing must not move any surviving paths.
targets = [
    ASSETS / (name + ".isotopo.json") for name in ("targets", "targets-remaining")
]
for project in targets:
    for suffix in (".isotopo.json", ".svg", ".png"):
        name = project.name.removesuffix(".isotopo.json") + suffix
        assert all("/assets/eks/" + name in page for page in pages), name
diff = json.loads(
    subprocess.run(
        ["go", "run", "./cmd/isotopo", "review", *targets, "--json"],
        cwd=DOCS.parent,
        capture_output=True,
        check=True,
        text=True,
    ).stdout
)
assert diff["connections"]["preserved"] == 9
assert sorted(edge["to"] for edge in diff["connections"]["removed"]) == [
    f"zoneA/A{i}.port-front" for i in range(1, 5)
]
assert diff["routes"]["unchanged"] == 9
assert not diff["routes"].get("changed")
print("EKS placement, ALB routing, editorial assets and both tutorial queries verified")
