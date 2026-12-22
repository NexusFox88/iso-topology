"""Run against a local scripts/build-playground.sh build."""

import json
import sys

from playwright.sync_api import expect, sync_playwright

with sync_playwright() as pw:
    browser = pw.chromium.launch()
    page = browser.new_page()
    base = sys.argv[1].rstrip("/") + "/"
    page.route("**/lite.wasm*", lambda route: route.abort(), times=1)
    page.goto(base + "?example=aws")
    expect(page.locator("#retry")).to_be_visible()
    expect(page.locator("#download-svg")).to_be_disabled()
    expect(page.locator("#starter")).to_be_visible()
    page.click("#retry")
    expect(page.locator("#apply")).to_be_enabled(timeout=30000)
    expect(page.locator("#starter")).to_be_hidden()
    page.goto(base + "?example=service")
    expect(page.locator("#apply")).to_be_enabled(timeout=30000)
    yaml = page.input_value("#source").replace(
        "    parts:", "    layout: { mode: auto, engine: dagre }\n    parts:"
    )
    with page.expect_response("**/engine.wasm.gz*", timeout=45000) as request:
        page.fill("#source", yaml)
        expect(page.locator("#download-svg")).to_be_disabled()
    assert request.value.ok
    expect(page.locator("#apply")).to_be_enabled(timeout=45000)
    with page.expect_download() as saved:
        page.click("#download-project")
    project = json.loads(saved.value.path().read_text())
    assert project["source"] == yaml and len(project["layout_state"]["positions"]) == 3
    print("Retry kept the example and Dagre replay retained the submitted source")
    browser.close()
