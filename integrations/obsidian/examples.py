"""Build a standalone folder of example notes with one shared project."""

import json
import shutil
import sys
from pathlib import Path

repo = Path(__file__).resolve().parents[2]
root = Path(sys.argv[1])
src = repo / "docs/assets/office-network"
assets = root / "Network"
assets.mkdir(parents=True, exist_ok=False)
for name in ["office-network.isotopo.json", "c17.mp4", "c17-en.vtt"]:
    shutil.copyfile(src / name, assets / name)


def note(name, intro, options):
    options["src"] = "Network/office-network.isotopo.json"
    block = json.dumps(options, ensure_ascii=False, indent=2)
    (root / (name + ".md")).write_text(
        f"{intro}\n\n```isotopo\n{block}\n```\n", encoding="utf8"
    )


note(
    "Cable schedule",
    "Follow the orange cable from Access B to Build 02. See [[Rack view]] for the same connection in context.",
    {"projection": "top", "alt": "Patch C17 · Access B to Build 02"},
)
note(
    "Rack view",
    "One project supplies this rack view and the [[Cable schedule]].",
    {"projection": "iso", "alt": "Office network"},
)
note(
    "Build 02",
    "Focus on the workstation and its immediate neighbours. The port name describes the diagram attachment.",
    {"focus": "build"},
)
note(
    "Change record",
    "Replay the C17 change. The recording reflects the original work order.",
    {"replay": "Network/c17.mp4"},
)
yaml = (repo / "integrations/test/three.yaml").read_text()
(root / "Services.md").write_text(
    "An inline example. Rename API to Gateway and save.\n\n```isotopo\n"
    + yaml
    + "```\n\n## Second service\n\nThe second diagram has its own source.\n\n```isotopo\n"
    + yaml.replace("label: API", "label: Search")
    + "```\n",
    encoding="utf8",
)
