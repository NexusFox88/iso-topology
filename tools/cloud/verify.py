"""Exercise shipped cloud packs and projects from an empty user configuration."""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import platform
import subprocess
import sys
import tempfile
from xml.etree import ElementTree

ROOT = Path(__file__).resolve().parents[2]
PROVIDERS = ROOT / "internal/provider"


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def read(path):
    return json.loads(path.read_bytes())


def geometry(svg):
    icons, links = {}, {}
    for element in ElementTree.parse(svg).iter():
        index = element.get("data-connector")
        if index is not None and element.get("d"):
            require(index not in links, f"{svg}: duplicate link {index}")
            links[index] = [element.get("data-from"), element.get("data-to")]
        owner = element.get("data-part-id")
        if not owner or element.get("data-screen-label"):
            continue
        for image in element.iter("{http://www.w3.org/2000/svg}image"):
            uri = image.get("href", "")
            require(owner not in icons and uri.startswith("data:image/"), f"{svg}: invalid icon on {owner}")
            icons[owner] = hashlib.sha256(base64.b64decode(uri.split(",", 1)[1], validate=True)).hexdigest()
    return icons, links


def local_pack(work, run, cloud, env):
    """Use two editions of a local asset and reopen the older file with neither installed."""
    folder = work / "marks"
    folder.mkdir()
    packs = []
    for version, color in enumerate(("#125079", "#995F40"), 1):
        (folder / "relay.svg").write_text(
            f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 24">'
            f'<path d="M1 2H39L1 23Z" fill="{color}"/></svg>', encoding="utf-8")
        path = work / f"local-{version}.zip"
        cloud("index", "--provider", "orbit", "--version", str(version), "--source", "fixture",
              "--license", "Apache-2.0", "--portable", folder, path)
        packs.append(path)
        cloud("install", path)
    diff = cloud("diff", *packs)
    require(len(diff["artwork_changed"]) == 1 and not diff["removed"], "asset replacement not reported")
    old, new = [cloud("search", "--provider", "orbit@" + v)["matches"][0] for v in ("1", "2")]
    require(old["sha256"] != new["sha256"], "versions collided")
    source = work / "orbit.yaml"
    source.write_text("nodes:\n  scene:\n    shape: composite\n    parts:\n"
                      f"    - {{id: relay, shape: rectangle, icon: '{old['ref']}'}}\n", encoding="utf-8")
    run("design", source, work / "local")
    # Drop the entire pack search path before parsing the saved project.
    env["ISOTOPO_PACKS"] = str(work / "removed")
    project = work / "local/project.isotopo.json"
    run("design", project, work / "reopened")
    require(cloud("audit", project)[0]["embedded"], "project lost its local icon")
    require((work / "local/topology.svg").read_bytes() == (work / "reopened/topology.svg").read_bytes(),
            "offline artwork changed")
    return diff


def clone_region(run, source, folder, group, links):
    run("design", "--clone", group, source, folder)
    summary = read(folder / "clone.json")
    ids = summary["ids"]
    require(group in ids and len(set(ids.values())) == len(ids), group + ": duplicate IDs")
    expected = list(links.values())
    excluded = []
    for i in range(len(links)):
        a, b = links[str(i)]
        if a in ids and b in ids:
            expected.append([ids[a], ids[b]])
        elif a in ids or b in ids:
            excluded.append(i)
    _, actual = geometry(folder / "topology.svg")
    require(sorted(expected) == sorted(actual.values()), group + ": clone rewired an external link")
    require(excluded == summary["excluded_edges"] == [e["index"] for e in summary["excluded_links"]],
            group + ": external link list changed")
    run("design", folder / "project.isotopo.json", folder / "again")
    require((folder / "again/topology.svg").read_bytes() == (folder / "topology.svg").read_bytes(),
            group + ": clone changed on reopen")
    return summary


def reconnect_region(work, run, exe, env):
    """Replay a selective cross-region link through the actual CLI and stdio server."""
    source = work / "azure-recovery/source.yaml"
    folder = work / "joined"
    invalid = work / "rejected"
    fail = subprocess.run([exe, "design", "--clone", "recovery", "--reconnect", "3", source, invalid],
                          cwd=work, env=env, capture_output=True, timeout=45)
    require(fail.returncode != 0 and not invalid.exists(), "internal edge accepted as an external link")
    run("design", "--clone", "recovery", "--reconnect", "4", "--width", "1440", source, folder)
    summary = read(folder / "clone.json")
    require(summary["excluded_edges"] == [1] and summary["reconnected_links"] == [
        {"index": 4, "from": "db.port-front", "to": "replica-copy.port-back"}],
        "reconnected traffic instead of replication")
    project = folder / "project.isotopo.json"
    original = project.read_bytes()
    require(not read(folder / "report.json").get("defects"), "joined design has residual defects")
    require(not json.loads(run("validate", project)).get("issues"), "unexpected validation issue")
    expected = geometry(folder / "topology.svg")
    for view in ("top", "iso"):
        out = folder / view
        run("render", "--projection", view, "--report", project, out)
        require(geometry(out / "topology.svg") == expected, view + ": project geometry lost")
        require(not read(out / "report.json").get("defects"), view + ": residual export issue")
        project = out / "topology.isotopo.json"
        require(project.read_bytes() == original, view + ": view change rewrote project")
    svg = (folder / "topology.svg").read_bytes()
    require(svg == (folder / "iso/topology.svg").read_bytes(), "project projection round trip changed SVG")

    mcp = work / "mcp-joined"
    body = mcp_design(work, env, source, mcp, clone=["recovery"], reconnect=[4])
    require(body["clone"] == summary and (mcp / "topology.svg").read_bytes() == svg,
            "CLI and MCP disagree about the reconnected region")
    return summary


def mcp_design(work, env, source, mcp, *, width=1440, **options):
    server = work / ("isotopo-mcp.exe" if os.name == "nt" else "isotopo-mcp")
    if not server.is_file():
        subprocess.run(["go", "build", "-o", server, "./cmd/isotopo-mcp"], cwd=ROOT, check=True)
    init = dict(jsonrpc="2.0", id=1, method="initialize", params=dict(
        protocolVersion="2024-11-05", capabilities={}, clientInfo=dict(name="region-replay", version="1")))
    ready = dict(jsonrpc="2.0", method="notifications/initialized")
    call = dict(jsonrpc="2.0", id=2, method="tools/call", params=dict(name="iso_design", arguments=dict(
        dsl=source.read_text(encoding="utf-8"), format="yaml", output_dir=str(mcp.resolve()),
        width=width, **options)))
    proc = subprocess.run([server], input="".join(json.dumps(x) + "\n" for x in (init, ready, call)),
                          text=True, encoding="utf-8", cwd=work, env=env, capture_output=True, check=True, timeout=45)
    result = next(m["result"] for m in map(json.loads, proc.stdout.splitlines()) if m.get("id") == 2)
    body = result["content"][0]["text"]
    require(not result.get("isError"), body[:250])
    return json.loads(body)


def insert_template(work, run, env):
    """Adding the same topology twice must not wire a copy to its original."""
    source = work / "aws-dual-az/source.yaml"
    joined = work / "zones.yaml"
    joined.write_bytes(run("cloud", "insert", "--template", "aws-dual-az", source))
    cli, agent = work / "zones-cli", work / "zones-mcp"
    run("design", "--width", "1920", "--reading-views", joined, cli)
    require(not read(cli / "report.json").get("defects"), "combined diagram has residual issues")
    require(read(cli / "reading/coverage.json")["complete"], "incomplete combined reading views")
    result = mcp_design(work, env, source, agent, width=1920, insert_template="aws-dual-az")
    ids = result["template_ids"]
    require(ids["pool"] == "pool-1", "scope not independently remapped")
    before, edges = geometry(work / "aws-dual-az/design/topology.svg")
    expected = {**before, **{ids[k]: v for k, v in before.items()}}
    links = {**edges, **{str(int(k) + len(edges)): [ids[a], ids[b]] for k, (a, b) in edges.items()}}
    require((cli / "topology.svg").read_bytes() == (agent / "topology.svg").read_bytes(),
            "template insertion differs between MCP and CLI")
    for view in ("top", "iso"):
        run("render", "--projection", view, agent / "project.isotopo.json", cli / view)
        require(geometry(cli / view / "topology.svg") == (expected, links), "template lost a service or link")
    return ids


def reuse_region(work, run, cloud):
    """Replay the guide. A named copy adds only the internal recovery link."""
    component = work / "recovery.json"
    component.write_bytes(run("cloud", "extract", work / "azure-recovery/source.yaml", "recovery"))
    data = read(component)
    require(sorted(data["inputs"]) == ["backup.port-left", "replica.port-back"] and not data["outputs"],
            "recovery component lost its attachment points")
    target = work / "aws-dual-az/source.yaml"
    combined = work / "combined.yaml"
    combined.write_bytes(run("cloud", "insert", "--label", "East region", target, component))
    require(b"East region" in combined.read_bytes() and b"East region" not in component.read_bytes(),
            "component label was not isolated to the new instance")
    run("design", combined, work / "combined")
    saved = work / "combined/project.isotopo.json"
    require(all(r["embedded"] for r in cloud("audit", saved)), "mixed project requires local assets")
    old, edges = geometry(work / "aws-dual-az/design/topology.svg")
    new, links = geometry(work / "combined/topology.svg")
    require(old.items() <= new.items() and new.keys() - old.keys() == {"backup-1", "replica-1"},
            "component replaced an existing icon")
    require(edges.items() <= links.items() and len(links) == len(edges) + 1
            and links[str(len(edges))] == ["backup-1", "replica-1"], "component changed connections")


def check_single_service(work, run, cloud, ref):
    """Exercise an unused catalog entry without counting it as a full example."""
    path = work / ("single-" + ref.removeprefix("cloud://").replace("/", "-"))
    path.mkdir()
    source = path / "service.yaml"
    source.write_text("canvas: {background: '#ffffff'}\nnodes:\n  scene:\n    shape: composite\n"
                      "    parts:\n      - id: sample\n        shape: rectangle\n"
                      f"        icon: {json.dumps(ref)}\n        label: Service\n"
                      "        style: {text: {orient: screen}}\n", encoding="utf-8")
    run("design", source, path / "design")
    saved = path / "design/project.isotopo.json"
    audit = cloud("audit", saved)
    require(len(audit) == 1 and audit[0]["ref"] == ref and audit[0]["owners"] == ["sample"]
            and audit[0]["embedded"] and not audit[0].get("problem"),
            ref + ": portable binding missing")
    first = path / "design/topology.svg"
    icons, links = geometry(first)
    require(list(icons) == ["sample"] and not links, ref + ": missing standalone icon")
    for view in ("top", "iso"):
        out = path / view
        run("render", "--projection", view, "--report", saved, out)
        require(not read(out / "report.json").get("defects"), ref + ": " + view + " rendering issue")
        require(geometry(out / "topology.svg") == (icons, links), ref + ": identity changed")
        saved = out / "topology.isotopo.json"
    require(first.read_bytes() == (path / "iso/topology.svg").read_bytes(), ref + ": replay changed")
    return icons["sample"]


def verify(work):
    exe = work / ("isotopo.exe" if os.name == "nt" else "isotopo")
    subprocess.run(["go", "build", "-o", exe, "./cmd/isotopo"], cwd=ROOT, check=True)
    env = dict(os.environ, ISOTOPO_PACKS=str(work / "empty"))

    def run(*args):
        result = subprocess.run([exe, *args], cwd=work, env=env, capture_output=True, timeout=90)
        require(result.returncode == 0, f"{args}: {result.stderr.decode('utf8', errors='replace')}")
        return result.stdout

    def cloud(*args):
        return json.loads(run("cloud", *args))

    catalog, usage = {}, {}
    for manifest in sorted((PROVIDERS / "packs").glob("*/manifest.yaml")):
        pack = cloud("check", manifest.parent)
        key = pack["namespace"] + "@" + pack["version"]
        declared = {entry["icon"]: entry["sha256"] for entry in pack["services"]}
        found = {}
        while True:
            page = cloud("search", "--provider", key, "--limit", "100", "--offset", str(len(found)))
            before = len(found)
            found.update({m["ref"]: m["sha256"] for m in page["matches"]})
            if len(found) == page["total"]:
                break
            require(len(found) > before, key + ": pagination did not advance")
        require(declared == found and declared, key + ": installed catalog differs from manifest")
        catalog[key] = dict(source=pack["source"], license=pack["license"], portable=pack["portable"],
                            services=sorted(declared))
        usage.update({ref: [] for ref in declared})

    for term in ("queue", "消息队列"):
        matches = cloud("search", term)["matches"]
        require(len({r["ref"].split("@")[0] for r in matches}) >= 2, term + ": ambiguity lost")
    projects = {}
    groups = {"aws-dual-az": "az_a", "azure-recovery": "recovery", "gcp-regions": "region_east"}
    names = cloud("template")
    require(set(names) == {p.stem for p in (PROVIDERS / "templates").glob("*.yaml")}, "template list drift")
    for name in names:
        path = work / name
        path.mkdir()
        source = path / "source.yaml"
        source.write_bytes(run("cloud", "template", name))
        project = ROOT / "docs/assets/cloud" / (name + ".isotopo.json")
        bindings = cloud("audit", project)
        owners = set()
        for binding in bindings:
            ref = binding["ref"]
            require(ref in usage and binding["embedded"] and not binding.get("problem"), f"{name}: {ref}")
            owners.update(binding["owners"])
            usage[ref].append(name)
        run("design", "--width", "960", "--reading-views", source, path / "design")
        run("design", "--width", "960", project, path / "offline")
        original = (path / "design/topology.svg").read_bytes()
        require(original == (path / "offline/topology.svg").read_bytes(), name + ": changed on reopen")
        coverage = read(path / "design/reading/coverage.json")
        require(coverage["complete"] and coverage["width"] == 960, name + ": incomplete details")
        views = {}
        for projection in ("iso", "top"):
            target = path / projection
            run("render", "--projection", projection, "--report", source, target)
            report = read(target / "report.json")
            require(not report.get("defects"), f"{name}/{projection}: {report.get('defects')}")
            views[projection] = geometry(target / "topology.svg")
        icons, links = views["iso"]
        require(icons and links and views["top"] == views["iso"], name + ": projection mismatch")
        require(icons.keys() == owners and owners <= coverage["node_coverage"].keys(), name + ": owner mismatch")
        require(links.keys() == coverage["edge_coverage"].keys(), name + ": edge coverage mismatch")
        details = {"960": len(coverage["views"])}
        for width in ("320", "576", "1440", "1600"):
            target = path / width
            run("design", "--width", width, "--reading-views", project, target)
            bundle = read(target / "reading/coverage.json")
            require(bundle["complete"] and bundle["width"] == int(width)
                    and links.keys() == bundle["edge_coverage"].keys()
                    and owners <= bundle["node_coverage"].keys(), f"{name}: incomplete details at {width}px")
            details[width] = len(bundle["views"])
        projects[name] = dict(icons=icons, edges=links, details=details,
                              sha256=hashlib.sha256(original).hexdigest())
        if name in groups:
            projects[name]["clone"] = clone_region(run, source, path / "clone", groups[name], links)
        print(f"{name}: {len(icons)} services, {len(links)} links", file=sys.stderr)

    reuse_region(work, run, cloud)
    projects["azure-recovery"]["reconnect"] = reconnect_region(work, run, exe, env)
    projects["aws-dual-az"]["insert_template"] = insert_template(work, run, env)
    for pack in catalog.values():
        pack["examples"] = {ref: usage[ref] for ref in pack["services"] if usage[ref]}
        pack["catalog_only"] = [ref for ref in pack.pop("services") if not usage[ref]]
        pack["standalone"] = {ref: check_single_service(work, run, cloud, ref) for ref in pack["catalog_only"]}
    return dict(platform=platform.system(), packs=catalog, projects=projects, local_pack=local_pack(work, run, cloud, env))


def compare(reports, *, linux_windows=False):
    # Renderer hashes may differ across hosts. Compare the logical output
    # separately from replay determinism on a single host.
    results = [read(report) for report in reports]
    expected = ["Linux", "Windows"] if linux_windows else ["Darwin", "Linux", "Windows"]
    platforms = sorted(r["platform"] for r in results)
    require(platforms == expected, f"expected one report per platform {expected}, got {platforms}")
    for report in results:
        for project in report["projects"].values():
            for key in ("sha256", "details"):
                project.pop(key)
        require(report["local_pack"] == results[0]["local_pack"], "local pack drift")
        require(report["packs"] == results[0]["packs"], report["platform"] + ": catalog drift")
        require(report["projects"] == results[0]["projects"], report["platform"] + ": icon or edge drift")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--compare", type=Path, help="compare native reports in a directory")
    parser.add_argument("--linux-windows", action="store_true", help="compare exactly Linux and Windows")
    parser.add_argument("--output", type=Path, help="write a UTF-8 report to a file")
    args = parser.parse_args()
    if args.compare:
        compare(sorted(args.compare.glob("*.json")), linux_windows=args.linux_windows)
    else:
        with tempfile.TemporaryDirectory(prefix="cloud-review-") as temp:
            report = json.dumps(verify(Path(temp)), indent=2, sort_keys=True)
        if args.output:
            args.output.write_text(report + "\n", encoding="utf-8")
        else:
            print(report)
