"""Run against a locally built CLI. No production files or browser profile in use."""
import json
from zipfile import ZipFile
import os
from pathlib import Path
import socket
import subprocess
import sys
from tempfile import TemporaryDirectory
from time import sleep
from urllib.request import urlopen

from playwright.sync_api import expect, sync_playwright

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "tools/diagram_review"))
from verify_replay import cases


def run(browser, cli, case, inputs):
    with TemporaryDirectory() as tmp:
        a, b, policy = inputs
        files = [Path(tmp) / file for file in ("original.isotopo.json", "edit.isotopo.json", "expected.json")]
        for file, data in zip(files, inputs):
            file.write_text(json.dumps(data))
        originals = [file.read_bytes() for file in files]
        with socket.socket() as s:
            s.bind(("127.0.0.1", 0))
            port = s.getsockname()[1]
        server = subprocess.Popen([cli, "serve", files[1]], env=dict(os.environ, ISOTOPO_PORT=str(port)),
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
            page = browser.new_page(viewport={"width": 1360, "height": 860},
                                    color_scheme="dark" if case == "replica-wrong" else "light")
            page.on("pageerror", lambda e: errors.append(str(e)))
            page.on("request", lambda r: writes.append(r.url) if "/api/save" in r.url else None)
            if case == "replica-wrong":
                page.add_init_script("localStorage.setItem('isotopo-uilang','zh')")
            page.goto(url)
            page.click("#file-menu summary")
            page.click("#compare-project")
            page.set_input_files("#review-rule", files[2])
            page.set_input_files("#review-before", files[0])
            selected = page.locator('.review-changes [aria-pressed=true] code')
            expect(selected).to_be_visible(timeout=12000)
            target = {"store-wrong":"lane1", "replica-wrong":"orders", "sql":"check"}[case]
            assert target in selected.inner_text()
            def shot(stage):
                page.wait_for_function("document.querySelector('.review-picture img').naturalWidth > 0")
                caption = page.locator(".review-sheet p").inner_text()
                assert "No unique match" not in caption and "没有唯一" not in caption, caption
                assert not errors and not writes, (errors,writes)
                if dest := os.environ.get("HANDOFF_EVIDENCE"):
                    page.screenshot(path=str(Path(dest) / f"{case}-review-{stage}.png"))
            shot("iso")
            if case=="store-wrong":
                with page.expect_download() as got:
                    page.get_by_role("button", name="Download change replay").click()
                with ZipFile(got.value.path()) as z:
                    assert json.loads(z.read("review.json"))["status"]=="violation"
                    assert b"Till 1" in z.read("steps.txt") and b"Till 2" in z.read("steps.txt")
                    assert json.loads(z.read("before.isotopo.json"))==a
                    assert json.loads(z.read("project.isotopo.json"))["source"]==b["source"]
            for selector in [".review-actions button:nth-child(3)",".review-actions button:nth-child(4)"]:
                page.focus(selector)
                page.keyboard.press("Enter")
                assert target in selected.inner_text()
            shot("top")
            # A slow previous comparison must never replace a newer answer.
            page.evaluate("""() => {
              const send=window.fetch;
              window.fetch=async (...args)=>{
                const result=await send(...args);
                if(args[0]==='/api/review'&&!window.delayed){
                  window.delayed=true;
                  await new Promise(done=>window.release=done);
                }
                return result;
              };
            }""")
            page.set_input_files("#review-before", files[1])
            page.wait_for_function("window.delayed")
            page.set_input_files("#review-before", files[0])
            expect(selected).to_contain_text(target)
            page.evaluate("window.release()")
            page.wait_for_timeout(200)
            expect(selected).to_contain_text(target)
            page.evaluate("document.getElementById('src').dispatchEvent(new Event('input'))")
            expect(page.locator(".review-changes button")).to_have_count(0)
            page.keyboard.press("Escape")
            expect(page.locator("#revision-review")).to_have_count(0)
            page.close()
            assert not errors and not writes, (errors, writes)
        finally:
            server.terminate()
            server.wait(timeout=5)
        assert originals == [file.read_bytes() for file in files]
        print(case, "passed", flush=True)


if __name__ == "__main__":
    with sync_playwright() as pw:
        browser = pw.chromium.launch()
        for case, before, after, rule, code in cases():
            if case in {"store-wrong", "replica-wrong", "sql"}:
                run(browser, sys.argv[1], case, (before,after,rule))
        browser.close()
