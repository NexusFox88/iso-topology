"""Contract test for a trusted, patched Topology Views source checkout."""
import ast
import base64
import html
import io
import sys
import xml.dom.minidom
from pathlib import Path
from types import SimpleNamespace
from xml.etree import ElementTree as ET


def load_function(directory, file, name):
    # Exercise the upstream definitions in isolation without a site database.
    tree = ast.parse((directory / file).read_text())
    fn = next(n for n in tree.body if isinstance(n, ast.FunctionDef) and n.name == name)
    context = {
        "xml": xml, "base64": base64,
        "format_html": lambda pattern, *args: pattern.format(*(html.escape(str(v)) for v in args)),
        "get_image_from_url": lambda value: value,
        "staticfiles_storage": SimpleNamespace(open=lambda *_: io.BytesIO(
            b'<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50">'
            b'<rect width="50" height="50" fill="#247279"/></svg>')),
    }
    exec("from __future__ import annotations\n" + ast.unparse(fn), context)
    return context[name]


def test_export(root, out):
    folder = root / "netbox_topology_views"
    create = load_function(folder, "views.py", "create_edge")
    export = load_function(folder, "utils.py", "export_data_to_xml")
    nodes = [dict(id=k, label="Switch", x=x, y=100, image="test") for k, x in [(3, 100), (4, 530)]]
    cable = SimpleNamespace(pk=17, label="C17", get_absolute_url=lambda: "/cables/17/")
    a = dict(device_id=3, interface_id=38, termination_name="B08", termination_device_name="Switch")
    b = dict(device_id=4, interface_id=41, termination_name="eth1", termination_device_name="Switch")
    for show, label in [(False, False), (True, False), (False, True), (True, True)]:
        edge = create(11, a, b, True, show, label, cable=cable)
        doc = export(dict(nodes=nodes, edges=[edge]))
        cell = ET.fromstring(doc).find(".//mxCell[@edge='1']")
        assert cell.get("source") == "node_3" and cell.get("target") == "node_4"
        assert ("C17" in cell.get("value", "")) == label
        assert ("B08 — eth1" in cell.get("value", "")) == show
        if show:
            assert cell.get("interface_a_id") == "38" and cell.get("interface_b_id") == "41"
        else:
            assert cell.get("interface_a_id") is None
    with out.open("xb") as f:
        f.write(doc)
    cable.label = "<a> & 17"
    doc = export(dict(nodes=nodes, edges=[create(11, a, b, True, True, True, cable=cable)]))
    edge = ET.fromstring(doc).find(".//mxCell[@edge='1']")
    assert "<a> & 17" in edge.get("value") and "html=0" in edge.get("style")
    print("C17 · B08 (#38) to eth1 (#41). All four visibility settings passed.")


if __name__ == "__main__":
    test_export(Path(sys.argv[1]), Path(sys.argv[2]))
