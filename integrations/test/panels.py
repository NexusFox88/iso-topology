"""Test the packaged editing components inside the two production builds."""

import os
import threading
from functools import partial
from http.server import ThreadingHTTPServer
from pathlib import Path

from guides import Site, build
from playwright.sync_api import expect, sync_playwright


def exercise(browser, url, framework):
    page = browser.new_page(viewport={"width": 1360, "height": 980})
    page.set_default_timeout(14000)
    errors, requests = [], []
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.on("request", lambda r: requests.append(r.url))
    page.goto(
        url + ("field-guide/" if framework == "vue" else "") + "review.html",
        wait_until="networkidle",
    )
    nav = page.locator('nav[aria-label="Review tools"]')

    def choose(name):
        return nav.get_by_text(name, exact=True)

    def shot(name):
        if folder := os.getenv("PANEL_EVIDENCE"):
            page.screenshot(
                path=Path(folder) / (framework + "-" + name + ".png"), full_page=True
            )

    try:
        assert not any(".wasm" in u for u in requests)
        choose("Compare").click()
        expect(page.locator("iso-diff li button")).to_have_count(2, timeout=30000)
        shot("compare")
        choose("Edit").click()
        editor = page.locator("iso-editor")
        output = page.locator("main > output")
        label = editor.locator("[name=label]")

        def select():
            editor.locator("[name=item]").select_option("node:build")

        select()
        label.fill("Runner 02")
        expect(choose("Compare")).to_be_disabled()
        label.press("Enter")
        expect(choose("Before")).to_be_disabled()
        box = nav.get_by_role("checkbox")
        box.check()
        save = editor.locator("[data-action=save]")
        save.click()
        expect(output).to_contain_text("host changed")
        expect(label).to_have_value("Runner 02")
        assert editor.evaluate("el=>el.snapshot().dirty")
        shot("conflict")
        box.uncheck()
        save.click()
        expect(output).to_have_text("Revision 2")
        assert not editor.evaluate("el=>el.snapshot().dirty")
        choose("Before").click()
        expect(label).to_be_disabled()
        page.wait_for_function(
            "document.querySelector('iso-editor')?.snapshot()?.documentId==='Baseline'"
        )
        choose("Edit").click()
        expect(label).to_be_enabled()
        select()
        expect(label).to_have_value("Runner 02")
        expect(editor.locator("[data-action=undo]")).to_be_disabled()
        shot("saved")
        choose("Compare").click()
        expect(page.locator("iso-diff li button")).to_have_count(3, timeout=20000)
        assert not errors, errors
        assert all(u.startswith((url, "data:", "blob:")) for u in requests)
        print(
            framework,
            "compare, edit, conflict, retry, read-only, remount OK",
            flush=True,
        )
    except Exception:
        shot("failure")
        print(errors, page.locator("main").last.inner_text()[:500], flush=True)
        raise
    finally:
        page.close()


if __name__ == "__main__":
    with (
        ThreadingHTTPServer(("127.0.0.1", 0), partial(Site, directory=build)) as server,
        sync_playwright() as p,
    ):
        threading.Thread(target=server.serve_forever, daemon=True).start()
        browser = p.chromium.launch()
        for framework in os.getenv("FRAMEWORK", "vue react").split():
            exercise(browser, f"http://127.0.0.1:{server.server_port}/", framework)
        browser.close()
        server.shutdown()
