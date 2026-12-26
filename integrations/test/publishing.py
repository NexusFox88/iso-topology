"""Check built handbook and slide deck from an isolated static directory."""

import sys
import threading
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

root = Path(sys.argv[1]).resolve()
out = Path(sys.argv[2]).resolve()
out.mkdir(exist_ok=True, parents=True)


class Files(SimpleHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        if self.path.split("?")[0] in ["/talk/1", "/talk/2", "/talk/3", "/talk/print"]:
            self.path = "/talk/index.html"
        super().do_GET()


def inspect(page):
    errors = []

    def intercept(route):
        url = route.request.url
        if url.startswith(origin + "/"):
            route.continue_()
        else:
            errors.append(url)
            route.abort()

    page.route("**/*", intercept)
    page.on("response", lambda r: errors.append(r.url) if r.status >= 400 else None)
    page.on("pageerror", lambda e: errors.append(str(e)))
    return errors


def handbook(browser, theme, width):
    page = browser.new_page(
        java_script_enabled=False,
        color_scheme=theme,
        viewport={"width": width, "height": 800},
    )
    errors = inspect(page)
    page.goto(origin + "/handbook/")
    images = []
    for name in ["plan", "rack"]:
        image = page.locator("figure img")
        expect(image).to_be_visible()
        image.scroll_into_view_if_needed()
        expect(image).to_have_js_property("complete", True)
        assert image.evaluate("el=>el.naturalWidth") > 0
        assert page.evaluate("document.documentElement.scrollWidth<=innerWidth")
        images.append(image.get_attribute("src"))
        page.screenshot(path=out / f"{name}-{theme}-{width}.png")
        if name == "plan":
            page.locator('a[href="/handbook/briefing/"]').click()
    assert len(set(images)) == 2
    page.locator('main a[href="/handbook/"]').first.click()
    expect(page).to_have_url(origin + "/handbook/")
    assert not errors, errors
    print("handbook", theme, width, "OK")
    page.close()


def talk(browser):
    ctx = browser.new_context(
        viewport={"width": 1280, "height": 720},
        record_video_dir=out,
        record_video_size={"width": 1280, "height": 720},
    )
    page = ctx.new_page()
    errors = inspect(page)
    page.goto(origin + "/talk/")
    for step in range(3):
        if step:
            page.keyboard.press("ArrowRight")
        page.wait_for_timeout(220)
        print(page.url, page.locator("h1:visible").all_text_contents(), errors)
        expect(page.locator("h1:visible").first).to_contain_text(
            ["Trace C17", "Unplug", "Plug C17"][step]
        )
        page.mouse.move(90, 100)
        page.wait_for_timeout(700)
        print("slide", step + 1, "errors", errors)
        page.screenshot(path=out / f"slide-{step + 1}.png")
        assert page.locator("img:visible").first.evaluate("el=>el.naturalWidth") > 0
        if step == 1:
            page.get_by_role("button", name="Replay cable move").click()
            page.wait_for_function(
                "document.querySelector('.stage video')?.currentTime>1.5", timeout=4500
            )
    page.wait_for_function(
        "!document.querySelector('.stage video') || document.querySelector('.stage video').paused"
    )
    page.keyboard.press("ArrowLeft")
    button = page.get_by_role("button", name="Replay cable move")
    button.click()
    assert page.locator(".stage video:visible").evaluate("v=>v.currentTime") < 1
    page.wait_for_function(
        "document.querySelector('.stage video')?.currentTime>4.7", timeout=7500
    )
    expect(button).to_be_visible()
    page.keyboard.press("ArrowRight")
    page.wait_for_timeout(900)
    ctx.close()
    page.video.save_as(out / "replay.webm")
    assert not errors, errors
    print("slide navigation, pause, replay OK")


with (
    ThreadingHTTPServer(("127.0.0.1", 0), partial(Files, directory=root)) as server,
    sync_playwright() as pw,
):
    origin = "http://127.0.0.1:" + str(server.server_port)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    browser = pw.chromium.launch()
    for theme in ["light", "dark"]:
        for width in [360, 1200]:
            handbook(browser, theme, width)
    assert (root / "talk/slidev-exported.pdf").read_bytes().startswith(b"%PDF")
    talk(browser)
    browser.close()
    server.shutdown()
