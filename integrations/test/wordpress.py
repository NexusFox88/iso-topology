"""Check the packaged editor renderer and static block without a running CMS."""

import base64
import sys
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from threading import Thread

from playwright.sync_api import sync_playwright

folder = Path(sys.argv[1])
project = Path("docs/assets/office-network/office-network.isotopo.json").read_text()
with ThreadingHTTPServer(
    ("127.0.0.1", 0), partial(SimpleHTTPRequestHandler, directory=folder)
) as server, sync_playwright() as pw:
    Thread(target=server.serve_forever, daemon=True).start()
    origin = f"http://127.0.0.1:{server.server_port}/"
    browser = pw.chromium.launch()
    page = browser.new_page()
    requests = []
    page.on("request", lambda req: requests.append((req.method, req.url)))
    page.route(
        "**/*",
        lambda r: r.continue_()
        if r.request.url.startswith((origin, "blob:"))
        else r.abort(),
    )
    page.goto(origin)
    page.evaluate("""() => {
      window.wp = {
        components: {},
        blocks: {registerBlockType(name, block) {window.diagram = block}},
        element: {
          createElement(tag, props, ...children) {
            const node = document.createElement(tag)
            for (const [key, value] of Object.entries(props || {})) {
              if (key === 'style') Object.assign(node.style, value)
              else node.setAttribute(key, value)
            }
            node.append(...children.filter(Boolean))
            return node
          }
        },
        blockEditor: {useBlockProps: {save: () => ({})}}
      }
    }""")
    page.add_script_tag(url=origin + "editor.js")
    assert not any(url.endswith("renderer.js") for _, url in requests)
    assert page.evaluate("diagram.name") == "iso-topology/diagram"
    assert page.evaluate("diagram.save({attributes:{}})") is None
    images = page.evaluate("""async source => {
      const { picture } = await import('./renderer.js')
      const file = new File([source], 'private.isotopo.json')
      const output = []
      for (const view of ['iso','top']) {
        const image = await picture(file,view,new AbortController().signal)
        const reader = new FileReader()
        const url = await new Promise(resolve => {
          reader.onload = () => resolve(reader.result)
          reader.readAsDataURL(image)
        })
        output.push(url)
      }
      return output
    }""", project)
    assert images[0] != images[1]
    for url in images:
        payload = base64.b64decode(url.split(",")[1])
        assert payload.startswith(b"\x89PNG") and b"private.isotopo.json" not in payload
    assert all(
        method == "GET" and url.startswith((origin, "blob:"))
        for method, url in requests
    )
    for link in ("", "https://example.org/file.isotopo.json"):
        markup = page.evaluate("""([url,project]) => diagram.save({
          attributes:{url,alt:'Build 02',project}
        }).outerHTML""", [images[0], link])
        assert "private.isotopo.json" not in markup
        assert ("Download project" in markup) == bool(link)
        static = browser.new_page(java_script_enabled=False)
        static.set_content(markup)
        for width in (320, 390, 1100):
            static.set_viewport_size({"width": width, "height": 800})
            assert static.locator("figure img").evaluate(
                """i => i.naturalWidth > 500 && i.width > 0 &&
                    i.width <= i.closest('figure').clientWidth &&
                    i.parentElement.href === i.src"""
            )
        static.close()
    browser.close()
    server.shutdown()
print("Both views rasterized locally. Static markup fits at 320, 390 and 1100 px.")
