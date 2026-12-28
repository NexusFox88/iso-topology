"""Exercise host-owned edits through the public browser component."""

import json
import math
import os
import threading
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

repo = Path(__file__).resolve().parents[2]
assets = Path(os.environ.get("OUT_DIR", repo / "dist/sdk"))
fixture = repo / "docs/assets/office-network"
before = (fixture / "before.isotopo.json").read_text()
reference = json.loads((fixture / "office-network.isotopo.json").read_text())
three = (repo / "integrations/test/three.yaml").read_text()
out = os.environ.get("EDITOR_EVIDENCE")
if out:
    Path(out).mkdir(parents=True, exist_ok=True)


class Server(SimpleHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        if self.path != "/":
            return super().do_GET()
        self.send_response(200)
        self.send_header("Content-Type", "text/html;charset=utf-8")
        self.end_headers()
        self.wfile.write(b"""<!doctype html><html lang=en><meta charset=utf-8>
        <meta name=viewport content="width=device-width,initial-scale=1">
        <style>body{margin:0;background:#ecefee}iso-editor{max-width:1420px;margin:auto;--iso-height:clamp(320px,59vw,680px)}</style>
        <title>Office network</title><iso-editor></iso-editor></html>""")


def run(browser, url, engine):
    options = {}
    if out:
        options = {
            "record_video_dir": str(Path(out) / engine),
            "record_video_size": {"width": 1360, "height": 850},
        }
    page = browser.new_page(
        viewport={"width": 1360, "height": 850}, color_scheme="light", **options
    )
    errors = []
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.on(
        "request",
        lambda r: (
            None
            if r.url.startswith((url, "blob:"))
            and not r.url.startswith(url + "api/")
            and r.method == "GET"
            else errors.append(f"Unexpected host request: {r.method} {r.url[:120]}")
        ),
    )
    page.goto(url)
    page.evaluate(
        """async source=>{
      const {defineIsoEditor}=await import('./editor.js')
      const {open}=await import('./index.js')
      defineIsoEditor()
      window.editor=document.querySelector('iso-editor')
      window.writes=[]
      window.host=source
      window.load=async(source,format='project',origin='file')=>editor.load({
        documentId: format==='project'?'Office network':'Services', version:'1', document:open(source,{format,origin}),
        commit:async r=>{
          if(window.reject || r.expectedSource!==host || r.expectedVersion!=='1')return null
          writes.push(r.source);host=r.source;return '2'
        }
      })
      await load(source)
    }""",
        before,
    )
    ed = page.locator("iso-editor")
    status = ed.locator("output")
    alert = ed.locator("[role=alert]")

    def capture(name):
        if out:
            page.screenshot(path=str(Path(out) / f"{engine}-{name}.png"))

    def state(value):
        expect(status).to_have_text(value, timeout=45000)
        expect(alert).to_be_empty()

    def button(s):
        return ed.get_by_role("button", name=s, exact=True)

    def field(key):
        return ed.locator('[name="' + key + '"]')

    def check_painted_edits(rewire=False):
        # Time the user's actual Preview change path. A worker response alone
        # does not mean the SVG is decoded, current and ready to interact with.
        runs = int(os.getenv("ISOTOPO_EDIT_RUNS", "2"))
        if runs < 1:
            raise ValueError("ISOTOPO_EDIT_RUNS must be positive")
        timings = []
        original = json.loads(before)
        field("item").select_option("edge:8" if rewire else "node:build")
        for i in range(runs):
            button("Plan" if i % 2 == 0 else "Isometric").click()
            expect(field("label")).to_be_enabled()
            if rewire:
                target = original if i % 2 else reference
                field("from").select_option("sw_a.port-front" if i % 2 else "sw_b.port-right")
                field("to").select_option("build.port-back" if i % 2 else "build.port-left")
                label = "C17 · A08" if i % 2 else "C17 · B08"
            else:
                label = f"Build {i + 3:02}"
            field("label").fill(label)
            elapsed = page.evaluate(
                """async ([label,rewire])=>{
                  const frame=()=>new Promise(ok=>requestAnimationFrame(ok))
                  const before=editor.snapshot().revision, old=editor.viewer.picture
                  const start=performance.now()
                  editor.el('button[type=submit]').click()
                  while(editor.busy && performance.now()-start<30000) await frame()
                  const image=editor.viewer.el('img')
                  await image.decode()
                  await frame(); await frame()
                  const elapsed=performance.now()-start
                  if (editor.busy || editor.field('label').matches(':disabled') ||
                      !image.naturalWidth || image.currentSrc===old ||
                      image.currentSrc!==editor.viewer.picture ||
                      editor.snapshot().revision!==before+1 ||
                      editor.snapshot().selected!==(rewire?'edge:8':'build') ||
                      editor.field('label').value!==label ||
                      !editor.result.svg.includes(label) || writes.length) {
                    throw Error('Expected a painted, editable draft with the new label: ' +
                      JSON.stringify({
                        busy: editor.busy,
                        disabled: editor.field('label').matches(':disabled'),
                        width: image.naturalWidth,
                        previousImage: image.currentSrc===old,
                        currentImage: image.currentSrc===editor.viewer.picture,
                        revisionDelta: editor.snapshot().revision-before,
                        selection: editor.snapshot().selected,
                        fieldMatches: editor.field('label').value===label,
                        svgMatches: editor.result.svg.includes(label),
                        writes: writes.length,
                        elapsed
                      }))
                  }
                  return elapsed
                }""",
                [label, rewire],
            )
            if rewire:
                assert page.evaluate("JSON.parse(editor.snapshot().document.source)") == target
            timings.append(round(elapsed, 1))
        timings.sort()
        print(
            engine, "rewire" if rewire else "rename", "to visible preview (ms)",
            dict(runs=runs, p50=timings[math.ceil(runs * 0.50) - 1],
                 p95=timings[math.ceil(runs * 0.95) - 1], maximum=timings[-1]),
            flush=True,
        )
        if page.evaluate("editor.snapshot().dirty"):
            button("Discard").click()
        else:
            # An even number of cable swaps may have restored the exact source.
            page.evaluate("load(host)")
        state("Saved")
        assert page.evaluate("editor.snapshot().document.source") == before
        assert page.evaluate("editor.result.labels.build") == "Build 02"
        if button("Isometric").get_attribute("aria-pressed") != "true":
            button("Isometric").click()
        expect(field("item")).to_be_enabled()
        if field("item").input_value():
            ed.get_by_role("button", name="Clear selection").click()

    capture("start")
    state("Saved")
    expect(field("item")).to_have_value("")
    expect(field("label")).to_be_hidden()
    expect(ed.locator("[data-action=save]")).to_be_hidden()

    # A slow SVG decoder must not unlock the form over the previous image.
    page.evaluate("""() => {
        const image=editor.viewer.el('img')
        image.decode=async () => {
          await new Promise(resolve=>window.finishDecode=resolve)
          delete image.decode
          await image.decode()
        }
    }""")
    button("Plan").click()
    page.wait_for_function("typeof window.finishDecode==='function'", timeout=5000)
    expect(status).to_have_text("Working…")
    expect(field("item")).to_be_disabled()
    expect(ed.locator("[data-action=save]")).to_be_disabled()
    page.evaluate("window.finishDecode()")
    state("Saved")
    expect(field("item")).to_be_enabled()
    button("Isometric").click()
    state("Saved")

    check_painted_edits()
    check_painted_edits(rewire=True)

    def click_cable():
        line = ed.locator('path[data-wire="8"]').first
        point = line.evaluate("""p=>{
          const q=p.getPointAtLength(p.getTotalLength()*.23).matrixTransform(p.getScreenCTM())
          return [q.x,q.y]
        }""")
        page.mouse.click(*point)
        expect(field("item")).to_have_value("edge:8")

    click_cable()
    expect(field("dx")).to_be_hidden()
    expect(ed.locator("button[type=submit]")).to_be_hidden()
    field("label").fill("Temporary")
    field("label").press("Escape")
    expect(field("label")).to_have_value("C17 · A08")
    field("label").press("Escape")
    expect(field("item")).to_have_value("")
    expect(ed.locator(".wire-hit.active")).to_have_count(0)
    expect(field("item").locator("optgroup")).to_have_count(2)
    field("item").select_option("node:build")
    expect(field("from")).to_be_hidden()
    expect(field("dx")).to_be_hidden()
    ed.get_by_text("Position & snapping", exact=True).click()
    expect(field("dx")).to_be_visible()
    ed.get_by_role("button", name="Clear selection").click()
    expect(field("item")).to_have_value("")
    field("item").select_option("edge:8")
    expect(field("from")).to_have_value("sw_a.port-front")
    expect(field("to")).to_have_value("build.port-back")
    field("from").select_option("sw_b.port-right")
    field("to").select_option("build.port-left")
    field("label").fill("C17 · B08")
    expect(status).to_have_text("Not applied")
    expect(ed.locator("[data-action=save]")).to_be_disabled()
    expect(field("item")).to_be_disabled()
    capture("change")
    field("label").press("Enter")
    state("Unsaved draft")
    assert page.evaluate("writes.length") == 0
    draft = page.evaluate("editor.snapshot().document.source")
    assert json.loads(draft) == reference
    capture("draft")
    if out:
        (Path(out) / f"{engine}-after.isotopo.json").write_text(draft)
    button("Undo").click()
    state("Saved")
    assert page.evaluate("editor.snapshot().document.source") == before
    button("Redo").click()
    state("Unsaved draft")
    button("Plan").click()
    state("Unsaved draft")
    expect(button("Plan")).to_have_attribute("aria-pressed", "true")
    expect(field("item")).to_have_value("edge:8")
    # A horizontal SVG path has a zero-height box. Hit its actual stroke.
    ed.get_by_role("button", name="Clear selection").click()
    click_cable()
    assert ed.locator('path.active[data-wire="8"]').first.evaluate(
        "p=>p.getTotalLength()>0"
    )
    capture("plan")
    page.evaluate("window.reject=true")
    button("Save").click()
    expect(alert).to_contain_text("host changed")
    assert page.evaluate("writes.length") == 0
    assert page.evaluate("editor.snapshot().document.source") == draft
    page.evaluate("window.reject=false")
    button("Save").click()
    state("Saved")
    assert page.evaluate("writes") == [draft]
    capture("saved")
    # Check that narrow screens wrap and native input stays available.
    page.set_viewport_size({"width": 340, "height": 880})
    page.emulate_media(color_scheme="dark", reduced_motion="reduce")
    capture("dark")
    assert page.evaluate("document.documentElement.scrollWidth") <= 340
    page.set_viewport_size({"width": 1360, "height": 850})
    source = ("# 工程 · preserve\n" + three.replace(
        "label: API", "label: API   # 入口 · keep {team}"
    )).replace("\n", "\r\n")
    page.evaluate("s=>load(s,'yaml')", source)
    state("Saved")
    field("item").select_option("node:api")
    field("label").fill("Gateway")
    button("Preview change").click()
    state("Unsaved draft")
    assert page.evaluate("editor.snapshot().document.source") == source.replace(
        "label: API", "label: Gateway"
    )
    button("Discard").click()
    state("Saved")
    expect(field("label")).to_have_value("API")
    button("Plan").click()
    state("Saved")
    ed.locator('button[data-z="0"]').click()
    box = ed.locator('polygon[data-id="api"]').first.bounding_box()
    x, y = box["x"] + box["width"] / 2, box["y"] + box["height"] / 2
    page.mouse.move(x, y)
    page.mouse.down()
    page.mouse.move(x + 66, y + 20, steps=6)
    page.mouse.up()
    state("Unsaved draft")
    moved = page.evaluate("editor.result.model.find(n=>n.id==='api')")
    assert moved["x"] != 320 and moved["x"] % 10 == 0 and moved["y"] % 10 == 0, moved[
        "x"
    ]
    button("Discard").click()
    state("Saved")
    assert page.evaluate("editor.snapshot().document.source") == source
    assert page.evaluate("writes.length") == 1
    page.evaluate("s=>load(s,'yaml','reference')", source)
    state("Read only")
    expect(field("label")).to_be_disabled()
    expect(button("Save")).to_be_disabled()
    # Editing one node cannot rewrite embedded logos or opaque host fields.
    logo = (repo / "docs/assets/articles/queue-edit/logo.isotopo.json").read_text()
    logo = logo.replace("{", '{"host_data":{"stamp":90071992547409931234},', 1)
    logo = logo.replace("label: API", "label: API # 保留标志", 1)
    page.evaluate("s=>load(s)", logo)
    state("Saved")
    field("item").select_option("node:api")
    field("label").fill("Gateway")
    button("Preview change").click()
    state("Unsaved draft")
    edited = page.evaluate("editor.snapshot().document.source")
    assert "90071992547409931234" in edited
    assert json.loads(edited)["source"] == json.loads(logo)["source"].replace(
        "label: API", "label: Gateway"
    )
    capture("logo")
    button("Discard").click()
    state("Saved")
    assert page.evaluate("editor.snapshot().document.source") == logo
    assert page.evaluate("writes.length") == 1
    page.evaluate(
        """async source=>{
          const {open}=await import('./index.js')
          window.bufferEdits=[]
          await editor.load({
            document:open(source),documentId:'Office',version:'1',
            async applyToBuffer(ops, projection){
              bufferEdits.push({ops,projection})
              if(bufferEdits.length===1)throw Error('The text changed.')
              const doc=await editor.engine.edit(editor.snapshot().document,ops)
              return {document:doc,version:'2'}
            }
          })
        }""",
        before,
    )
    expect(ed.locator("nav")).to_be_hidden()
    field("item").select_option("edge:8")
    field("from").select_option("sw_b.port-right")
    field("to").select_option("build.port-left")
    field("label").fill("C17 · B08")
    expect(ed.locator(".advice")).to_have_text("After applying, save or undo in your editor.")
    # Keep the primary action above the fold even with a desktop toolbar.
    for width, height in [(460, 620), (390, 755), (600, 640)]:
        page.set_viewport_size({"width": width, "height": height})
        if width == 460:
            capture("pending-host-edit")
        assert button("Apply edit").evaluate(
            "b => b.getBoundingClientRect().bottom <= innerHeight - 60"
        ), (width, height)
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    page.set_viewport_size({"width": 1360, "height": 850})
    button("Apply edit").click()
    expect(alert).to_have_text("The text changed.")
    expect(field("label")).to_have_value("C17 · B08")
    assert page.evaluate("editor.snapshot().document.source") == before
    button("Apply edit").click()
    state("Saved")
    assert page.evaluate(
        "editor.snapshot().version==='2' && !editor.snapshot().canUndo"
    )
    assert page.evaluate("bufferEdits.length===2 && writes.length===1")
    assert json.loads(page.evaluate("editor.snapshot().document.source")) == reference
    # A nested, looping graph must survive save and reopen byte for byte.
    loop = (repo / "docs/assets/gallery/langchain-agent-loop.yaml").read_text()
    loop = loop.replace("label: Model", "label: Model  # 模型 · model", 1)
    page.evaluate("s=>load(window.host=s,'yaml')", loop)
    state("Saved")
    field("item").select_option("node:model")
    field("label").fill("Reasoning model")
    button("Preview change").click()
    state("Unsaved draft")
    expected = loop.replace("label: Model", "label: Reasoning model", 1)
    assert page.evaluate("editor.snapshot().document.source") == expected
    button("Undo").click()
    state("Saved")
    assert page.evaluate("editor.snapshot().document.source") == loop
    button("Redo").click()
    state("Unsaved draft")
    button("Save").click()
    state("Saved")
    assert page.evaluate("writes") == [draft, expected]
    page.evaluate("load(host,'yaml')")
    state("Saved")
    field("item").select_option("node:model")
    expect(field("label")).to_have_value("Reasoning model")
    assert page.evaluate("editor.snapshot().document.source") == expected
    capture("reopened-loop")
    page.evaluate("editor.remove()")
    page.wait_for_function("!document.querySelector('iso-editor')")
    assert not errors, errors
    print(
        engine,
        "C17 exact patch, history, conflict, host save, narrow, labels, drag, discard, read-only, logo and commented LangGraph PASS",
        flush=True,
    )
    page.close()


with (
    ThreadingHTTPServer(("127.0.0.1", 0), partial(Server, directory=assets)) as server,
    sync_playwright() as p,
):
    threading.Thread(target=server.serve_forever, daemon=True).start()
    for name in os.getenv("EDITOR_BROWSERS", "chromium webkit firefox").split():
        browser = getattr(p, name).launch()
        try:
            run(browser, f"http://127.0.0.1:{server.server_port}/", name)
        finally:
            browser.close()
    server.shutdown()
