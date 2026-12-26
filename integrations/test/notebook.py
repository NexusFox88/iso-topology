"""Execute a wheel in two independent kernels and verify the offline HTML."""

import base64
import shutil
import sys
from pathlib import Path

import nbformat as nb
from bs4 import BeautifulSoup
from iso_topology_notebook import render
from nbclient import NotebookClient
from nbconvert import HTMLExporter
from playwright.sync_api import sync_playwright

folder = Path(sys.argv[1]).resolve()
folder.mkdir()
source = Path("docs/assets/office-network")
for file in ("office-network.isotopo.json", "before.isotopo.json"):
    shutil.copyfile(source / file, folder / file)
code = nb.v4.new_code_cell
md = nb.v4.new_markdown_cell
doc = nb.v4.new_notebook(
    cells=[
        md(
            "# Where did cable C17 move?\nFind the connection to Build 02 in each revision."
        ),
        code(
            'from iso_topology_notebook import render\nbefore = render("before.isotopo.json", "top")\nafter = render("office-network.isotopo.json", "top")\ndisplay(before)'
        ),
        md(
            "## Compare the plans\nRead the two changed endpoints. The other eight links should match."
        ),
        code(
            'print("Removed", sorted(set(before.connections) - set(after.connections)))\nprint("Added", sorted(set(after.connections) - set(before.connections)))\ndisplay(after)'
        ),
        md(
            "## Check the final placement\nTrace the new path from Access B to Build 02."
        ),
        code('display(render("office-network.isotopo.json", "iso"))'),
        md(
            "To edit in Studio, save a new file with `after.save_project('copy.isotopo.json')`."
        ),
    ]
)


def fresh():
    clean = nb.reads(nb.writes(doc), as_version=4)
    NotebookClient(
        clean,
        timeout=90,
        kernel_name="python3",
        resources={"metadata": {"path": str(folder)}},
    ).execute()
    for c in clean.cells:
        c.metadata.pop("execution", None)
        c.metadata.pop("trusted", None)
    assert "sw_b.port-right" in clean.cells[3].outputs[
        0
    ].text or "sw_b.port-right" in str(clean.cells[3].outputs)
    pictures = [
        o.data["image/png"]
        for c in clean.cells
        if c.cell_type == "code"
        for o in c.outputs
        if "data" in o
    ]
    assert len(pictures) == 3 and len(set(pictures)) == 3
    assert all(base64.b64decode(png).startswith(b"\x89PNG") for png in pictures)
    return clean, pictures


first, images = fresh()
second, again = fresh()
assert images == again
nb.write(second, folder / "office.ipynb")
html, _ = HTMLExporter().from_notebook_node(second)
static = BeautifulSoup(html, "html.parser")
for script in static.select("script, link"):
    script.decompose()
static.title.string = "Where did cable C17 move?"
static.head.insert(
    0,
    static.new_tag(
        "meta",
        attrs={
            "http-equiv": "Content-Security-Policy",
            "content": "default-src 'none'; img-src data:; style-src 'unsafe-inline'; font-src data:",
        },
    ),
)
(folder / "office.html").write_text(str(static), encoding="utf8")
with sync_playwright() as pw:
    browser = pw.chromium.launch()
    page = browser.new_page(java_script_enabled=False, offline=True)
    page.route("https://**/*", lambda route: route.abort())
    page.goto((folder / "office.html").as_uri())
    assert page.evaluate(
        "Array.from(document.images).filter(i=>i.naturalWidth===1280).length===3"
    )
    browser.close()
copy = folder / "copy.isotopo.json"
snapshot = render(folder / "office-network.isotopo.json")
snapshot.save_project(copy)
assert copy.read_bytes() == (folder / "office-network.isotopo.json").read_bytes()
try:
    snapshot.save_project(copy)
except FileExistsError:
    pass
else:
    raise AssertionError("Overwrite allowed")
print(
    "Two fresh kernels, three matching PNGs, offline HTML, exact project and overwrite protection OK"
)
