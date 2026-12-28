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
    "targets": {
        "viewBox": "0 0 1818 1758",
        "faces": [
            {"id": "a", "points": "500,500 650,500 650,650 500,650"},
            {"id": "b", "points": "750,750 900,750 900,900 750,900"},
        ],
    },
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

    send({**result, "sourceLocked": True})
    expect(page.locator("#sourceHint")).to_be_visible()
    expect(page.locator("#source")).to_be_hidden()
    expect(page.locator("#options")).to_be_enabled()
    for width in (300, 390, 556, 650, 880):
        page.set_viewport_size({"width": width, "height": 590})
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), width
        page.locator("#targets polygon[data-id=a]").click()
        expect(page.locator("#targets path")).to_have_attribute("data-id", "a")
        page.get_by_label("Find device").select_option("b")
        expect(page.locator("#targets path")).to_have_attribute("data-id", "b")
        assert page.evaluate("messages.length") == 0
    send(result)
    expect(page.locator("#sourceHint")).to_be_hidden()
    expect(page.locator("#source")).to_be_visible()
    expect(page.locator("#top")).to_have_attribute("aria-pressed", "true")
    # A theme can supply pastel icon colours that are unreadable as body text.
    review = page.get_by_role("complementary", name="Git review")
    for width, foreground, background in [(300, "#202124", "#fafafa"), (650, "#eee", "#111")]:
        page.set_viewport_size({"width": width, "height": 590})
        page.evaluate("""([fg, bg]) => {
            const style = document.documentElement.style
            style.setProperty('--vscode-editor-foreground', fg)
            style.setProperty('--vscode-editor-background', bg)
            style.setProperty('--vscode-foreground', fg)
            style.setProperty('--vscode-testing-iconPassed', bg)
            style.setProperty('--vscode-editorWarning-foreground', bg)
        }""", [foreground, background])
        for heading in ("Checks passed", "Changes requested", "No policy in this commit"):
            data = {"heading": heading, "connections": "+  rack.<port> → build.left",
                    "summary": "0 moved · 8 unchanged routes"}
            send({"review": data, "revision": 2})
            expect(review.locator("strong")).to_have_text(heading)
            expect(review.locator("pre")).to_have_text(data["connections"])
            assert review.evaluate("""el => el.scrollWidth <= el.clientWidth &&
                [...el.children].every(child =>
                    getComputedStyle(child).color === getComputedStyle(document.body).color)""")
            send({"review": "stale", "revision": 1})
            expect(review.locator("p")).to_have_text(data["summary"])
        send({"review": "", "revision": 2})
        expect(review).to_be_hidden()
    page.set_viewport_size({"width": 880, "height": 590})
    face = page.locator("#targets polygon[data-id=a]")
    frame = page.locator("#targets path")
    for width in (300, 320, 390, 510, 540, 556, 650, 880):
        page.set_viewport_size({"width": width, "height": 590})
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), width
        assert abs(page.locator("#source").bounding_box()["y"] - page.locator("#locate").bounding_box()["y"]) < 6
        face.click()
        assert page.evaluate("messages.pop()") == {"action": "locate", "id": "a", "revision": 2}
        expect(frame).to_have_attribute("data-id", "a")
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
    assert page.evaluate("messages.pop()") == {"action": "locate", "id": "b", "revision": 2}
    expect(frame).to_have_attribute("data-id", "b")
    send({"selection": "a", "revision": 1})
    expect(frame).to_have_attribute("data-id", "b")
    send({"selection": "a", "revision": 2})
    expect(frame).to_have_attribute("data-id", "a")
    expect(page.locator("#locate")).to_have_value("a")
    page.locator("#fit").click()
    page.locator("#targets polygon[data-id=b]").click()
    expect(frame).to_have_attribute("data-id", "b")
    page.locator("#fit").click()
    page.locator("#edit").click()
    assert page.evaluate("messages.pop()") == {"action": "edit", "revision": 2}
    send({"project": True, "revision": 3, "busy": True})
    expect(face).to_have_count(0)
    expect(frame).to_have_count(0)
    for control in ("edit", "options", "head", "studio", "locate"):
        expect(page.locator("#" + control)).to_be_disabled()
    send({**result, "revision": 3, "project": False})
    expect(page.locator("#edit")).to_be_hidden()
    expect(page.locator("#head")).to_be_hidden()
    assert not errors, errors
    browser.close()
    print("Desktop preview layout, keyboard export, node lookup and stale actions passed")
