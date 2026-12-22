"""Embed the local Kite marks in the authored diagram. Python 3, standard library."""
import base64
from pathlib import Path

root = Path(__file__).resolve().parent
source = (root / "network.yaml").read_text(encoding="utf-8")
for mark in sorted((root / "brand").glob("*.svg")):
    key = "icon: ./brand/" + mark.name + "\n"
    if key in source:
        data = base64.b64encode(mark.read_bytes()).decode("ascii")
        source = source.replace(key, f'icon: "data:image/svg+xml;base64,{data}"\n')
        print("embedded", mark.name)
if "icon: ./brand/" in source:
    raise SystemExit("Missing logo. Check the icon paths in network.yaml.")
Path("kite.yaml").write_text(source, encoding="utf-8")
