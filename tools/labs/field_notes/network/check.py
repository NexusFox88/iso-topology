"""Cross-check these two store diagrams and three synthetic cable schedules."""

from collections import Counter
import csv
import json
from pathlib import Path
import yaml

root = Path(__file__).resolve().parent


def topology(version):
    project = json.loads(
        (root / f"store-{version}.isotopo.json").read_text(encoding="utf-8")
    )
    scene = yaml.safe_load(project["source"])["nodes"]["scene"]
    # Shape anchors refer to canvas geometry. Compare directed device pairs here.
    return Counter(
        (c["from"].split(".")[0], c["to"].split(".")[0]) for c in scene["connectors"]
    )


def schedule(version):
    with (root / (version + ".csv")).open(newline="", encoding="utf-8") as f:
        rows = Counter(tuple(row) for row in list(csv.reader(f))[1:])
    ports = [jack for a, b, c, d in rows.elements() for jack in [(a, b), (c, d)]]
    if len(set(ports)) != len(ports):
        raise ValueError("Duplicate physical jack")
    return rows


def pairs(rows):
    return Counter((a, c) for a, b, c, d in rows.elements())


before, pilot, actual = map(schedule, ("current", "pilot", "observed"))
for name, rows in [("current", before), ("pilot", pilot), ("observed", actual)]:
    match = pairs(rows) == topology("current" if name == "current" else "pilot")
    print(name, "device pairs match diagram:", match)
    assert match
assert before - pilot == Counter([("old", "Gi0/8", "lane2", "eth0")])
assert pilot - before == Counter([("new", "Gi0/8", "lane2", "eth0")])
assert pilot - actual == Counter([("new", "Gi0/8", "lane2", "eth0")])
assert actual - pilot == Counter([("new", "Gi0/6", "lane2", "eth0")])
print("Expected", *(pilot - actual).elements())
print("Observed", *(actual - pilot).elements())
print("Hold sign-off. Device pairs match but the physical jack differs.")
