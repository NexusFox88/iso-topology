"""Validate a small passive SVG subset before measuring or copying paths."""
from pathlib import Path
import re
from xml.etree import ElementTree as ET

NS = "http://www.w3.org/2000/svg"
ET.register_namespace("", NS)
VALID = set("svg g path title desc polyline polygon rect ellipse circle text tspan line".split())
FIELDS = set("""id class viewBox version xmlns x y x1 x2 y1 y2 cx cy r rx ry width height
 transform d points font-family font-size font-weight font-style text-anchor
 dominant-baseline fill fill-rule fill-opacity stroke stroke-linecap stroke-linejoin
 stroke-miterlimit stroke-width stroke-dasharray stroke-opacity opacity role
 aria-label data-node data-edge data-from data-to""".split())


FIELDS.add("{http://www.w3.org/XML/1998/namespace}space")

def load(path):
    path = Path(path)
    if path.stat().st_size > 8_388_608:
        raise ValueError("Use at most 8 MiB.")
    raw = path.read_text(encoding="utf-8")
    raw = re.sub(r'<!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN"\s+"http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd">', "", raw)
    if re.search(r"<!ENTITY|<!DOCTYPE|<\?(?!xml )", raw, re.I):
        raise ValueError("Unexpected XML declaration.")
    root = ET.fromstring(raw)
    ids = set()
    if root.tag != f"{{{NS}}}svg":
        raise ValueError("Expect SVG.")
    for el in root.iter():
        if not el.tag.startswith("{"+NS+"}") or el.tag.split("}")[1] not in VALID:
            raise ValueError("Unsupported SVG element.")
        if el is not root and el.tag.endswith("}svg"):
            raise ValueError("Nested SVG is unsupported.")
        for key, value in el.attrib.items():
            if key not in FIELDS or re.search(r"url\s*\(|[\\<>]|/\*", value, re.I):
                raise ValueError("Unsupported SVG property: " + key)
            if key == "id":
                if value in ids:
                    raise ValueError("Duplicate ID.")
                ids.add(value)
    return root


def svg(root):
    return ET.tostring(root, encoding="unicode")
