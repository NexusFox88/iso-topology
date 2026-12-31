"""List explicit information in UTF-8 GraphML and DBeaver diagram exports."""
import json
import math
import re
import sys
from pathlib import Path
from xml.etree import ElementTree as ET


def point(node):
    if node is not None and node.get("x") is not None and node.get("y") is not None:
        pair = [float(node.get(axis)) for axis in ("x", "y")]
        if not all(math.isfinite(x) for x in pair):
            raise ValueError("Invalid coordinates.")
        return pair


def inspect(raw):
    if len(raw) > 16 * 1024**2 or b"\0" in raw:
        raise ValueError("Only UTF-8 files up to 16 MiB are supported.")
    text = raw.decode("utf-8-sig")
    if re.search(r"<!\s*(?:DOCTYPE|ENTITY)|<\?xml[^>]*encoding\s*=\s*['\"](?!utf-8)", text, re.I):
        raise ValueError("Entities, DTDs and other encodings are disabled.")
    doc = ET.fromstring(text)
    for el in doc.iter():
        el.tag = el.tag.rsplit("}", 1)[-1]
    tables, links, losses = {}, [], []

    def table(key, name, xy, attrs):
        if not key or key in tables:
            raise ValueError("Duplicate or missing entity ID.")
        tables[key] = dict(name=name, xy=xy, displayAttributes=attrs)

    if doc.tag == "graphml":
        losses.append("Display labels do not prove column pairings, delete actions or physical constraints.")
        for n in doc.findall("./graph/node"):
            data = n.find("./data/GenericNode")
            if data is None:
                losses.append("Unrecognized graphical node or note.")
                continue
            labels = {l.get("configuration", "").split(".")[-1]: (l.text or "").strip()
                      for l in data.findall("NodeLabel")}
            table(n.get("id"), labels.get("name"), point(data.find("Geometry")),
                  labels.get("attributes", "").splitlines())
        for edge in doc.findall("./graph/edge"):
            links.append(dict(source=edge.get("source"), target=edge.get("target"), pairs=None))
    elif doc.tag == "diagram":
        losses.append("Only logical references with explicit column names carry field evidence.")
        for n in doc.findall("./entities/data-source/entity"):
            table(n.get("id"), n.get("name"), point(n), [])
        for link in doc.findall("./relations/relation"):
            pairs = [[c.get("name"), c.get("ref-name")] for c in link.findall("column")]
            if not all(a and b for a, b in pairs):
                losses.append("Partial reference. Field mapping omitted.")
                pairs = []
            links.append(dict(source=link.get("fk-ref"), target=link.get("pk-ref"), pairs=pairs or None))
    else:
        raise ValueError("Expected an exported diagram or GraphML document.")
    if not tables:
        raise ValueError("No supported entity records.")
    for edge in links:
        if edge["source"] not in tables or edge["target"] not in tables:
            edge["unresolved"] = True
            losses.append("Missing entity endpoint.")
    return dict(format=doc.tag, entities=tables, relationships=links, losses=losses)


if __name__ == "__main__":
    if len(sys.argv) != 3:
        raise SystemExit("Usage: python3 inspect_export.py input.graphml new.json")
    try:
        with Path(sys.argv[1]).open("rb") as f:
            result = inspect(f.read(16 * 1024**2 + 1))
        with Path(sys.argv[2]).open("x", encoding="utf-8") as f:
            json.dump(result, f, indent=2)
    except (ValueError, OSError, ET.ParseError):
        raise SystemExit("Cannot inspect the diagram. Supply a supported UTF-8 export and a new path.")
