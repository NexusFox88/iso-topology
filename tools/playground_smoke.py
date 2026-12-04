#!/usr/bin/env python3
"""Exercise README editing, matched downloads, re-import, and legacy entry points."""
import json
import os
import re
import time
from pathlib import Path
from urllib.parse import parse_qsl, urlencode, urljoin, urlsplit, urlunsplit
from playwright.sync_api import sync_playwright, expect

url = os.environ.get("PLAYGROUND_URL", "https://nexusfox88.github.io/iso-topology/")
expected = os.environ.get("EXPECTED_COMMIT")
parts = urlsplit(url)
query = dict(parse_qsl(parts.query)) | {"example": "service", "task": "readme"}
task_url = urlunsplit(parts._replace(query=urlencode(query)))
with sync_playwright() as p:
    browser = p.chromium.launch()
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
    expect(page.locator("#apply")).to_be_enabled()
    expect(page.locator("#source")).to_have_value(re.compile("Public deployment verified"))
    expect(page.locator("#step-edit")).to_have_attribute("data-complete", "true")
    source = page.locator("#source").input_value()
    downloads = {}
    for button, name in [("#download-source", "architecture.yaml"), ("#download-svg", "architecture.svg")]:
        with page.expect_download() as info:
            page.click(button)
        assert info.value.suggested_filename == name
        downloads[name] = Path(info.value.path()).read_text()
        if name == "architecture.yaml":
            expect(page.locator("#step-export")).to_have_attribute("data-complete", "false")
    assert downloads["architecture.yaml"] == source
    assert "Public deployment verified" in downloads["architecture.svg"]
    expect(page.locator("#step-export")).to_have_attribute("data-complete", "true")

    # A new revision must not inherit the previous revision's export completion.
    changed = source.replace("Public deployment verified", "Changed after export")
    page.fill("#source", changed)
    expect(page.locator("#step-export")).to_have_attribute("data-complete", "false")
    expect(page.locator("#export-status")).to_contain_text("Export both files again")
    expect(page.locator("#apply")).to_be_enabled()
    with page.expect_download() as info:
        page.click("#download-svg")
    assert "Changed after export" in Path(info.value.path()).read_text()
    expect(page.locator("#step-export")).to_have_attribute("data-complete", "false")

    page.fill("#source", "nodes: [")
    expect(page.locator("#download-svg")).to_be_disabled()
    expect(page.locator("#status")).to_have_text("Needs attention")
    expect(page.locator("#download-source")).to_be_disabled()
    # Re-open the actual earlier download, then export its rendered revision.
    page.set_input_files("#file", {
        "name": "architecture.yaml", "mimeType": "text/yaml",
        "buffer": downloads["architecture.yaml"].encode(),
    })
    expect(page.locator("#source")).to_have_value(source)
    expect(page.locator("#apply")).to_be_enabled()
    with page.expect_download() as info:
        page.click("#download-svg")
    restored_svg = Path(info.value.path()).read_text()
    assert "Public deployment verified" in restored_svg
    assert "Changed after export" not in restored_svg
    expect(page.locator("#step-export")).to_have_attribute("data-complete", "true")
    page.set_viewport_size({"width": 390, "height": 844})
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    expect(page.locator("#download-svg")).to_be_visible()

    # Preserve ordinary entry points and all existing template deep links.
    legacy = browser.new_page()
    for example in ("service", "rag", "mcp"):
        legacy.goto(urlunsplit(parts._replace(query=urlencode({"example": example}))))
        expect(legacy.locator("#apply")).to_be_enabled(timeout=90000)
        expect(legacy.locator("#readme-task")).to_be_hidden()
        expect(legacy.locator("#readme-handoff")).to_be_hidden()
        expect(legacy.locator(f'[data-template="{example}"]')).to_have_attribute("aria-pressed", "true")
    print(json.dumps({"url": task_url, "version": version,
                      "readme_edit_export_reimport_stale_mobile_legacy": "passed",
                      "first_ready_seconds": first_ready_seconds}))
    browser.close()
