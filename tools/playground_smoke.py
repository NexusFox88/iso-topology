#!/usr/bin/env python3
"""Exercise README editing, matched downloads, re-import, and legacy entry points."""
import json
import os
import re
import time
import xml.etree.ElementTree as ET
from pathlib import Path
from urllib.parse import parse_qsl, urlencode, urljoin, urlsplit, urlunsplit
from playwright.sync_api import sync_playwright, expect
from playground_handoffs import check_handoff

def svg_text(svg):
    root = ET.fromstring(svg)
    return " ".join(" ".join(el.itertext()) for el in root.iter() if el.tag.rsplit("}", 1)[-1] == "text")

def open_file(page, payload):
    # File.text() is asynchronous. With identical YAML, an enabled Apply button
    # and unchanged source can both belong to the previous render. Wait for the
    # new blob URL, which renderResult publishes only for the accepted revision.
    previous_preview = page.locator("#diagram").get_attribute("src")
    page.set_input_files("#file", payload)
    expect(page.locator("#diagram")).not_to_have_attribute("src", previous_preview, timeout=45000)
    expect(page.locator("#apply")).to_be_enabled(timeout=45000)

def download(page, button):
    with page.expect_download() as event:
        page.click(button)
    return Path(event.value.path()).read_bytes()


def routes(svg):
    return {(e.get("data-from"), e.get("data-to")): e.get("d")
            for e in ET.fromstring(svg).iter() if "data-connector" in e.attrib}


def check_exercise(browser, base, example, width):
    page = browser.new_page(viewport={"width": width, "height": 850})
    query = dict(parse_qsl(base.query))
    query.pop("task", None)
    query["example"] = example
    page.goto(urlunsplit(base._replace(query=urlencode(query))), wait_until="domcontentloaded")
    expect(page.locator("#download-svg")).to_be_enabled(timeout=90000)
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    if width == 390:
        page.click("#zoom")
        canvas = page.locator("#canvas")
        expect(page.locator("#zoom")).to_have_text("Fit diagram")
        assert canvas.evaluate("el => el.scrollWidth > el.clientWidth && el.scrollLeft > 0")
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
        page.click("#zoom")
        assert canvas.evaluate("el => el.scrollWidth === el.clientWidth")
        page.set_viewport_size({"width": 1340, "height": 850})
        expect(page.locator("#zoom")).to_be_hidden()
        page.set_viewport_size({"width": width, "height": 850})
        expect(page.locator("#zoom")).to_be_visible()
    before = json.loads(download(page, "#download-project"))
    original = routes(download(page, "#download-svg"))
    if example == "replica":
        expect(page.locator("#switch-read")).to_have_text("Read from Replica")
        page.click("#switch-read")
    else:
        expect(page.locator("#label")).to_have_value("API / ECS")
        page.fill("#label", "Orders")
        page.click("#apply")
    expect(page.locator("#undo")).to_be_enabled(timeout=45000)
    data = download(page, "#download-project")
    after = json.loads(data)
    svg = download(page, "#download-svg")
    assert after["layout_state"]["positions"] == before["layout_state"]["positions"]
    edited = routes(svg)
    if example == "replica":
        assert len(edited) == len(original) == 3
        assert edited.pop(("reports", "replica")).count("L") == 2
        original.pop(("reports", "primary"))
        assert edited == original
    else:
        assert "Orders" in svg_text(svg)
        assert original == edited
        icons = lambda src: re.findall(r'data:image/svg[+]xml;base64,[a-zA-Z0-9+/=]+', src)
        assert len(icons(after["source"])) == 5
        assert icons(before["source"]) == icons(after["source"])
    page.click("#undo")
    expect(page.locator("#redo")).to_be_enabled(timeout=45000)
    assert page.input_value("#source") == before["source"]
    page.click("#redo")
    expect(page.locator("#undo")).to_be_enabled(timeout=45000)
    assert page.input_value("#source") == after["source"]
    page.fill("#source", "nodes: [")
    expect(page.locator("#download-svg")).to_be_disabled()
    expect(page.locator("#download-project")).to_be_disabled()
    open_file(page, {"name": "revised.isotopo.json", "mimeType": "application/json", "buffer": data})
    assert download(page, "#download-svg") == svg
    page.close()


url = os.environ.get("PLAYGROUND_URL", "https://nexusfox88.github.io/iso-topology/")
expected = os.environ.get("EXPECTED_COMMIT")
parts = urlsplit(url)
query = dict(parse_qsl(parts.query)) | {"example": "service", "task": "readme"}
task_url = urlunsplit(parts._replace(query=urlencode(query)))
with sync_playwright() as p:
    browser = p.chromium.launch(channel=os.environ.get("PLAYWRIGHT_CHANNEL"))
    page = browser.new_page(viewport={"width": 1440, "height": 1000})
    started = time.monotonic()
    response = page.goto(task_url, wait_until="domcontentloaded", timeout=60000)
    assert response.status == 200, response.status
    expect(page.locator("#apply")).to_be_enabled(timeout=90000)
    first_ready_seconds = round(time.monotonic() - started, 2)
    version = page.request.get(urljoin(url, "version.json")).json()
    if expected:
        assert version["commit"] == expected, version
    expect(page.locator("#readme-task")).to_be_visible()
    expect(page.locator("#readme-handoff")).to_be_visible()
    expect(page.locator("#readme-markdown")).to_have_text(
        "![Service architecture](docs/architecture.svg)"
    )
    page.fill("#label", "Public deployment verified")
    page.click("#apply")
    expect(page.locator("#apply")).to_be_enabled(timeout=45000)
    expect(page.locator("#source")).to_have_value(re.compile("Public deployment verified"))
    expect(page.locator("#step-edit")).to_have_attribute("data-complete", "true")
    source = page.locator("#source").input_value()
    downloads = {}
    for button, name in [("#download-source", "architecture.yaml"), ("#download-svg", "architecture.svg"), ("#download-project", "architecture.isotopo.json")]:
        with page.expect_download() as info:
            page.click(button)
        assert info.value.suggested_filename == name
        downloads[name] = Path(info.value.path()).read_text()
        if name == "architecture.yaml":
            expect(page.locator("#step-export")).to_have_attribute("data-complete", "false")
    assert downloads["architecture.yaml"] == source
    root = ET.fromstring(downloads["architecture.svg"])
    text = " ".join("".join(el.itertext()) for el in root.iter() if el.tag.rsplit("}", 1)[-1] == "text")
    assert "Public deployment verified" in text
    project = json.loads(downloads["architecture.isotopo.json"])
    assert project["source"] == source and project["layout_state"]["version"] == 1
    # A project can change layout while leaving authored YAML byte-identical.
    moved_project = json.loads(downloads["architecture.isotopo.json"])
    moved_project["layout_state"]["positions"]["api"]["y"] += 120
    open_file(page, {"name": "moved.isotopo.json", "mimeType": "application/json", "buffer": json.dumps(moved_project).encode()})
    expect(page.locator("#apply")).to_be_enabled(timeout=45000)
    expect(page.locator("#source")).to_have_value(source)
    expect(page.locator("#step-export")).to_have_attribute("data-complete", "false")
    open_file(page, {"name": "architecture.isotopo.json", "mimeType": "application/json", "buffer": downloads["architecture.isotopo.json"].encode()})
    expect(page.locator("#apply")).to_be_enabled(timeout=45000)
    before_count = page.locator("#node option").count()
    page.click("#add")
    expect(page.locator("#apply")).to_be_enabled(timeout=45000)
    assert page.locator("#node option").count() == before_count + 1
    page.click("#undo")
    expect(page.locator("#apply")).to_be_enabled(timeout=45000)
    assert page.locator("#node option").count() == before_count
    page.click("#redo")
    expect(page.locator("#apply")).to_be_enabled(timeout=45000)
    assert page.locator("#node option").count() == before_count + 1
    open_file(page, {"name": "architecture.isotopo.json", "mimeType": "application/json", "buffer": downloads["architecture.isotopo.json"].encode()})
    expect(page.locator("#source")).to_have_value(source)
    expect(page.locator("#apply")).to_be_enabled(timeout=45000)
    assert page.locator("#node option").count() == before_count
    expect(page.locator("#step-export")).to_have_attribute("data-complete", "true")

    # A new revision must not inherit the previous revision's export completion.
    changed = source.replace("Public deployment verified", "Changed after export")
    page.fill("#source", changed)
    expect(page.locator("#step-export")).to_have_attribute("data-complete", "false")
    expect(page.locator("#export-status")).to_contain_text("Export both files again")
    expect(page.locator("#apply")).to_be_enabled(timeout=45000)
    with page.expect_download() as info:
        page.click("#download-svg")
    assert "Changed after export" in svg_text(Path(info.value.path()).read_text())
    expect(page.locator("#step-export")).to_have_attribute("data-complete", "false")

    page.fill("#source", "nodes: [")
    expect(page.locator("#download-svg")).to_be_disabled()
    expect(page.locator("#status")).to_have_text("Needs attention")
    assert page.locator("#download-source").is_disabled()
    assert page.locator("#download-project").is_disabled()
    expect(page.locator("#undo")).to_be_enabled(timeout=45000)
    page.click("#undo")
    expect(page.locator("#source")).to_have_value(changed)
    expect(page.locator("#apply")).to_be_enabled(timeout=45000)
    # Re-open the actual earlier download, then export its rendered revision.
    open_file(page, {
        "name": "architecture.yaml", "mimeType": "text/yaml",
        "buffer": downloads["architecture.yaml"].encode(),
    })
    expect(page.locator("#source")).to_have_value(source)
    expect(page.locator("#apply")).to_be_enabled(timeout=45000)
    with page.expect_download() as info:
        page.click("#download-svg")
    restored_svg = Path(info.value.path()).read_text()
    assert "Public deployment verified" in svg_text(restored_svg)
    assert "Changed after export" not in svg_text(restored_svg)
    expect(page.locator("#step-export")).to_have_attribute("data-complete", "true")
    page.set_viewport_size({"width": 390, "height": 844})
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    expect(page.locator("#download-svg")).to_be_visible()

    # Preserve ordinary entry points and all existing template deep links.
    legacy = browser.new_page()
    for example in ("service", "cache", "rag", "mcp"):
        legacy.goto(urlunsplit(parts._replace(query=urlencode({"example": example}))))
        expect(legacy.locator("#apply")).to_be_enabled(timeout=90000)
        expect(legacy.locator("#readme-task")).to_be_hidden()
        expect(legacy.locator("#readme-handoff")).to_be_hidden()
        expect(legacy.locator(f'[data-template="{example}"]')).to_have_attribute("aria-pressed", "true")
    # Source-identical layout edits must warn, survive cancellation, and undo.
    clean = browser.new_page()
    clean.goto(urlunsplit(parts._replace(query="example=service")))
    expect(clean.locator("#apply")).to_be_enabled(timeout=90000)
    with clean.expect_download() as info:
        clean.click("#download-project")
    baseline = json.loads(Path(info.value.path()).read_text())
    moved = json.loads(json.dumps(baseline))
    moved["layout_state"]["positions"]["api"]["y"] += 120
    moved["layout_state"]["positions"]["api"]["locked"] = True
    open_file(clean, {"name": "layout-only.isotopo.json", "mimeType": "application/json", "buffer": json.dumps(moved).encode()})
    expect(clean.locator("#apply")).to_be_enabled(timeout=45000)
    expect(clean.locator("#source")).to_have_value(baseline["source"])
    assert clean.evaluate("() => { const e = new Event('beforeunload', {cancelable:true}); dispatchEvent(e); return e.defaultPrevented; }")
    dialogs = []
    def cancel_reset(dialog):
        dialogs.append(dialog.message)
        dialog.dismiss()
    clean.on("dialog", cancel_reset)
    clean.click("#reset")
    assert len(dialogs) == 1 and "project" in dialogs[0]
    with clean.expect_download() as info:
        clean.click("#download-project")
    saved = json.loads(Path(info.value.path()).read_text())
    assert saved["source"] == baseline["source"]
    assert saved["layout_state"]["positions"]["api"]["locked"]
    assert saved["layout_state"]["positions"]["api"]["y"] == moved["layout_state"]["positions"]["api"]["y"]
    assert not clean.evaluate("() => { const e = new Event('beforeunload', {cancelable:true}); dispatchEvent(e); return e.defaultPrevented; }")
    clean.click("#undo")
    expect(clean.locator("#apply")).to_be_enabled(timeout=45000)
    with clean.expect_download() as info:
        clean.click("#download-project")
    undone = json.loads(Path(info.value.path()).read_text())
    assert undone == baseline
    print(json.dumps({"url": task_url, "version": version,
                      "readme_edit_export_reimport_stale_mobile_legacy": "passed",
                      "first_ready_seconds": first_ready_seconds}))
    for example in ("aws", "replica"):
        for width in (1340, 390):
            check_exercise(browser, parts, example, width)
            print(f"{example} at {width}px: edit, undo, export and reopen passed")
    for example in ("store", "sql", "team", "queue"):
        for width in (1360, 390):
            check_handoff(browser, parts, example, width)
    browser.close()
