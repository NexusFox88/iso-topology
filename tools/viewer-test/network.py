"""Exercise a cable move in Studio, then replay it without a running server."""
from pathlib import Path
import os
import socket
import subprocess
import sys
from tempfile import TemporaryDirectory
from time import sleep
from urllib.request import urlopen

from playwright.sync_api import expect, sync_playwright

ROOT = Path(__file__).resolve().parents[2]


def run(page, cli, work):
    src = ROOT / "network/testdata/office.yaml"
    out = work / "handoff"
    subprocess.run([cli, "network", "render", src, out, "--failure", "device:access_a",
                    "--move", "C17", "access_a:A08", "access_b:B08"], check=True)
    page.goto((out / "index.html").as_uri())
    page.locator("#next").click()
    expect(page.locator("#stage")).to_have_text("Unplugged")
    expect(page.locator("#impact")).to_contain_text("Path lost")
    page.locator("#next").click()
    expect(page.locator("#impact")).not_to_contain_text("Path lost")
    page.set_viewport_size({"width": 390, "height": 844})
    for view in ("iso", "plan", "elevation"):
        page.select_option("#view", view)
        page.wait_for_function("document.querySelector('img').naturalWidth>0")
        assert page.evaluate("document.body.scrollWidth") == 390
    page.set_viewport_size({"width": 1366, "height": 768})
    current = out / "current.network.yaml"
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    proc = subprocess.Popen([cli, "studio", current], env=dict(os.environ, ISOTOPO_PORT=str(port)))
    try:
        url = f"http://localhost:{port}"
        for _ in range(100):
            try:
                with urlopen(url, timeout=1):
                    break
            except OSError:
                sleep(.1)
        page.goto(url)
        page.select_option("#cable", "C03")
        expect(page.locator("#hops")).to_contain_text("patch_a:R01")
        page.get_by_role("button", name="C05").click()
        expect(page.locator("#title")).to_have_text("Trace C05")
        page.select_option("#cable", "C17")
        expect(page.locator("#title")).to_have_text("Trace C17")
        page.select_option("#failure", "device:access_a")
        expect(page.locator("#impact")).to_contain_text("Path lost")
        page.click("#change summary")
        page.select_option("#to", "access_b:B08")
        page.click("#proposal")
        expect(page.locator("#title")).to_have_text("Move C17")
        page.click("#prev")
        expect(page.locator("#stage")).to_have_text("Proposed")
        with page.expect_download() as download:
            page.click("#download")
        assert Path(download.value.path()).read_bytes() == (out / "proposed.network.yaml").read_bytes()
        page.click("#editor summary")
        page.fill("#source", "oops: bad")
        page.click("#apply")
        expect(page.locator("#error")).to_contain_text("Preview unchanged")
        expect(page.locator("#download")).to_be_disabled()
        page.click("#discard")
        expect(page.locator("#download")).to_be_enabled()
        assert current.read_bytes() == src.read_bytes()
    finally:
        proc.terminate()
        proc.wait(timeout=10)


if __name__ == "__main__":
    with TemporaryDirectory() as tmp, sync_playwright() as pw:
        browser = pw.chromium.launch()
        page = browser.new_page()
        errors = []
        page.on("pageerror", lambda e: errors.append(str(e)))
        run(page, sys.argv[1], Path(tmp))
        assert not errors, errors
        browser.close()
