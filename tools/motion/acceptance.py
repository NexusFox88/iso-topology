"""Exercise the actual downloads, including scenario replay and spatial selection."""
import argparse
import io
from PIL import Image, ImageChops
from hashlib import sha256
import json
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory
from zipfile import ZipFile

from playwright.sync_api import sync_playwright
from pack import ASSETS, DEMO, DEST


def locator(browser, cli, dest, project, move):
    folder = dest / project
    subprocess.run([cli, "bundle", ASSETS / f"solutions/{project}.isotopo.json",
                    folder, "--from", "edge", "--to", "lane2"], check=True)
    assert (folder / "turn.svg").is_file() == move
    page = browser.new_page(viewport={"width": 920, "height": 700})
    errors = []
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.goto((folder / "views.html").as_uri())
    page.locator("figure > svg").wait_for(timeout=4500)
    page.locator('[data-part-id="lane2"]').first.click()
    assert page.locator("select").input_value() == "lane2"
    page.keyboard.press("ArrowRight")
    page.wait_for_timeout(1120)
    assert abs(page.evaluate("svg.getCurrentTime()")-.98)<.001
    assert page.evaluate("""!!document.querySelector('.isotopo-snapshot:last-child [data-part-id="lane2"][data-picked] [data-tracker]')""")
    page.screenshot(path=folder / "end.png")
    page.keyboard.press("ArrowLeft")
    page.wait_for_timeout(1120)
    assert page.evaluate("svg.getCurrentTime()") == 0
    assert not errors, errors
    if move:
        for at in [0, .24, .48, .72, .96]:
            page.evaluate("t=>svg.setCurrentTime(t)", at)
            page.wait_for_timeout(100)
            page.screenshot(path=folder / f"quarter-{at}.png")
    page.close()


def inspect(browser, name, folder, dest):
    page = browser.new_page(viewport={"width":1120,"height":860}, reduced_motion="reduce", has_touch=True)
    errors = []
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.on("request", lambda r: errors.append(r.url) if r.url.startswith(("http:", "https:")) else None)
    page.route("http*/**", lambda req: req.abort())
    spec = json.loads((folder / "manifest.json").read_bytes())
    for f, digest in spec['files'].items():
        assert sha256((folder / f).read_bytes()).hexdigest() == digest
    page.goto((folder / "player.html").as_uri())
    assert page.evaluate("!running&&time===0")
    if name == "sql":
        page.locator("nav select").select_option("2")
        page.locator("#chapters button").nth(1).click()
        page.wait_for_timeout(1400)
        assert page.evaluate("!running&&time===4849")
    if name == "webhook":
        page.locator("#scene").select_option("exhausted")
        page.evaluate("step(4650)")
        assert "failed" in page.locator("#caption").inner_text()
        page.locator("#scene").select_option("recovered")
        page.evaluate("step(4650)")
        assert "succeeded" in page.locator("#caption").inner_text()
    at = [int(t) for t in DEMO[name][1].split(',') if t] or [e['start_ms']+100 for e in spec['timeline']['events']]
    if name in ("store","store-wrong"):
        at = [500,1300,1600,2950,3500]
    if name == "layers":
        at = sorted(set(at+[1450,2900,4350,5800]))
    if name == "kubernetes":
        at = [100,550,*at,8800]
    if name == "store-wrong":
        assert json.loads((folder / "review.json").read_bytes())["status"] == "violation"
        assert "Till 1" in page.locator("p").first.inner_text()
    page.emulate_media(reduced_motion="no-preference")
    geometry={}
    def capture(ms):
        page.evaluate("ms=>step(ms)",ms)
        page.wait_for_timeout(90)
        assert abs(page.evaluate("svg.getCurrentTime()")*1000-ms)<1
        signature=page.evaluate("""() => Array.from(svg.querySelectorAll('animateMotion,[data-part-id],path[data-connector],.isotopo-motion,.isotopo-reveal'),el=>{
          const g=el.localName==='animateMotion'?el.parentNode:el;
          const r=g.getBoundingClientRect();
          return [r.x,r.y,r.width,r.height,Number(getComputedStyle(g).opacity)].map(x=>Math.round(x*1000))
        })""")
        if ms in geometry:
            assert geometry[ms]==signature,(name,ms,'geometry or opacity changed during seek')
        geometry[ms]=signature
        return page.locator("figure").screenshot()
    shots = {}
    for ms in at:
        shots[ms] = capture(ms)
        (dest / f"{name}-{ms}.png").write_bytes(shots[ms])
    assert len(set(shots.values()))>1, name
    first, again = [Image.open(io.BytesIO(raw)).convert('RGB') for raw in (shots[at[0]], capture(at[0]))]
    assert first.size==again.size
    delta=ImageChops.difference(first,again)
    # Browsers can re-antialias the edges of a paused SVG after seeking.
    # Record that separately. Reject any sharp or widespread paint change.
    extrema=max(v[1] for v in delta.getextrema())
    changed=delta.convert("L").histogram()
    if extrema:
        print("scrub",name,"max",extrema,"pixels",sum(changed[1:]),flush=True)
    assert sum(i*n for i,n in enumerate(changed)) / (first.width*first.height) < .05, name
    assert sum(changed[64:])==0, name
    if name == "layers":
        assert shots[0]==shots[5300]
    if name == 'sql':
        # Focus outlines must contrast with the paper even on inverted buttons.
        for scheme in ('dark', 'light'):
            page.emulate_media(color_scheme=scheme)
            page.locator('#previous').focus()
            # macOS WebKit uses Option-Tab to include buttons in focus traversal.
            option = sys.platform == 'darwin' and browser.browser_type.name == 'webkit'
            page.keyboard.press('Alt+Shift+Tab' if option else 'Shift+Tab')
            assert page.evaluate("""() => {
              const toggle = document.querySelector('#toggle')
              const css = getComputedStyle(toggle)
              return toggle.matches(':focus-visible') && css.outlineStyle !== 'none'
                && css.outlineColor === getComputedStyle(document.body).color
            }"""), scheme
            for width in (320, 390, 456, 576, 1360):
                page.set_viewport_size(dict(width=width, height=860))
                small = page.evaluate("""() => [...document.querySelectorAll('button,input,select,summary')]
                  .filter(el => el.offsetWidth && (el.offsetWidth < 44 || el.offsetHeight < 44))
                  .map(el => [el.id || el.tagName, el.offsetWidth, el.offsetHeight])""")
                assert not small, (scheme, width, small)
                assert page.evaluate("document.documentElement.scrollWidth<=innerWidth")
                if width == 576:
                    page.screenshot(path=dest / f"controls-{scheme}.png")
        page.locator('#zoom').click()
        page.emulate_media(media='print')
        assert page.evaluate("svg.getBoundingClientRect().width <= innerWidth")
        page.emulate_media(media='screen')
        page.locator('#zoom').click()
    page.set_viewport_size(dict(width=320,height=710))
    assert page.evaluate("document.documentElement.scrollWidth<=320"), name
    page.screenshot(path=dest / (name+'-phone.png'))
    if name in ("store", "store-wrong", "sql"):
        if name == "sql":
            page.evaluate("step(4400)")
            # Tap a different part. The tap must take precedence over Check.
            page.locator('figure [data-part-id="list"]').first.tap()
            target = "list"
        else:
            page.evaluate("step(3500)")
            page.locator('#zoom').tap()
            target = "lane1" if name == "store-wrong" else "lane2"
        assert page.evaluate("""id => {
            const bounds = document.querySelector("figure").getBoundingClientRect();
            return Array.from(svg.querySelectorAll("[data-part-id]")).some(part => {
              const frame = part.closest('.isotopo-first,.isotopo-snapshot');
              if(frame && getComputedStyle(frame).display === 'none') return false;
              const rect = part.getBoundingClientRect();
              return part.dataset.partId === id && rect.width && rect.left >= bounds.left-1 &&
                rect.right <= bounds.right+1 && rect.top >= bounds.top-1 && rect.bottom <= bounds.bottom+1;
            });
        }""", target), (name, target)
        page.screenshot(path=dest / (name+"-touch.png"))
        page.keyboard.press("Escape")
        assert page.locator("#zoom").get_attribute("aria-pressed") == "false"
    assert not errors, errors
    page.close()


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("cli",type=Path)
    p.add_argument("output",type=Path)
    p.add_argument("--engines",nargs="+",default=["chromium","webkit","firefox"])
    p.add_argument("--cases",nargs="+",default=list(DEMO))
    opts=p.parse_args()
    with TemporaryDirectory() as tmp, sync_playwright() as pw:
        for name in opts.cases:
            with ZipFile(DEST / (name+".zip")) as zipfile:
                zipfile.extractall(Path(tmp)/name)
        for engine in opts.engines:
            dest=opts.output.resolve()/engine
            dest.mkdir(parents=True,exist_ok=True)
            browser=getattr(pw,engine).launch()
            print(engine,browser.version,flush=True)
            for project in ["store-current","store-pilot"]:
                locator(browser,opts.cli,dest,project,True)
                print("PASS",project,flush=True)
            for name in opts.cases:
                inspect(browser,name,Path(tmp)/name,dest)
                print("PASS",name,flush=True)
            browser.close()


if __name__=="__main__":
    main()
