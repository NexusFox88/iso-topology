#!/usr/bin/env python3
"""Check the deployed no-account edit/export flow from a fresh browser context."""
import json
import os
import re
import time
import xml.etree.ElementTree as ET
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

url = os.environ.get("PLAYGROUND_URL", "https://nexusfox88.github.io/iso-topology/")
expected = os.environ.get("EXPECTED_COMMIT")
with sync_playwright() as p:
    browser = p.chromium.launch()
    page = browser.new_page(viewport={"width": 1440, "height": 1000})
    started = time.monotonic()
    response = page.goto(url, wait_until="domcontentloaded", timeout=60000)
    assert response.status == 200, response.status
    page.locator("#apply").wait_for()
    expect(page.locator("#apply")).to_be_enabled(timeout=90000)
    first_ready_seconds = round(time.monotonic() - started, 2)
    version = page.request.get(url + "version.json").json()
    if expected:
        assert version["commit"] == expected, version
    page.fill("#label", "Public deployment verified")
    page.click("#apply")
    expect(page.locator("#apply")).to_be_enabled(timeout=45000)
    expect(page.locator("#source")).to_have_value(re.compile("Public deployment verified"))
    source = page.locator("#source").input_value()
    downloads = {}
    for button, name in [("#download-source", "architecture.yaml"), ("#download-svg", "architecture.svg"), ("#download-project", "architecture.isotopo.json")]:
        with page.expect_download() as info:
            page.click(button)
        file = Path(info.value.path())
        downloads[name] = file.read_text()
    assert downloads["architecture.yaml"] == source
    root = ET.fromstring(downloads["architecture.svg"])
    text = " ".join("".join(el.itertext()) for el in root.iter() if el.tag.rsplit("}", 1)[-1] == "text")
    assert "Public deployment verified" in text
    project = json.loads(downloads["architecture.isotopo.json"])
    assert project["source"] == source and project["layout_state"]["version"] == 1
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
    page.set_input_files("#file", {"name": "architecture.isotopo.json", "mimeType": "application/json", "buffer": downloads["architecture.isotopo.json"].encode()})
    expect(page.locator("#source")).to_have_value(source)
    expect(page.locator("#apply")).to_be_enabled(timeout=45000)
    assert page.locator("#node option").count() == before_count
    page.fill("#source", "nodes: [")
    assert page.locator("#download-svg").is_disabled()
    expect(page.locator("#status")).to_have_text("Needs attention")
    assert page.locator("#download-source").is_disabled()
    assert page.locator("#download-project").is_disabled()
    expect(page.locator("#undo")).to_be_enabled()
    page.click("#undo")
    expect(page.locator("#source")).to_have_value(source)
    page.fill("#source", source)
    expect(page.locator("#apply")).to_be_enabled(timeout=45000)
    page.set_viewport_size({"width": 390, "height": 844})
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    print(json.dumps({"url": url, "version": version, "edit_export_error_mobile": "passed", "first_ready_seconds": first_ready_seconds}))
    browser.close()
