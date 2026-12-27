"""Exercise the desktop webview with the same CSP and no desktop globals except postMessage."""

import base64
import subprocess
import tempfile
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

root = Path(__file__).resolve().parents[2]
html = subprocess.check_output(
    [
        "node",
        "--input-type=module",
        "-e",
        "import { previewHTML } from './integrations/vscode/preview.mjs';"
        "process.stdout.write(previewHTML('webviewtestnonce'))",
    ],
    cwd=root,
)
image = (root / "docs/assets/office-network/office-network-flat.svg").read_bytes()
result = {
    "project": True,
    "revision": 2,
    "status": "9 nodes · Saved",
    "sourceLabel": "Edit YAML",
    "nodes": ["a", "b"],
    "labels": {"a": "Switch", "b": "Switch"},
    "image": base64.b64encode(image).decode(),
    "projection": "top",
    "alt": "Network",
}

with tempfile.TemporaryDirectory() as tmp, sync_playwright() as playwright:
    index = Path(tmp) / "preview.html"
    index.write_bytes(html)
    browser = playwright.chromium.launch()
    page = browser.new_page()
    page.set_default_timeout(5000)
    page.add_init_script("""
        window.messages = [];
        window.acquireVsCodeApi = () => ({postMessage: m => messages.push(m)});
    """)
    errors = []
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.goto(index.as_uri())
    assert page.evaluate("messages.pop()") == {"action": "ready"}

    def send(payload):
        page.evaluate("data => window.dispatchEvent(new MessageEvent('message', {data}))", payload)

    send(result)
    expect(page.locator("#top")).to_have_attribute("aria-pressed", "true")
    for width in (300, 390, 540, 880):
        page.set_viewport_size({"width": width, "height": 590})
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), width
        page.locator("#options").click()
        expect(page.locator("#save")).to_be_focused()
        page.keyboard.press("ArrowDown")
        expect(page.locator("#png")).to_be_focused()
        page.keyboard.press("ArrowUp")
        expect(page.locator("#save")).to_be_focused()
        page.keyboard.press("Escape")
        expect(page.locator("#save")).to_be_hidden()
    page.locator("#options").click()
    page.locator("#save").click()
    assert page.evaluate("messages.pop()") == {"action": "save"}
    page.evaluate("HTMLCanvasElement.prototype.getContext = () => null")
    page.locator("#options").click()
    page.locator("#png").click()
    expect(page.get_by_text("PNG unavailable")).to_be_visible()
    expect(page.locator("#save")).to_be_focused()
    expect(page.locator("#png")).to_have_text("Retry PNG")
    page.keyboard.press("Enter")
    assert page.evaluate("messages.pop()") == {"action": "save"}
    expect(page.locator("#png")).to_have_text("Export PNG")
    page.locator("#locate").select_option(label="Switch · b")
    assert page.evaluate("messages.pop()") == {"action": "locate", "id": "b"}
    page.locator("#edit").click()
    assert page.evaluate("messages.pop()") == {"action": "edit", "revision": 2}
    send({"project": True, "revision": 3, "busy": True})
    for control in ("edit", "options", "head", "studio", "locate"):
        expect(page.locator("#" + control)).to_be_disabled()
    send({**result, "revision": 3, "project": False})
    expect(page.locator("#edit")).to_be_hidden()
    expect(page.locator("#head")).to_be_hidden()
    assert not errors, errors
    browser.close()
    print("Desktop preview layout, keyboard export, node lookup and stale actions passed")
