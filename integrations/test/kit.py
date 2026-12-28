"""Load a standalone kit after installing its tarball in a fresh directory."""

import os
import threading
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

root = Path(os.environ["KIT"]) / "public"


class Site(SimpleHTTPRequestHandler):
    def log_message(self, *args):
        pass


def verify(browser, url, name):
    page = browser.new_page(java_script_enabled=name != "no-js")
    requests = []
    errors = []
    page.on("request", lambda req: requests.append(req.url))
    page.on("pageerror", lambda err: errors.append(str(err)))
    page.goto(url + ("react.html" if name == "react" else "index.html"))
    viewer = page.locator("iso-diagram")
    if name == "no-js":
        assert viewer.locator("img").evaluate("img=>img.complete && img.naturalWidth>0")
        assert not any(".wasm" in u for u in requests)
    else:
        if name == "react":
            viewer.get_by_text("Explore diagram").wait_for()
            assert not any(".wasm" in u or ".isotopo.json" in u for u in requests)
            viewer.get_by_text("Explore diagram").click()
        expect(viewer.locator("[role=status]")).to_contain_text(
            "9 nodes", timeout=45000
        )
        viewer.locator("select").select_option("build")
        viewer.get_by_text("Plan", exact=True).click()
        page.wait_for_function(
            "document.querySelector('iso-diagram').view==='top' && document.querySelector('iso-diagram').selected==='build'"
        )
        page.wait_for_function(
            "document.querySelector('iso-diagram').shadowRoot.querySelector('img').naturalWidth>0"
        )
    if out := os.environ.get("KIT_SHOTS"):
        page.screenshot(path=Path(out) / (name + ".png"))
    assert all(r.startswith((url, "data:", "blob:")) for r in requests)
    assert not errors, errors
    print(name, "OK", flush=True)
    page.close()


with (
    ThreadingHTTPServer(("127.0.0.1", 0), partial(Site, directory=root)) as server,
    sync_playwright() as pw,
):
    threading.Thread(target=server.serve_forever, daemon=True).start()
    for engine in [pw.chromium, pw.webkit, pw.firefox]:
        print(engine.name, flush=True)
        browser = engine.launch()
        for host in ["no-js", "html", "react"]:
            verify(browser, f"http://127.0.0.1:{server.server_port}/", host)
        browser.close()
    server.shutdown()
