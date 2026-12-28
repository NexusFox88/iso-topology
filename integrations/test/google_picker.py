"""Drive the bound-script picker with real PNGs and a local stand-in for the RPC."""
import base64
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

picker = Path("integrations/attachments/google/Picker.html").resolve().as_uri()
office = Path("docs/assets/office-network")
iso = (office / "office-network.png").read_bytes()
plan = (office / "office-network-flat.png").read_bytes()
bridge = """
window.calls = []
window.google = {script: {run: {
  withSuccessHandler(fn) { this.ok = fn; return this },
  withFailureHandler(fn) { this.fail = fn; return this },
  applyDiagram(...args) { calls.push(args) }
}}}
"""


def check(page, connected):
    requests = []
    errors = []
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.route("http{,s}://**/*", lambda r: (requests.append(r.request.url), r.abort()))
    if connected:
        page.add_init_script(bridge)
    page.goto(picker)
    chooser = page.locator("input")
    picture = page.locator("img")
    insert = page.get_by_role("button", name="Insert a copy")
    refresh = page.get_by_role("button", name="Refresh selected")
    status = page.get_by_role("status")

    def choose(data, view="isometric"):
        name = f"diagram-abcdef123456-{view}.png"
        chooser.set_input_files({"name": name, "mimeType": "image/png", "buffer": data})
        expect(chooser).to_be_enabled()
        return name

    def fit():
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
        assert page.evaluate("document.documentElement.scrollHeight <= innerHeight")

    expect(insert).to_be_disabled()
    choose(iso)
    expect(picture).to_be_visible()
    expect(picture).to_have_attribute("alt", "Isometric view")
    fit()
    page.get_by_role("button", name="Actual size").click()
    assert page.locator("section").evaluate("el => el.scrollLeft > 0 && el.scrollTop > 0")
    fit()
    page.keyboard.press("Escape")
    expect(page.get_by_role("button", name="Actual size")).to_be_focused()
    # Click a label a quarter of the way across the fitted bitmap.
    box = picture.bounding_box()
    factor = min(box["width"] / 1600, box["height"] / 918)
    page.mouse.click(box["x"] + box["width"] / 2 - 400 * factor, box["y"] + box["height"] / 2)
    center = page.locator("section").evaluate("el => el.scrollLeft + el.clientWidth / 2")
    assert abs(center - 400) < 8, center
    page.keyboard.press("Escape")
    if connected:
        assert page.evaluate("calls.length") == 0
        # Selecting a bad file clears the previous approval and its visible pixels.
        for invalid in (b"not a PNG", iso[:-8], iso + b"private", iso[:33] + b"extra" + iso[33:]):
            choose(invalid)
            expect(status).to_contain_text("PNG")
            expect(picture).to_be_hidden()
            expect(refresh).to_be_disabled()
            expect(insert).to_be_disabled()
        for index, (action, button) in enumerate([("insert", insert), ("refresh", refresh)]):
            name = choose(plan, "plan")
            expect(picture).to_have_attribute("alt", "Wiring plan")
            expect(button).to_be_enabled()
            fit()
            button.click()
            expect(chooser).to_be_disabled()
            expect(refresh).to_be_disabled()
            expect(insert).to_be_disabled()
            page.wait_for_function(f"calls.length === {index + 1}")
            sent, encoded, mode = page.evaluate("calls.at(-1)")
            assert (sent, base64.b64decode(encoded), mode) == (name, plan, action)
            if not index:
                page.evaluate("google.script.run.fail(Error('No permission.'))")
                expect(status).to_contain_text("manually")
            else:
                page.evaluate("google.script.run.ok('Updated.')")
                expect(status).to_have_text("Updated.")
            expect(chooser).to_be_enabled()
            expect(button).to_be_disabled()
    else:
        expect(status).to_contain_text("Local preview only")
        expect(insert).to_be_disabled()
        expect(refresh).to_be_disabled()
    assert not errors and not requests, (errors, requests)


with sync_playwright() as pw:
    for engine in (pw.chromium, pw.webkit, pw.firefox):
        browser = engine.launch()
        for width, connected in [(320, True), (620, True), (390, False)]:
            page = browser.new_page(viewport={"width": width, "height": 540})
            check(page, connected)
            print(engine.name, width, "RPC stub" if connected else "local only", "passed", flush=True)
            page.close()
        browser.close()
