"""Exercise the local two-view download without writing the source project."""
from hashlib import sha256
from io import BytesIO
import json
import os
from pathlib import Path
import socket
import subprocess
import sys
from tempfile import TemporaryDirectory
from time import sleep
from urllib.request import urlopen
from zipfile import ZipFile

from playwright.sync_api import expect, sync_playwright


ROOT = Path(__file__).resolve().parents[2]
OUT = os.environ.get('HANDOFF_EVIDENCE')
CASES = {
    "shop": ("solutions/store-pilot", "edge", "lane2", [1, 4]),
    "returns": ("field-notes/langchain-multi-agent", "user", "rules", [0, 2, 4]),
    "reports": ("read-routing/replica", "reports", "replica", [2]),
}


def run(browser, cli, case, width, theme, target):
    with TemporaryDirectory() as tmp:
        stem, start, end, route = CASES[case]
        src = Path(tmp) / "architecture.isotopo.json"
        raw = (ROOT / "docs/assets" / (stem + ".isotopo.json")).read_bytes()
        src.write_bytes(raw)
        with socket.socket() as s:
            s.bind(("127.0.0.1", 0))
            port = s.getsockname()[1]
        server = subprocess.Popen([cli, "serve", src], env=dict(os.environ, ISOTOPO_PORT=str(port)),
                                  stdout=subprocess.DEVNULL)
        try:
            url = f"http://localhost:{port}"
            for _ in range(100):
                try:
                    with urlopen(url + "/api/ping", timeout=1):
                        break
                except OSError:
                    sleep(.1)
            errors, writes = [], []
            page = browser.new_page(viewport={"width": 1360, "height": 864}, color_scheme=theme)
            page.on("pageerror", lambda e: errors.append(str(e)))
            page.on("request", lambda r: writes.append(r.url) if "/api/save" in r.url or not r.url.startswith((url, "blob:", "data:")) else None)
            page.goto(url)
            page.wait_for_function("serverOK && designIsCurrent()")
            page.locator('#export-menu summary').click()
            page.locator('#bundleexport').click()
            dialog = page.locator('#bundle-preview')
            save = dialog.locator('.bundle-download')
            expect(save).to_be_enabled()
            status = dialog.get_by_role('status')
            page.set_viewport_size({"width": width, "height": 864})
            dialog.locator('#route-choice').select_option('auto')
            first, last = dialog.locator('.route-endpoints select').all()
            first.select_option(end)
            last.select_option(start)
            expect(save).to_be_disabled()
            expect(status).to_contain_text("No path")
            first.select_option(start)
            last.select_option(end)
            expect(save).to_be_enabled()
            expect(status).to_contain_text("→")
            note = dialog.locator('#bundle-note')
            note.fill("Check the marked path.")
            expect(save).to_be_disabled()
            expect(save).to_be_enabled()
            for view, text in (("iso", "Isometric"), ("top", "Top view")):
                dialog.get_by_role("button", name=text, exact=True).click()
                page.wait_for_function("document.querySelector('#bundle-preview img').naturalWidth>0")
                assert dialog.evaluate('d=>d.scrollWidth<=d.clientWidth+1')
                if OUT:
                    dialog.evaluate('d=>d.scrollTop=0')
                    page.screenshot(path=target / f'{case}-{width}-{theme}-{view}.png')
            dialog.get_by_role("button", name="Zoom in").click()
            dialog.get_by_role("button", name="Fit").click()
            dialog.locator('#route-choice').select_option('manual')
            for index in route:
                dialog.locator('.route-manual select').select_option(str(index))
            expect(save).to_be_enabled()
            with page.expect_download() as got:
                save.click()
            archive = got.value.path().read_bytes()
            if OUT:
                (target / (case + '.zip')).write_bytes(archive)
            with ZipFile(BytesIO(archive)) as z:
                m = json.loads(z.read('manifest.json'))
                assert m['highlight'] == route
                assert len(z.namelist()) == 7 + int('turn.svg' in z.namelist()) + int('views.html' in z.namelist())
                if case=='shop':
                    assert 'turn.svg' in z.namelist() and 'views.html' in z.namelist()
                assert m['note'] == note.input_value()
                for name, digest in m['sha256'].items():
                    assert sha256(z.read(name)).hexdigest() == digest
                assert json.loads(z.read("project.isotopo.json"))['source'] == json.loads(raw)['source']
                assert 'Check the marked path.' in z.read('README.txt').decode()
                assert page.evaluate("async () => (await (await fetch(document.querySelector('#bundle-preview img').src)).text())") == z.read('top-focus.svg').decode()
            if case=='shop':
                dialog.get_by_role("button", name="Follow object").click()
                viewer=page.frame_locator('#bundle-preview iframe')
                viewer.locator('select').select_option('lane2')
                sizes = viewer.locator('button,select').evaluate_all(
                    'els=>els.map(e=>[e.offsetWidth,e.offsetHeight])')
                assert len(sizes) == 3 and all(min(size) >= 44 for size in sizes), sizes
                viewer.locator('button').last.click()
                page.wait_for_timeout(1150)
                expect(viewer.locator('[data-picked]:visible')).to_have_count(1)
                expect(viewer.locator('[data-picked]:visible')).to_have_attribute("data-part-id","lane2")
                dialog.get_by_role("button", name="Top view",exact=True).click()
            if case == "reports" and width == 1360:
                dialog.get_by_text("Add audience views", exact=True).click()
                dialog.locator('.view-parts input[value="reports"]').uncheck()
                dialog.get_by_role("button", name="Add view", exact=True).click()
                expect(dialog.locator("#audience-view")).to_have_value("audience-1")
                expect(save).to_be_enabled()
                with page.expect_download() as named:
                    save.click()
                with ZipFile(named.value.path()) as z:
                    manifest = json.loads(z.read("manifest.json"))
                    assert "reports" not in manifest["audiences"]["audience-1"]["nodes"]
                    assert "reports" in manifest["views"]["top"]["nodes"]
                    assert page.evaluate("async () => (await (await fetch(document.querySelector('#bundle-preview img').src)).text())") == z.read("view-audience-1.svg").decode()
                dialog.get_by_text("Edit or paste views.yaml", exact=True).click()
                dialog.locator("#audience-spec").fill("version: 2")
                expect(save).to_be_disabled()
                expect(status).to_contain_text("version 1")
            page.keyboard.press('Escape')
            expect(dialog).to_have_count(0)
            assert not errors and not writes and src.read_bytes() == raw, (errors, writes)
            page.close()
            print('PASS', case, width, theme, flush=True)
        finally:
            server.terminate()
            server.wait(timeout=10)


if __name__ == "__main__":
    target = Path(OUT or '.')
    if OUT:
        target.mkdir(parents=True, exist_ok=True)
    with sync_playwright() as p:
        b = p.chromium.launch()
        for case in CASES:
            for size, theme in [(1360, 'light'), (576, 'dark'), (320, 'light')]:
                run(b, sys.argv[1], case, size, theme, target)
        b.close()
