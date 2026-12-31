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
        elif self.path in ("/slow.json", "/large.json") and not self.server.resume.is_set():
            # Send a partial body so even buffering clients expose the headers.
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", "2097153" if self.path == "/large.json" else "32768")
            self.end_headers()
            self.wfile.write(b"{" + b" " * 16383)
            self.server.resume.wait(20)
            return
        elif self.path == "/slow.json":
            data = (fixture / "office-network.isotopo.json").read_bytes()
            mime = "application/json"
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


def check_stalled_project(browser, url, server):
    page = browser.new_page(viewport={"width": 320, "height": 640})
    server.resume.clear()
    try:
        page.goto(url)
        view = page.locator("iso-diagram")
        view.evaluate("""v=>{
          v.errors=[]
          v.addEventListener('diagramerror', e=>v.errors.push(e.detail.message))
          v.setAttribute('src','./slow.json')
        }""")
        view.get_by_text("Explore diagram").click()
        expect(view.get_by_role("status")).to_have_text("Opening project…")
        help_link = view.locator("summary")
        expect(help_link).to_be_visible(timeout=2000)
        help_link.press("Enter")
        expect(view.locator(".command")).to_have_text(
            "isotopo render --projection iso diagram.isotopo.json preview"
        )
        view.get_by_text("Cancel").click()
        expect(view.get_by_role("status")).to_have_text("Loading cancelled.")
        assert not view.evaluate("v=>v.errors.length")
        view.get_by_text("Retry").click()
        assert not view.evaluate("v=>v.el('details').open")
        expect(view.get_by_role("status")).to_have_text("Interactive view timed out.", timeout=11000)
        expect(help_link).to_be_visible()
        expect(view.get_by_alt_text("Static diagram")).to_be_visible()
        expect(page.get_by_text("Download")).to_be_visible()
        assert view.evaluate("v=>!v.busy && v.errors.length===1 && v.abort.signal.aborted")
        assert not page.workers
        server.resume.set()
        view.get_by_text("Retry").click()
        expect(view.get_by_role("status")).to_contain_text("9 nodes", timeout=12000)
        assert view.evaluate("v=>v.errors.length===1")
        expect(help_link).to_be_hidden()
        server.resume.clear()
        view.evaluate("v=>v.setAttribute('src','./large.json')")
        expect(view.get_by_role("status")).to_contain_text("2 MiB", timeout=2000)
        expect(view.get_by_alt_text("Static diagram")).to_be_visible()
        expect(view.get_by_text("Reload file")).to_be_visible()
        expect(view.locator(".command")).to_be_visible()
        assert page.evaluate("document.body.scrollWidth <= innerWidth")
        view.evaluate("""v=>{
          v.setAttribute('format','yaml')
          v.setAttribute('projection','top')
          v.setAttribute('src','/private?token=secret')
          v.source='x'.repeat(2097153)
        }""")
        expect(view.get_by_role("status")).to_contain_text("2 MiB")
        expect(view.locator("footer button")).to_be_hidden()
        expect(view.locator(".command")).to_be_visible()
        expect(view.locator(".command")).to_have_text(
            "isotopo render --projection top diagram.yaml preview"
        )
        assert "secret" not in view.locator("details").inner_text()
    finally:
        server.resume.set()
        page.close()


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
    # Opt-in path tracing should survive projection changes, including
    # the direction, and relinquish the viewport when the reader exits.
    view.evaluate("v=>v.setAttribute('follow','')")
    view.get_by_text("Isometric", exact=True).click()
    routes = view.get_by_role("combobox", name="Follow a connection")
    expect(routes).to_be_visible(timeout=15000)
    view.evaluate("v=>v.viewport={x:.12,y:0,scale:1.2}")
    routes.select_option(index=1)
    active = routes.input_value()
    view.get_by_text("Plan", exact=True).click()
    page.wait_for_function("document.querySelector('iso-diagram').view==='top'")
    expect(routes).to_have_value(active)
    expect(view.locator(".wire-hit.active")).to_have_attribute("data-wire",active)
    routes.select_option("")
    assert view.evaluate("v=>Math.abs(v.viewport.x-.12)<.001 && v.viewport.scale===1.2")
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
        server.resume = threading.Event()
        threading.Thread(target=server.serve_forever, daemon=True).start()
        for name in ("chromium", "webkit", "firefox"):
            browser = getattr(p, name).launch()
            try:
                run(browser, f"http://127.0.0.1:{server.server_port}/")
                check_stalled_project(browser, f"http://127.0.0.1:{server.server_port}/", server)
                print(name, browser.version, "viewer OK", flush=True)
            finally:
                browser.close()
        server.shutdown()
