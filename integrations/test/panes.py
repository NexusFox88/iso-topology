"""Run the real task panes against controlled host responses, without third-party traffic."""

import base64
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

folder = Path("integrations/attachments/panes")
png = Path("docs/assets/office-network/office-network.png").read_bytes()
file = {"name": "diagram-abcdef123456-isometric.png", "mimeType": "image/png", "buffer": png}
origin = "https://pane.invalid/"
scripts = {
    "board": """
      window.miro = {board:{
        getSelection: async () => [],
        createImage: async () => {
          window.writes++
          await new Promise(resolve => { window.finishInsert = resolve })
          return {setMetadata: async () => {}}
        }
      }}
    """,
    "slides": """
      window.Office = {
        context:{document:{mode:1},requirements:{isSetSupported: () => true}},
        DocumentMode:{ReadOnly:0}, HostType:{PowerPoint:'PowerPoint'},
        onReady: () => new Promise(resolve => {
          window.connect = () => resolve({host:'PowerPoint'})
        })
      }
      window.PowerPoint = {run: async () => { window.writes++; throw Error('No permission.') }}
    """,
}


def exercise(page, host):
    page.set_default_timeout(5000)
    blocked = True
    requests = []

    def serve(route):
        url = route.request.url
        if url in ("https://appsforoffice.microsoft.com/lib/1/hosted/office.js",
                   "https://miro.com/app/static/sdk/v2/miro.js"):
            if blocked:
                return route.abort()
            return route.fulfill(body="window.writes=0;" + scripts[host],
                                 content_type="application/javascript")
        name = url.removeprefix(origin)
        if name not in ("slides.html", "board.html", "picker.mjs", "hosts.mjs", "picker.css"):
            requests.append(url)
            return route.abort()
        mime = "application/javascript" if name.endswith(".mjs") else (
            "text/css" if name.endswith(".css") else "text/html")
        route.fulfill(path=folder / name, content_type=mime)

    page.route("**/*", serve)
    page.goto(origin + host + ".html")
    chooser = page.locator("input")
    status = page.get_by_role("status")
    save = page.get_by_role("link", name="Download PNG", exact=False)
    insert = page.get_by_role("button", name="Insert a copy")
    refresh = page.get_by_role("button", name="Refresh selected")
    expect(status).to_contain_text("Open this pane")
    chooser.set_input_files(file)
    expect(save).to_be_visible()
    assert base64.b64decode(save.get_attribute("href").split(",")[1]) == png
    assert page.locator("div button:enabled").count() == 0
    page.get_by_role("button", name="Actual size").click()
    assert page.locator("section").evaluate("el=>el.scrollWidth>el.clientWidth && el.scrollLeft>0")
    assert page.evaluate("document.documentElement.scrollWidth<=innerWidth")
    page.keyboard.press("Escape")
    expect(page.get_by_role("button", name="Actual size")).to_be_focused()
    chooser.set_input_files({**file, "buffer": b"not an image"})
    expect(page.get_by_role("alert")).to_contain_text("PNG")
    expect(save).to_be_hidden()
    assert not page.locator("a").get_attribute("href")

    blocked = False
    page.reload()
    chooser.set_input_files(file)
    expect(save).to_be_visible()
    if host == "slides":
        # Late startup never replays an earlier click on a different selection.
        expect(status).to_contain_text("still preview", timeout=8000)
        assert page.locator("div button:enabled").count() == 0
        page.evaluate("connect()")
    expect(insert).to_be_enabled()
    assert page.evaluate("writes") == 0
    expected = "No permission" if host == "slides" else "Inserted a copy"
    insert.click()
    if host == "board":
        expect(insert).to_be_disabled()
        expect(refresh).to_be_disabled()
        expect(chooser).to_be_disabled()
        expect(save).to_be_visible()
        page.evaluate("finishInsert()")
    expect(status).to_contain_text(expected)
    assert page.evaluate("writes") == 1
    if host == "slides":
        page.evaluate("Office.context.document.mode=0")
    refresh.click()
    expect(status).to_contain_text("read-only" if host == "slides" else "Select one")
    assert page.evaluate("writes") == 1
    expect(save).to_be_visible()
    assert not requests, requests
    assert page.evaluate("document.documentElement.scrollWidth<=innerWidth")


with sync_playwright() as pw:
    for engine in (pw.chromium, pw.webkit, pw.firefox):
        browser = engine.launch()
        for host in scripts:
            page = browser.new_page(viewport={"width": 280, "height": 690})
            exercise(page, host)
            page.close()
            print(engine.name, host, "passed", flush=True)
        browser.close()
