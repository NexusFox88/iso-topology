"""Apply motion only to explicitly named edge paths on a trusted Graphviz drawing."""
import json
import math
import sys
from xml.etree import ElementTree as ET
from pathlib import Path
from passive import NS, load, svg


def animate(root, steps):
    by_id = {el.get("id"): el for el in root.iter(f"{{{NS}}}g")
             if "edge" in el.get("class", "").split() and el.get("id")}
    used = set()
    if not steps or len(steps) > 256:
        raise ValueError("List 1 to 256 edges.")
    for step in steps:
        key = step["edge"]
        delay = step["seconds"]
        if key in used or key not in by_id or not math.isfinite(delay) or not 0 <= delay <= 3600:
            raise ValueError("Choose unique edge IDs and nonnegative finite start times.")
        used.add(key)
        group = by_id[key]
        paths = group.findall(f"{{{NS}}}path")
        if len(paths) != 1 or not paths[0].get("d"):
            raise ValueError("Expected one explicit path per edge.")
        path = paths[0]
        if step["direction"] not in ("forward", "reverse"):
            raise ValueError("Use forward or reverse.")
        reverse = step["direction"] == "reverse"
        attrs = {"d": path.get("d"), "fill": "none", "stroke": "#00a889",
                 "stroke-width": "3.5", "stroke-linecap": "round",
                 "stroke-dasharray": "0.034 0.966", "pathLength": "1",
                 "opacity": "0", "class": "isotopo-packet",
                 "style": f"animation-delay:{delay}s;animation-direction:{'reverse' if reverse else 'normal'}"}
        if path.get("transform"):
            attrs["transform"] = path.get("transform")
        group.insert(list(group).index(path)+1, ET.Element(f"{{{NS}}}path", attrs))
    css = ET.SubElement(root, f"{{{NS}}}style")
    css.text = """@media(prefers-reduced-motion:no-preference){
    .isotopo-packet{animation-name:packet;animation-duration:1.8s;animation-iteration-count:infinite;animation-timing-function:linear}
    @keyframes packet{0%{stroke-dashoffset:0;opacity:0}6%{opacity:1}90%{opacity:1}100%{stroke-dashoffset:-1;opacity:0}}}"""
    return svg(root)


if __name__ == "__main__":
    original, directions, out = sys.argv[1:]
    data = animate(load(original), json.loads(Path(directions).read_text()))
    with open(out, "x", encoding="utf-8") as f:
        f.write(data)
