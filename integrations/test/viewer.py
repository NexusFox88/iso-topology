"""Check the public component against a local HTTP server with no CDN."""
import os
import threading
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

root = Path(__file__).resolve().parents[2]
assets = Path(os.environ.get("OUT_DIR", root / "dist/sdk"))
fixture = root / "docs/assets/office-network"
three = (root / 'integrations/test/three.yaml').read_text()
html = b"""<!doctype html><html lang="en"><meta charset="utf-8">
<title>Local diagrams</title><body>
<iso-diagram src="./office-network.isotopo.json" defer>
  <img style="max-width:100%" src="./office-network.svg" alt="Static diagram">
</iso-diagram>
<a download href="./office-network.isotopo.json">Download</a>
<script type=module>import {defineIsoDiagram} from './viewer.js'; defineIsoDiagram()</script>
</body></html>"""


class Demo(SimpleHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        if self.path == "/":
            data = html
            mime = "text/html"
        elif self.path in ("/office-network.svg", "/office-network.isotopo.json"):
            data = (fixture / self.path[1:]).read_bytes()
            mime = "image/svg+xml" if self.path.endswith(".svg") else "application/json"
        elif self.path.startswith("/broken/"):
            return self.send_error(404)
        else:
            return super().do_GET()
        self.send_response(200)
        self.send_header("Content-Type", mime)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)


def run(browser, url):
    nojs = browser.new_page(java_script_enabled=False)
    nojs.goto(url)
    assert nojs.locator("img").evaluate("(img)=>img.naturalWidth>0")
    nojs.close()
    page = browser.new_page(has_touch=True, device_scale_factor=2, color_scheme="dark")
    requests = []
    page.on("request", lambda req: requests.append(req.url))
    page.goto(url)
    view = page.locator("iso-diagram").first
    expect(view.locator("footer")).to_contain_text("Static preview")
    assert not any(".wasm" in u or u.endswith(".json") for u in requests)
    view.get_by_text("Explore diagram").tap()
    expect(view.locator("footer")).to_contain_text("9 nodes", timeout=30000)
    view.locator("select").select_option("build")
    expect(view.locator("footer")).to_contain_text("Access B → Build 02 (C17 · B08)")
    view.get_by_text("Plan", exact=True).click()
    page.wait_for_function("document.querySelector('iso-diagram').view==='top'")
    expect(view.locator("select")).to_have_value("build")
    view.locator("main").press("0")
    view.locator("main").press("ArrowLeft")
    assert "30px" in view.locator("section").get_attribute("style")
    for width in [320, 576, 1600]:
        page.set_viewport_size({"width": width, "height": 860})
        assert page.evaluate("document.body.scrollWidth <= innerWidth")
    page.emulate_media(color_scheme="light")
    page.evaluate("""source=>{
      const b=document.createElement('iso-diagram')
      b.source=source
      b.setAttribute('format','yaml')
      document.body.append(b)
    }""", three)
    other = page.locator("iso-diagram").last
    expect(other.locator("footer")).to_contain_text("3 nodes", timeout=30000)
    assert len(page.workers) == 2
    other.locator("select").select_option("db")
    expect(view.locator("select")).to_have_value("build")
    view.evaluate("""v=>{for(let i=0;i<20;i++)v.setAttribute('projection',i%2?'top':'iso')}""")
    assert len(page.workers) == 2
    assert view.evaluate("v=>v.selected==='build' && v.view==='top'")
    other.evaluate("v=>v.remove()")
    view.evaluate("v=>v.setAttribute('assets','/broken/')")
    expect(view.get_by_text("Retry")).to_be_visible(timeout=12000)
    expect(view.get_by_alt_text("Static diagram")).to_be_visible()
    expect(page.get_by_text("Download")).to_be_visible()
    assert all(u.startswith((url, "blob:", "data:")) for u in requests)
    view.evaluate("v=>v.remove()")
    page.wait_for_timeout(250)
    assert not page.workers
    page.close()


if __name__ == "__main__":
    with ThreadingHTTPServer(("127.0.0.1", 0), partial(Demo, directory=assets)) as server, sync_playwright() as p:
        threading.Thread(target=server.serve_forever, daemon=True).start()
        for name in ("chromium", "webkit", "firefox"):
            browser = getattr(p, name).launch()
            try:
                run(browser, f"http://127.0.0.1:{server.server_port}/")
                print(name, browser.version, "viewer OK", flush=True)
            finally:
                browser.close()
        server.shutdown()
