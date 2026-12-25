"""Verify exported motion in standalone SVG, image elements and offline HTML."""
import argparse
import json
from pathlib import Path
import platform
import subprocess
from tempfile import TemporaryDirectory

from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[2]
CASES = {
    "gcp": ("gcp-sensors", [1850, 2450, 3400, 4350, 5100, 5400]),
    "aws": ("aws-ingress", [2000, 3800, 6000]),
    "sql": ("langchain-sql-agent", [3440, 3850, 4400, 5420]),
}


def track_packets(page, dest, timeline):
    """Use actual browser transforms and the underlying static line as independent references."""
    if timeline['id'] not in ('ingestion', 'clearance'):
        return
    samples = page.evaluate("""t => {
      const svg=document.documentElement, rows=[];
      const strokes=Array.from(svg.querySelectorAll('path[data-connector]'));
      for (const e of t.events) {
        const edge=strokes.find(p=>p.dataset.from===e.from.split('.')[0] &&
                                   p.dataset.to===e.to.split('.')[0]);
        if (!edge) throw new Error('No stroke for '+e.track);
        const motion=Array.from(svg.querySelectorAll('animateMotion')).find(
          item=>item.getAttribute('path')===edge.getAttribute('d'));
        if (!motion) throw new Error('No packet for '+e.track);
        const length=edge.getTotalLength(), duration=e.arrival_ms-e.start_ms;
        for(let i=0;i<=Math.ceil(duration*30/1000);i++){
          const dt=Math.min(i*1000/30,duration);
          svg.setCurrentTime((e.start_ms+dt)/1000);
          const actual=new DOMPoint(0,0).matrixTransform(motion.parentNode.getScreenCTM());
          const expected=edge.getPointAtLength(length*dt/duration).matrixTransform(edge.getScreenCTM());
          rows.push({track:e.track,ms:e.start_ms+dt,expected:[expected.x,expected.y],
            actual:[actual.x,actual.y],error:Math.hypot(actual.x-expected.x,actual.y-expected.y)});
        }
      }
      return rows;
    }""", timeline)
    (dest / "packet-geometry.json").write_text(json.dumps(samples))
    worst = max(samples, key=lambda r:r["error"])
    print('30 fps motion check',dest.name,len(samples),'samples, max CSS px',worst['error'])
    assert worst['error'] <= 1, worst
    if timeline['id'] == 'clearance':
        effects = {e['track']: e['effect'] for e in timeline['events']}
        assert effects['track-api'] == 'diamond' and timeline['fallbacks']
        if timeline['projection'] == 'iso':
            assert effects['track-client'] == 'cube'
            # A packet can be on the right path yet paint through a foreground part.
            # Hit-test the rendered shape at the packet centre before, during and
            # after occlusion. The three sample times are inside the same step.
            hits = page.evaluate("""() => {
              const svg = document.documentElement;
              const path = svg.querySelector('path[data-from="client"]');
              const item = [...svg.querySelectorAll('animateMotion')].find(
                  e => e.getAttribute('path') === path.getAttribute('d'));
              return [650, 1380, 2210].map(ms => {
                svg.setCurrentTime(ms / 1000);
                const {e, f} = item.parentNode.getScreenCTM();
                const top = document.elementFromPoint(e, f);
                return top.closest('[data-part-id]')?.dataset.partId;
              });
            }""")
            assert hits == [None, 'shield', None], hits


def inspect_reader(page, folder, dest):
    """The HTML readout and magnifier must describe the actual paused frame."""
    case = folder.name.split("-", 1)[1]
    if case not in CASES:
        return
    at, labels = {
        "sql": (4400, ["Draft SQL → Check"]),
        "aws": (2000, ["Readers → Internet GW → Elastic IP A → Proxy A → Internal ELB"]),
        "gcp": (4350, ["Dataflow → Storage", "Dataflow → BigQuery"]),
    }[case]
    for width in (320, 576):
        page.set_viewport_size(dict(width=width, height=800))
        page.evaluate("at => step(at)", at)
        assert page.locator("#route span").all_text_contents() == labels, case
        assert page.evaluate("""() => {
          const transport=[...document.querySelectorAll('nav button,nav select,nav input')];
          return document.documentElement.scrollWidth <= innerWidth &&
            parseFloat(getComputedStyle(document.querySelector('#route')).fontSize) >= 12 &&
            transport.every(el=>el.offsetWidth>=44 && el.offsetHeight>=44);
        }""")
        bounds = page.locator("figure").bounding_box()
        page.screenshot(path=dest / f"read-{width}.png")
        page.locator("#zoom").click()
        assert page.locator("figure").bounding_box() == bounds
        assert page.evaluate("!running && time") == at
        page.screenshot(path=dest / f"detail-{width}.png")
        if case == 'sql':
            for item in ['check','run']:
                if item == 'run':
                    page.locator('#next').click()
                assert page.evaluate("""id => {
                  const window = document.querySelector('figure').getBoundingClientRect();
                  const node = svg.querySelector('[data-part-id="'+id+'"]').getBoundingClientRect();
                  return node.left>=window.left-1 && node.right<=window.right+1 &&
                    node.top>=window.top-1 && node.bottom<=window.bottom+1;
                }""",item), (folder.name, item, width)
        page.keyboard.press('Escape')
        assert page.locator("#zoom").get_attribute("aria-pressed") == "false"
    page.set_viewport_size(dict(width=1120, height=860))


def inspect(browser, folder, at, dest, full):
    page = browser.new_page(viewport=dict(width=1120, height=860))
    errors = []
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.on("request", lambda r: errors.append(r.url) if r.url.startswith(("http:", "https:")) else None)
    page.route("http*/**", lambda req: req.abort())
    page.goto((folder / "player.html").as_uri())
    page.evaluate("pause()")
    for ms in at:
        page.evaluate("ms=>step(ms)", ms)
        actual = page.evaluate("svg.getCurrentTime()*1000")
        assert abs(ms-actual)<1, (ms, actual)
        if full:
            page.screenshot(path=dest / f"player-{ms}.png")
    inspect_reader(page, folder, dest)
    page.evaluate("ms=>step(ms)", at[-1])
    page.locator("#previous").click()
    assert page.evaluate("time") < at[-1]
    page.emulate_media(reduced_motion="reduce")
    page.reload()
    assert page.evaluate("!running && time===0")
    page.locator("#next").click()
    assert page.evaluate("time>0 && !running")
    page.emulate_media(reduced_motion="no-preference")
    page.goto((folder / "diagram.motion.svg").as_uri())
    page.evaluate("document.documentElement.pauseAnimations()")
    frames = []
    for width in ([320,576,1600] if full else [576]):
        page.set_viewport_size(dict(width=width, height=round(width*.8)))
        page.evaluate("""()=>{const el=document.documentElement;
          el.setAttribute('width','100%'); el.setAttribute('height','100%')}""")
        for ms in at:
            page.evaluate("ms=>document.documentElement.setCurrentTime(ms/1000)", ms)
            page.wait_for_timeout(65)
            data = page.screenshot(path=dest / f"{width}-{ms}.png" if full else None)
            if width == 576:
                frames.append(data)
    assert len(set(frames))>1, "no distinct frames"
    track_packets(page, dest, json.loads((folder/"manifest.json").read_bytes())["timeline"])
    for mode in ["reduce","print"]:
        page.emulate_media(media="print" if mode=="print" else "screen",
                           reduced_motion="reduce" if mode=="reduce" else "no-preference")
        page.wait_for_function("""Array.from(document.querySelectorAll('.isotopo-motion'))
            .every(g=>getComputedStyle(g).display==='none')""",timeout=3000)
        page.evaluate("document.documentElement.setCurrentTime(.9)")
        first=page.screenshot()
        page.evaluate("document.documentElement.setCurrentTime(3.25)")
        assert first==page.screenshot(), mode
    page.emulate_media(media="screen",reduced_motion="no-preference")
    page.goto((folder / "pair.html").as_uri())
    page.wait_for_function("Array.from(document.images).every(i=>i.complete&&i.naturalWidth>0)",timeout=4000)
    start=page.screenshot()
    page.wait_for_timeout(720)
    assert start!=page.screenshot(), "image host does not play"
    page.close()
    assert not errors, errors


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("cli",type=Path)
    parser.add_argument("evidence",type=Path)
    parser.add_argument("--engines",nargs="+",default=["chromium","firefox","webkit"])
    opts=parser.parse_args()
    with TemporaryDirectory() as tmp, sync_playwright() as p:
        fixture = Path(__file__).parent / 'fixtures'
        design = Path(tmp)/'clearance'
        subprocess.run([opts.cli, 'design', fixture/'geometry.yaml', design], check=True)
        projects = {
            name: (ROOT/f"docs/assets/field-notes/{diagram}.isotopo.json",
                   ROOT/f"samples/motion/{name}.motion.yaml", at)
            for name, (diagram, at) in CASES.items()
        }
        projects['clearance'] = (design/'project.isotopo.json', fixture/'story.motion.yaml',
                                 [0, 650, 1380, 2210, 2900])
        for engine in opts.engines:
            browser=getattr(p,engine).launch()
            print(platform.platform(),engine,browser.version,flush=True)
            for name,(project,score,at) in projects.items():
                for projection in ("iso","top"):
                    key=projection+"-"+name
                    folder=Path(tmp)/key
                    if not folder.exists():
                        subprocess.run([opts.cli,"motion","export",
                            project,score,folder,"--projection",projection],
                            stdout=subprocess.DEVNULL,check=True)
                        (folder/"pair.html").write_text('<img width="46%" src="diagram.motion.svg">'*2)
                    dest=opts.evidence/engine/key
                    dest.mkdir(parents=True,exist_ok=True)
                    inspect(browser,folder,at,dest,engine=="chromium")
                    proof=json.loads((folder/"manifest.json").read_bytes())
                    print("PASS",key,proof["files"]["diagram.motion.svg"],flush=True)
            browser.close()


if __name__=="__main__":
    main()
