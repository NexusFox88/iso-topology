"""Exercise the packaged Obsidian reader with a read-only Vault adapter."""
from pathlib import Path
import hashlib
import json
import sys

from playwright.sync_api import sync_playwright

office = Path(sys.argv[1])
plugins = office / ".obsidian/plugins"
reader = plugins / "iso-topology-reader"
files = {f"Network/{p.name}": p.read_text() for p in (office / "Network").glob("*.json")}
project = "Network/office-network.isotopo.json"
digest = hashlib.sha256(files[project].encode()).hexdigest()
preview = f"Network/iso-views-{digest}.json"
views = json.loads(files[preview])
# The same note stays in place during a cable move. Both the prose and
# the screen reader label must stay accurate for either access switch.
schedule = (office / "Cable schedule.md").read_text()
assert "Build 02" in schedule and "C17" in schedule
assert all(label not in schedule for label in ("Access A", "Access B", "A08", "B08"))
content = schedule.split("```isotopo\n")[1].split("```")[0]
assert (reader / "main.js").stat().st_size < 65536
assert not json.loads((reader / "manifest.json").read_text())["isDesktopOnly"]

host = """
({files, project, preview}) => {
  window.activeDocument = document
  const entries = {}, events = {}
  window.put = (name, text) => {
    const bytes = new TextEncoder().encode(text)
    const file = { path:name, stat:{size:bytes.byteLength}, data:bytes.buffer }
    entries[name] = file
    events.modify?.(file)
  }
  for(const [name,text] of Object.entries(files)) put(name,text)
  window.restore = () => put(project,files[project])
  window.stale = () => put(project,files[project]+' ')
  window.deny = false
  window.background = hidden => {
    Object.defineProperty(document,'hidden',{value:hidden,configurable:true})
    document.dispatchEvent(new Event('visibilitychange'))
  }
  class Plugin {
    registerMarkdownCodeBlockProcessor(lang,fn){ this.render=fn }
    registerDomEvent(el,name,fn){ el.addEventListener(name,fn) }
    registerEvent(){}
    register(fn){ this.dispose=fn }
  }
  class MarkdownRenderChild { constructor(el){this.containerEl=el} }
  window.vault = {
    getFileByPath:name => entries[name],
    readBinary:async file=>{
      if (deny) throw Error('access denied')
      if (file.path===preview && window.delay) await new Promise(resolve=>window.resume=resolve)
      return file.data
    },
    on:(name,fn)=>events[name]=fn,
  }
  window.require = name=>{
    if(name!=='obsidian') throw Error('Unavailable on phone: '+name)
    return {Platform:{isMobile:true},Plugin,MarkdownRenderChild}
  }
  window.module = {exports:{}}
}
"""

with sync_playwright() as pw:
    for name in ("chromium", "webkit", "firefox"):
        browser = getattr(pw, name).launch()
        page = browser.new_page(viewport={"width": 360, "height": 760}, has_touch=True)
        page.set_default_timeout(4500)
        errors = []
        page.on("pageerror", lambda exc: errors.append(str(exc)))
        page.set_content('<style>img {max-width:100%}</style><article></article>')
        page.add_style_tag(path=reader / "styles.css")
        page.evaluate(host, dict(files=files, project=project, preview=preview))
        # A synced desktop bundle must leave Node modules untouched on mobile.
        page.add_script_tag(path=plugins / "iso-topology/main.js")
        assert page.evaluate("module.exports===require('obsidian').Plugin")
        page.evaluate("window.module={exports:{}}")
        page.add_script_tag(path=reader / "main.js")
        page.evaluate("""content=>{
          window.reader=new module.exports.default()
          reader.app={vault}
          reader.onload()
          reader.render(content, document.querySelector('article'), {
            sourcePath:'Cable schedule.md', addChild(c){window.child=c;c.onload()}
          })
        }""", content)
        image = page.locator("img")
        image.wait_for()
        assert image.get_attribute("src").split(",")[1] == views["top"]
        page.get_by_text("Show isometric").tap()
        image.evaluate("img=>img.decode()")
        assert image.get_attribute("src").split(",")[1] == views["iso"]
        image.tap(position={"x": 121, "y": 90})
        page.wait_for_function("document.querySelector('.iso-phone-frame').scrollLeft > 0")
        assert page.evaluate("document.documentElement.scrollWidth<=innerWidth")
        page.get_by_text("Fit").tap()
        page.evaluate("background(true)")
        assert image.count() == 0
        page.evaluate("window.deny=true; background(false)")
        page.get_by_text("Check vault access", exact=False).wait_for()
        page.evaluate("window.deny=false")
        page.get_by_role("button", name="Retry").tap()
        image.wait_for()
        page.evaluate("window.delay=true; restore()")
        page.wait_for_function("typeof window.resume==='function'")
        page.evaluate("window.delay=false; stale(); resume()")
        page.get_by_text("No phone views", exact=False).wait_for()
        assert image.count() == 0
        page.evaluate("restore()")
        image.wait_for()
        assert image.get_attribute("src").split(",")[1] == views["iso"]
        page.evaluate("child.onunload(); reader.dispose(); restore()")
        assert not errors and image.count() == 0, errors
        print(name, "phone reader: two views, tap, suspend, denied, late sync and unload OK")
        browser.close()
