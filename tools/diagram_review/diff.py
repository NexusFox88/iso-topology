"""Compare v1 iso-topology YAML projects, including saved positions and port names."""

import argparse
import hashlib
import json
import re
import sys
from pathlib import Path

import yaml


def unique(pairs):
    result = {}
    for key, value in pairs:
        if not isinstance(key, str) or key in result:
            raise ValueError(f"Invalid or duplicate key {key!r}")
        result[key] = value
    return result


class Loader(yaml.SafeLoader):
    def construct_mapping(self, node, deep=False):
        return unique(self.construct_pairs(node, deep))


# PyYAML treats on/yes and off/no as pairs of identical boolean values.
# The Go reader keeps these words distinct in IDs, labels and port names.
# Give this loader its own resolver table so other YAML readers stay untouched.
BOOL = "tag:yaml.org,2002:bool"
Loader.yaml_implicit_resolvers = {
    first: [entry for entry in entries if entry[0] != BOOL]
    for first, entries in yaml.SafeLoader.yaml_implicit_resolvers.items()
}
Loader.add_implicit_resolver(
    BOOL, re.compile(r"^(?:true|True|TRUE|false|False|FALSE)$"), list("tTfF")
)


def encode(value):
    return json.dumps(
        value,
        sort_keys=True,
        ensure_ascii=False,
        allow_nan=False,
        separators=(",", ":"),
    )


def load(path):
    obj = json.loads(Path(path).read_text(encoding="utf8"), object_pairs_hook=unique)
    if (
        type(obj.get("version")) is not int
        or obj["version"] != 1
        or obj.get("format") != "yaml"
    ):
        raise ValueError("Expected a v1 YAML project")
    obj["source"] = yaml.load(obj["source"], Loader=Loader)
    scene = obj["source"]["nodes"]["scene"]
    if scene.get("shape") != "composite" or not scene.get("parts"):
        raise ValueError("Expected a nonempty composite scene")
    parts = unique((part["id"], part) for part in scene["parts"])
    if not all(parts):
        raise ValueError("Empty part id")
    for edge in scene.get("connectors", []):
        for key in ("from", "to"):
            if not isinstance(edge[key], str) or not edge[key]:
                raise ValueError(f"Invalid {key} endpoint")
    positions = obj["layout_state"]["positions"]
    if not isinstance(positions, dict) or not parts.keys() <= positions.keys():
        raise ValueError("Missing saved positions")
    encode(obj)
    return obj


def brief(value):
    raw = encode(value)
    if len(raw) <= 192:
        return value
    return {
        "sha256": hashlib.sha256(raw.encode()).hexdigest(),
        "bytes": len(raw.encode()),
    }


def changes(old, new, path=()):
    if isinstance(old, dict) and isinstance(new, dict):
        for k in sorted(old.keys() | new.keys()):
            if k not in old:
                yield dict(path=path + (k,), added=brief(new[k]))
            elif k not in new:
                yield dict(path=path + (k,), removed=brief(old[k]))
            else:
                yield from changes(old[k], new[k], path + (k,))
    elif encode(old) != encode(new):
        yield dict(path=path, before=brief(old), after=brief(new))


def describe(obj):
    # Preserve authored order and parallel connectors. Never collapse a pair
    # of edges just because both link the same two services.
    scene = obj["source"]["nodes"]["scene"]
    parts = scene["parts"]
    nodes = {p["id"]: p for p in parts}
    edges = {}
    for edge in scene.get("connectors", []):
        key = encode([edge["from"], edge["to"]])
        edges.setdefault(key, []).append(edge)
    rest = {
        **scene,
        "parts": list(nodes),
        "connectors": [[e["from"], e["to"]] for e in scene.get("connectors", [])],
    }
    source = {**obj["source"], "nodes": {**obj["source"]["nodes"], "scene": rest}}
    return {"nodes": nodes, "connections": edges, "project": {**obj, "source": source}}


def compare(a, b):
    old, new = describe(a), describe(b)
    ids = old["nodes"].keys() & new["nodes"].keys()
    pos = [x["layout_state"]["positions"] for x in (a, b)]

    def endpoints(left, right):
        return [
            json.loads(k)
            for k in sorted(left)
            for _ in range(len(left[k]) - len(right.get(k, [])))
        ]

    return dict(
        added=sorted(new["nodes"].keys() - ids),
        removed=sorted(old["nodes"].keys() - ids),
        connected=endpoints(new["connections"], old["connections"]),
        disconnected=endpoints(old["connections"], new["connections"]),
        moved=sorted(i for i in ids if encode(pos[0][i]) != encode(pos[1][i])),
        changes=list(changes(old, new)),
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("before")
    parser.add_argument("after")
    parser.add_argument(
        "--expect", help="Trusted reference project for the intended result"
    )
    args = parser.parse_args()
    try:
        old, new = load(args.before), load(args.after)
        report = compare(old, new)
        if args.expect:
            report["unexpected"] = compare(load(args.expect), new)["changes"]
        print(json.dumps(report, indent=2, ensure_ascii=False))
        return int(bool(report.get("unexpected")))
    except (
        OSError,
        AttributeError,
        KeyError,
        ValueError,
        TypeError,
        RecursionError,
        yaml.YAMLError,
    ) as error:
        print(json.dumps({"error": str(error)}), file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
