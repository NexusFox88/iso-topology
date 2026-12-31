"""Optional stdin renderer. Does not load projects, paths, assets or executables."""
import html
import json
import re
import sys


def unique(pairs):
    out = dict(pairs)
    if len(out) != len(pairs):
        raise ValueError()
    return out


def read(raw):
    if len(raw) > 16384:
        raise ValueError()
    scene = json.loads(raw.decode('utf-8'), object_pairs_hook=unique)
    if set(scene) != {"services","links"}:
        raise ValueError()
    names, links = scene["services"], scene["links"]
    if not isinstance(names, list) or not 1 <= len(names) <= 24 or len(set(names)) != len(names):
        raise ValueError()
    if not isinstance(links,list) or not 1 <= len(links) <= 64:
        raise ValueError()
    if any(not re.fullmatch(r"[A-Za-z][A-Za-z0-9 _-]{0,40}", s) for s in names):
        raise ValueError()
    for edge in links:
        if not isinstance(edge,list) or len(edge)!=2 or edge[0]==edge[1] or any(n not in names for n in edge):
            raise ValueError()
    return scene


def markup(raw):
    data = read(raw)
    body = "".join(f"<li>{html.escape(a)} → {html.escape(b)}</li>" for a,b in data["links"])
    return "<h3>Service connections</h3><ul>" + body + "</ul>"


if __name__ == "__main__":
    try:
        print(markup(sys.stdin.buffer.read(16385)))
    except (ValueError, TypeError, RecursionError, KeyError):
        print("<p>Unsupported diagram. Check names, connections and size.</p>")
