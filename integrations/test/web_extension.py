"""Drive the actual VS Code for the Web test server on localhost."""

import re
import sys
import time
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

out = Path(sys.argv[1]).resolve()
out.mkdir(parents=True, exist_ok=True)


def run(browser, blocked):
    tag = "no-worker" if blocked else "preview"
    ctx = browser.new_context(
        viewport={"width": 1440, "height": 870},
        record_video_dir=out,
        record_video_size={"width": 1440, "height": 870},
    )
    if blocked:
        ctx.add_init_script(
            "if(window.parent!==window.top) Object.defineProperty(window,'Worker',{value:undefined})"
        )
    ctx.route(
        "**/*",
        lambda r: (
            r.continue_()
            if re.match(r"^http://([a-z0-9-]+\.)?localhost:39644/", r.request.url)
            else r.abort()
        ),
    )
    page = ctx.new_page()
    page.goto("http://localhost:39644/")
    page.get_by_text("office-network.isotopo.json", exact=True).first.dblclick()
    page.wait_for_timeout(650)
    page.keyboard.press("F1")
    page.keyboard.type("Set Active Editor Read-only in Session")
    page.get_by_role(
        "option", name=re.compile("Set Active Editor Read-only in Session")
    ).first.click()
    page.wait_for_timeout(450)
    page.keyboard.type("x")
    page.wait_for_timeout(350)
    page.screenshot(path=out / "readonly.png")
    expect(
        page.get_by_text("Editor is read-only because", exact=False).first
    ).to_be_visible()
    expect(page.locator(".view-line").first).to_have_text("{")
    print("Write refused in the virtual document")
    page.keyboard.press("Escape")
    page.keyboard.press("F1")
    page.keyboard.type("iso-topology: Open Read-only")
    expect(page.locator(".quick-input-widget")).to_contain_text("Web Preview")
    page.keyboard.press("Enter")
    deadline = time.monotonic() + 25
    while time.monotonic() < deadline:
        panel = next((f for f in page.frames if f.locator("iso-diagram").count()), None)
        if panel:
            break
        page.wait_for_timeout(250)
    else:
        raise AssertionError("Preview panel did not load")
    status = panel.locator("body > p")
    if blocked:
        expect(status).to_contain_text("cannot run the local worker", timeout=10000)
        expect(panel.locator("iso-diagram")).to_be_hidden()
    else:
        expect(status).to_contain_text("Read-only", timeout=25000)
        expect(panel.locator("iso-diagram img")).to_have_js_property("complete", True)
        page.screenshot(path=out / "iso.png")
        panel.get_by_role("button", name="Plan", exact=True).click()
        expect(panel.get_by_role("button", name="Plan", exact=True)).to_have_attribute(
            "aria-pressed", "true"
        )
        panel.get_by_role("combobox").select_option("build")
        expect(panel.get_by_role("combobox")).to_have_value("build")
        page.wait_for_timeout(800)
    page.screenshot(path=out / (tag + ".png"))
    print(tag, status.inner_text())
    ctx.close()
    page.video.save_as(out / (tag + ".webm"))


with sync_playwright() as pw:
    browser = pw.chromium.launch()
    run(browser, False)
    run(browser, True)
    browser.close()
