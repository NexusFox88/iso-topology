"""Validate a production site on a subpath, including versioned translations."""

import os
import threading
from base64 import b64decode
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

from playwright.sync_api import sync_playwright


class Site(SimpleHTTPRequestHandler):
    def translate_path(self, path):
        if path.startswith("/manual/"):
            return super().translate_path(path[len("/manual") :])
        return super().translate_path("/missing")

    def log_message(self, *args):
        pass


root = Path(os.getenv("OUT_DIR", "dist/field-guide")).resolve()
site = root / "examples/docusaurus/build"
originals = Path(__file__).resolve().parents[2] / "docs/assets/office-network"
views = [(originals / f"office-network{x}.svg").read_bytes() for x in ["", "-flat"]]


def check(page, image, locale, expected):
    page.wait_for_function("document.querySelector('figure img').naturalWidth>0")
    assert b64decode(image.get_attribute("src").split(",")[1]) == views[expected]
    alt = image.get_attribute("alt")
    assert alt == page.locator("figcaption").inner_text()
    assert ("从" if locale else "connects") in alt


def exercise(browser, origin, scripts):
    page = browser.new_page(java_script_enabled=scripts)
    errors = []
    page.set_default_timeout(6000)
    page.on("pageerror", lambda error: errors.append(str(error)[:140]))
    page.on("response", lambda r: errors.append(r.status) if r.status >= 400 else None)
    page.on(
        "request",
        lambda r: (
            errors.append(r.url[:100])
            if r.url.startswith("http")
            and (not r.url.startswith(origin) or ".wasm" in r.url)
            else None
        ),
    )
    for locale in ["", "zh-Hans/"]:
        for index, ver in enumerate(["", "1.0/"]):
            page.goto(origin + locale + ver)
            image = page.locator("figure img").first
            image.scroll_into_view_if_needed()

            check(page, image, locale, index)
            if scripts:
                button = page.locator("figure button").first
                button.click()
                check(page, image, locale, 1 - index)
                page.locator("figure button").nth(1).click()
                page.locator("dialog[open]").wait_for()
                page.keyboard.press("Escape")
                page.locator("dialog[open]").wait_for(state="hidden")
                button.click()
                check(page, image, locale, index)
            else:
                assert not page.locator("figure button").count()
            print(
                locale + ver or "/",
                "interactive" if scripts else "static",
                "matches both" if scripts else "matches poster",
                flush=True,
            )
        page.evaluate("scrollTo(0,0)")
        page.screenshot(path=str(root / f"docu-{bool(locale)}-{scripts}.png"))
    assert not errors, errors
    page.close()


with (
    ThreadingHTTPServer(("127.0.0.1", 0), partial(Site, directory=site)) as http,
    sync_playwright() as p,
):
    threading.Thread(target=http.serve_forever, daemon=True).start()
    origin = f"http://127.0.0.1:{http.server_port}/manual/"
    browser = p.chromium.launch()
    for scripts in [False, True]:
        exercise(browser, origin, scripts)
    browser.close()
    http.shutdown()
