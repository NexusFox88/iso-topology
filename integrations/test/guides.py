"""Exercise both static exports, hydration and client route changes."""
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
import os
from pathlib import Path
import threading

from playwright.sync_api import expect, sync_playwright

build = Path(os.getenv('OUT_DIR', 'dist/field-guide')).resolve() / 'examples'


class Site(SimpleHTTPRequestHandler):
    def translate_path(self, path):
        if path.startswith('/field-guide/'):
            return super().translate_path('/vitepress/.vitepress/dist/' + path[len('/field-guide/'):])
        return super().translate_path('/next/out' + path)

    def log_message(self, *args):
        pass


def test_site(browser, url, js, press):
    page = browser.new_page(java_script_enabled=js, viewport={'width': 1320, 'height': 940})
    errors, requests = [], []
    page.on('request', lambda r: requests.append(r.url))
    page.on('pageerror', lambda e: errors.append(str(e)))
    page.set_default_timeout(15000)
    page.goto(url + ('field-guide/' if press else ''), wait_until='networkidle')
    if press:
        assert page.locator('figure img').evaluate("img=>img.naturalWidth>0")
        page.get_by_text('Inspect the rack view', exact=True).first.click()
        page.locator('iso-diagram > img').wait_for()
        page.wait_for_load_state('networkidle')
    assert page.locator('iso-diagram > img').evaluate("img=>img.complete && img.naturalWidth>0")
    assert not any('.wasm' in u or '.isotopo.json' in u for u in requests)
    if js:
        component = page.locator('iso-diagram')
        component.get_by_text('Explore diagram').click()
        expect(component.locator('[role=status]')).to_contain_text('9 nodes', timeout=30000)
        component.locator('select').select_option('build')
        component.get_by_text('Plan', exact=True).click()
        expect(page.locator('output')).to_have_text('top build' if press else 'Plan · build')
        page.wait_for_function("document.querySelector('iso-diagram').view==='top'")
        assert page.evaluate("""()=>{
          const v=document.querySelector('iso-diagram')
          const box=v.shadowRoot.querySelector('main').getBoundingClientRect()
          return ['build','sw_b'].every(id=>[...v.shadowRoot.querySelectorAll('polygon')].some(p=>{
            const b=p.getBoundingClientRect()
            return p.dataset.id===id && b.left>=box.left && b.right<=box.right && b.top>=box.top && b.bottom<=box.bottom
          }))
        }""")
        if press:
            page.get_by_text('Back to the wiring plan', exact=True).first.click()
            page.locator('figure img').wait_for()
        else:
            for _ in range(20):
                page.get_by_text('Close diagram', exact=True).click()
                page.get_by_text('Open diagram', exact=True).click()
        page.wait_for_timeout(500)
        assert not page.workers
        assert len([u for u in requests if '.wasm' in u]) == 1
    assert not errors, errors
    assert all(u.startswith((url, 'blob:', 'data:')) for u in requests)
    page.close()


if __name__ == '__main__':
    with ThreadingHTTPServer(('127.0.0.1', 0), partial(Site, directory=build)) as server, sync_playwright() as p:
        threading.Thread(target=server.serve_forever, daemon=True).start()
        browser = p.chromium.launch()
        for press in (False, True):
            for js in (False, True):
                test_site(browser, f'http://127.0.0.1:{server.server_port}/', js, press)
                print('VitePress' if press else 'Next.js', 'JS' if js else 'no JS', 'OK', flush=True)
        browser.close()
        server.shutdown()
