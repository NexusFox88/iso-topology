"""Compare the office cable revisions and export passive standalone SVGs."""

import os
import threading
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

root = Path(__file__).resolve().parents[2]
site = Path(os.environ.get("OUT_DIR", root / "dist/sdk"))
fixture = root / "docs/assets/office-network"
evidence = os.getenv("DIFF_EVIDENCE")


def read(name):
    return (fixture / (name + ".isotopo.json")).read_text(encoding="utf8")


class Site(SimpleHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        if self.path != "/":
            return super().do_GET()
        self.send_response(200)
        self.send_header("Content-Type", "text/html; charset=utf-8")
        self.end_headers()
        self.wfile.write(
            b"""<!doctype html><style>body{margin:0 auto;max-width:1440px}</style><iso-diff></iso-diff>"""
        )


def test(browser, engine, url):
    options = {
        "viewport": {"width": 1400, "height": 870},
        "reduced_motion": "no-preference",
    }
    if evidence and engine == "chromium":
        options["record_video_dir"] = evidence
        options["record_video_size"] = options["viewport"]
    page = browser.new_page(**options)
    page.set_default_timeout(14000)
    failures = []
    page.on("pageerror", lambda e: failures.append(str(e)[:120]))
    page.on(
        "request",
        lambda r: (
            failures.append(r.url[:100])
            if r.url.startswith("http") and not r.url.startswith(url)
            else None
        ),
    )
    page.goto(url)
    page.evaluate(
        """async ([base, approved, wrong])=>{
        const {defineIsoDiff}=await import('/diff.js')
        const {createWorkerEngine}=await import('/worker.js')
        defineIsoDiff()
        const app=document.querySelector('iso-diff')
        const engine=createWorkerEngine({assets:'./'})
        Object.assign(window,{base,approved,wrong,app,engine, show:(a,b)=>app.load({engine,before:engine.open(a),after:engine.open(b)})})
        await show(base,approved)
    }""",
        [read("before"), read("office-network"), read("wrong")],
    )

    def capture(name):
        if evidence and engine == "chromium":
            page.wait_for_timeout(650)
            page.screenshot(path=str(Path(evidence) / f"{name}.png"), full_page=True)

    page.locator("li button").first.wait_for()
    assert page.evaluate("app.changes.map(c=>c.kind)") == ["structure", "structure"]
    expect(page.locator("footer span:not([role])")).to_contain_text("highlight")
    page.locator("nav select").select_option("layout")
    expect(page.locator("nav [role=status]")).to_have_text("No matching changes")
    expect(page.locator("footer span:not([role])")).to_contain_text("All changes")
    expect(page.locator("[data-action=play]")).to_be_hidden()
    page.locator("nav select").select_option("all")
    page.emulate_media(reduced_motion="reduce")
    expect(page.locator("[data-action=play]")).to_be_disabled()
    page.emulate_media(reduced_motion="no-preference")
    capture("rewire")
    page.locator("[data-action=play]").click()
    expect(page.locator("[data-action=play]")).to_have_text("Pause")
    page.locator("[data-action=play]").click()
    page.locator("[data-action=next]").click()
    expect(page.locator("li button[aria-current=true]")).to_contain_text("B08")
    page.locator("[data-action=in]").click()
    assert page.evaluate("app.panes.every(p=>p.viewport.scale>1)")
    page.locator("[data-action=fit]").click()
    page.evaluate("""() => app.addEventListener('exportrequest', e => {
        e.preventDefault()
        window.request = e.detail
    }, {once: true})""")
    page.locator("[data-action=motion]").click()
    assert page.evaluate("window.request.animated && window.request.projection === app.view.value")
    for key in ("static", "motion"):
        if engine == "chromium":
            with page.expect_download() as result:
                page.locator(f"[data-action={key}]").click()
            download = result.value
            contents = Path(download.path()).read_text(encoding="utf8")
            assert contents.count("data:image/svg+xml;base64,") == 2
            assert "<script" not in contents
            assert ("prefers-reduced-motion" in contents) == (key == "motion")
            if evidence:
                download.save_as(Path(evidence) / download.suggested_filename)
    page.wait_for_function("app.panes.every(p=>p.result)")
    animation = browser.new_page(reduced_motion="no-preference")
    svg = page.evaluate("app.exportSVG(true)")
    animation.set_content(svg)
    animation.wait_for_function("document.getAnimations().length===1")
    animation.emulate_media(reduced_motion="reduce")
    animation.wait_for_function("document.getAnimations().length===0")
    animation.close()
    page.locator("header select[aria-label=Projection]").select_option("top")
    page.wait_for_function("app.panes.every(p=>p.view==='top')")
    capture("plan")
    page.evaluate("show(base,wrong)")
    page.locator("li button").last.click()
    expect(page.locator("li button[aria-current=true]")).to_contain_text("NAS")
    assert page.evaluate("app.panes[0].selected==='' && app.panes[1].selected==='nas'")
    capture("wrong")
    page.evaluate(
        """async()=>{const b=JSON.parse(approved); b.source=b.source.replace('C17 · B08','C17 · B07');await show(approved,JSON.stringify(b))}"""
    )
    assert page.evaluate("app.changes.map(c=>c.kind)") == ["labels"]
    page.evaluate(
        """async()=>{const b=JSON.parse(approved); b.source=b.source.replace('label: Build 02','label: Runner 02');await show(approved,JSON.stringify(b))}"""
    )
    expect(page.locator("li button[aria-current=true]")).to_contain_text("Runner 02")
    expect(page.locator("nav")).to_be_hidden()
    assert page.evaluate("app.panes.every(p=>p.selected==='build')")
    # The workbench theme can be independent of the operating system.
    for scheme, surface, ink in [
        ("light", "#1e1e1e", "#ccc"),
        ("dark", "#fff", "#252525"),
    ]:
        page.emulate_media(color_scheme=scheme)
        ratio = page.evaluate("""([surface,ink]) => {
          app.style.setProperty('--iso-surface', surface)
          app.style.setProperty('--iso-text', ink)
          const row = app.shadowRoot.querySelector('li button')
          const parse = value => value.match(/[0-9.]+/g).map(Number)
          const base = parse(getComputedStyle(app).backgroundColor)
          const tint = parse(getComputedStyle(row).backgroundColor)
          const a = tint[3] ?? 1
          const bg = base.map((c,i) => c*(1-a) + tint[i]*a)
          const lum = values => values.slice(0,3).reduce((sum,v,i) => {
            v /= 255
            return sum + [.2126,.7152,.0722][i] * (v <= .04045 ? v/12.92 : ((v+.055)/1.055)**2.4)
          },0)
          const x=lum(bg), y=lum(parse(getComputedStyle(row).color))
          app.style.removeProperty('--iso-surface')
          app.style.removeProperty('--iso-text')
          return (Math.max(x,y)+.05)/(Math.min(x,y)+.05)
        }""", [surface,ink])
        assert ratio >= 4.5, (scheme, ratio)
    page.emulate_media(color_scheme="light")
    capture("rename")
    page.evaluate(
        """async()=>{const b=JSON.parse(approved); b.layout_state.positions.build.x+=40;await show(approved,JSON.stringify(b))}"""
    )
    expect(page.locator("li button")).to_contain_text("896")
    capture("saved")
    page.evaluate("""async()=>{
      const moved=await engine.edit(engine.open(approved),[{kind:'move',target:'node',id:'build',dwx:165,dwy:55}])
      await show(approved,moved.source)
    }""")
    page.locator("li button").first.click()
    expect(page.locator("li button").first).to_contain_text("Build 02")
    capture("move")
    page.emulate_media(reduced_motion="reduce", color_scheme="dark")
    expect(page.locator("[data-action=play]")).to_be_hidden()
    # A split editor gives each diagram about half the width of the panel.
    page.set_viewport_size({"width": 680, "height": 810})
    boxes = [pane.bounding_box() for pane in page.locator("iso-diagram main").all()]
    assert len(boxes) == 2 and boxes[0]["y"] == boxes[1]["y"]
    assert all(box["height"] >= box["width"] * 0.55 for box in boxes)
    capture("split")
    page.set_viewport_size({"width": 350, "height": 850})
    assert page.evaluate("document.documentElement.scrollWidth<=innerWidth")
    capture("mobile")
    page.evaluate("show(approved,approved)")
    expect(page.locator("nav [role=status]")).to_have_text("No visible changes")
    expect(page.locator("footer span:not([role])")).to_be_empty()
    page.evaluate("app.remove();engine.dispose()")
    assert not failures, failures
    page.close()
    print(
        engine,
        "views / replay / export / labels / wrong target / saved position / reduced motion / mobile OK",
        flush=True,
    )


with (
    ThreadingHTTPServer(("127.0.0.1", 0), partial(Site, directory=site)) as http,
    sync_playwright() as p,
):
    threading.Thread(target=http.serve_forever, daemon=True).start()
    for engine in ("chromium", "webkit", "firefox"):
        browser = getattr(p, engine).launch()
        test(browser, engine, f"http://127.0.0.1:{http.server_port}/")
        browser.close()
    http.shutdown()
