"""Open the actual inventory export from disk. No local HTTP server or JS required."""

import os
import subprocess
import tempfile
from pathlib import Path

from playwright.sync_api import sync_playwright

with tempfile.TemporaryDirectory() as folder, sync_playwright() as pw:
    site = Path(folder) / "network"
    subprocess.run(
        [
            "node",
            "integrations/netbox/import.js",
            "--file",
            "integrations/netbox/example/office.json",
            str(site),
        ],
        check=True,
    )
    for name in ["chromium", "webkit", "firefox"]:
        browser = getattr(pw, name).launch()
        for width in (375, 1280):
            page = browser.new_page(
                java_script_enabled=False, viewport={"width": width, "height": 880}
            )
            requests = []
            page.on("request", lambda r, requests=requests: requests.append(r.url))
            page.goto((site / "index.html").as_uri())
            assert page.locator("img").evaluate_all(
                "imgs=>imgs.length===4 && imgs.every(i=>i.naturalWidth>0)"
            )
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
            assert all(url.startswith("file:") for url in requests), requests
            for link in page.locator("a").all():
                assert (site / link.get_attribute("href")).is_file()
            if path := os.environ.get("NETBOX_SHOTS"):
                page.screenshot(path=Path(path) / f"{name}-{width}.png", full_page=True)
            print(name, width, "offline images, width, links OK", flush=True)
            page.close()
        browser.close()
