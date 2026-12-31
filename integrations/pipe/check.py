"""Exercise the supplied cooling example in a temporary directory."""
import json
import os
import subprocess
from pathlib import Path
from tempfile import TemporaryDirectory
from xml.etree import ElementTree as ET

import yaml

CLI = os.getenv("ISOTOPO", "isotopo")
HERE = Path(__file__).resolve().parent


def verify(work):
    drawing = HERE / "cooling.drawio"
    project = HERE / "cooling.isotopo.json"
    cli = lambda *args: subprocess.run([CLI, *args], capture_output=True, text=True, timeout=60)
    assert cli("review", drawing, drawing).returncode == 0
    for key, change in [("rotation", 'style="rotation=90;'), ("nested", None)]:
        content = drawing.read_text()
        content = (content.replace('style="', change, 1) if change else
                   content.replace('vertex="1" parent="1"', 'vertex="1" parent="tee"', 1))
        other = work / (key + ".drawio")
        other.write_text(content)
        result = cli("review", drawing, other, "--json")
        assert result.returncode != 0 and 'unverified' in result.stdout + result.stderr, result
        print(key, "unverified")
    doc = json.loads(project.read_text())
    model = yaml.safe_load(doc["source"])["nodes"]["scene"]
    ids = {part["id"] for part in model["parts"]}
    diagram = ET.parse(drawing)
    assert ids == {v.get("id") for v in diagram.findall('.//mxCell[@vertex="1"]')}
    links = [(e["from"], e["to"]) for e in model["connectors"]]
    pairs = [(a.split(".")[0], b.split(".")[0]) for a, b in links]
    reference = diagram.findall('.//mxCell[@edge="1"]')
    assert pairs == [(e.get("source"), e.get("target")) for e in reference]
    assert len(links) == 6 and len(set(sum((list(p) for p in links), []))) == 12
    assert sum("tee" in p for p in pairs) == 3
    assert [p for p in pairs if set(p) & {"return", "bypass"}] == [("return", "bypass")]
    pos = doc["layout_state"]["positions"]
    assert pos["return"]["z"] == pos["bypass"]["z"] > pos["tee"]["z"] == pos["valve"]["z"]
    assert pos["return"]["x"] == pos["bypass"]["x"]
    assert pos["tee"]["x"] < pos["return"]["x"] < pos["valve"]["x"]
    assert pos["return"]["y"] < pos["tee"]["y"] < pos["bypass"]["y"]
    for view in ("iso", "top"):
        dst = work / view
        rendered = cli("render", "--report", "--no-repair", "--projection", view, project, dst)
        assert rendered.returncode == 0, rendered
        defects = json.loads((dst / "report.json").read_text())["defects"] or []
        if view == "top":
            # Flattening removes the bridge height. Only this specific crossing is intended.
            assert [(d["kind"], d["location"], d["severity"]) for d in defects] == [
                ("plan-route-clearance", "connector[1], connector[5]", "warning")
            ], defects
            print("Plan warning: raised return crosses the valve inlet in projection.")
        else:
            assert not defects, defects
    motion = work / "motion"
    export = cli("motion", "export", project, HERE / "cooling.motion.yaml", motion)
    assert export.returncode == 0, export
    for name in ("diagram.svg", "diagram.motion.svg"):
        svg = ET.parse(motion / name)
        paths = {int(p.get("data-connector")): p for p in svg.findall('.//*[@data-connector]')}
        assert [(paths[i].get("data-from"), paths[i].get("data-to")) for i in range(6)] == pairs
        traces = [a.get("path") for a in svg.findall('.//{*}animateMotion')]
        assert traces == ([paths[i].get("d") for i in range(4)] if "motion" in name else [])
    print("Reference, both projections, eight nodes, six paths and four motion steps checked.")


if __name__ == "__main__":
    with TemporaryDirectory() as root:
        verify(Path(root))
