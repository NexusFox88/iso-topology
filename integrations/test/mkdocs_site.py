"""Verify an installed wheel from two clean offline builds and live preview."""

import json
import os
import shutil
import socket
import subprocess
import sys
import tempfile
import time
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright

repo = Path(__file__).resolve().parents[2]
root = Path(os.environ.get("MK_SITE", repo / "dist/office-mk")).resolve()
example = repo / "integrations/examples/mkdocs"
official = repo / "docs/assets/office-network"
shutil.copytree(example, root, dirs_exist_ok=True)
project = root / "docs/office.isotopo.json"
shutil.copy(official / "office-network.isotopo.json", project)
cli = [shutil.which("mkdocs") or sys.exit("Install MkDocs and the wheel first.")]


def publishing():
    # Start with the minimal plugin configuration, without exclude_docs.
    with tempfile.TemporaryDirectory(prefix="Site with sources ") as tmp:
        work = Path(tmp)
        docs = work / "docs"
        (docs / "network").mkdir(parents=True)
        (docs / "index.md").write_text(
            '# Rack\n\n~~~isotopo\n{"src":"office.isotopo.json"}\n~~~\n\n'
            '~~~isotopo\n{"src":"network/rack.yml","projection":"top"}\n~~~\n'
        )
        inputs = {
            "office.isotopo.json": project.read_bytes(),
            "network/rack.yml": json.loads(project.read_bytes())["source"].encode(),
            "network/unused.ISOTOPO.JSON": b"draft",
        }
        for name, data in inputs.items():
            (docs / name).write_bytes(data)
        (docs / "ports.json").write_text("[]")
        config = work / "mkdocs.yml"
        site = work / "site"
        plugin = "site_name: Office\nplugins:\n  - iso-topology"
        config.write_text(plugin + ":\n      publish_sources: true\n")
        subprocess.run(cli + ["build", "--strict"], cwd=work, check=True)
        for name, data in inputs.items():
            assert (site / name).read_bytes() == data
        config.write_text(plugin + "\n")
        stale = subprocess.run(
            cli + ["build", "--dirty"], cwd=work, capture_output=True, text=True
        )
        assert stale.returncode and "clean MkDocs build" in stale.stderr + stale.stdout
        subprocess.run(cli + ["build", "--strict"], cwd=work, check=True)
        assert len(list((site / "assets/iso-topology").glob("*.svg"))) == 2
        assert (site / "ports.json").read_text() == "[]"
        for name, data in inputs.items():
            assert not (site / name).exists()
            assert (docs / name).read_bytes() == data
        print("Explicit source publication / clean rebuild / private inputs OK", flush=True)


def offline(browser, theme):
    out = root / theme
    subprocess.run(
        cli + ["build", "--strict", "-f", theme + ".yml", "-d", theme],
        cwd=root,
        check=True,
    )
    assert not list(out.rglob("*.isotopo.json"))
    images = {p.read_bytes() for p in (out / "assets/iso-topology").glob("*.svg")}
    assert images == {
        (official / f"office-network{suffix}.svg").read_bytes()
        for suffix in ["", "-flat"]
    }
    for scripts in [False, True]:
        page = browser.new_page(
            java_script_enabled=scripts, viewport={"width": 1200, "height": 850}
        )
        page.set_default_timeout(6000)
        external = []

        def deny(route, external=external):
            external.append(route.request.url)
            route.abort()

        page.route("http**/*", deny)
        page.goto((out / "index.html").as_uri())
        if scripts:
            if theme == "material":
                page.locator('label[title="Dark"]').click()
                page.locator('body[data-md-color-scheme="slate"]').wait_for()
            else:
                page.locator("#theme-menu").click()
                page.locator('[data-bs-theme-value="dark"]').click()
                page.locator('html[data-bs-theme="dark"]').wait_for()
            page.screenshot(path=str(root / (theme + "-dark.png")))
        for i in range(2):
            image = page.locator("figure img")
            image.scroll_into_view_if_needed()
            page.wait_for_function(
                "document.querySelector('figure img').naturalWidth > 0"
            )
            assert "C17" in page.locator("figcaption").inner_text()
            if not i:
                page.locator("p a[href$='field/cable.html']").first.click()
                page.wait_for_url("**/field/cable.html")
                page.set_viewport_size({"width": 365, "height": 740})
            else:
                page.screenshot(path=str(root / (theme + "-mobile.png")))
                assert page.evaluate(
                    "document.documentElement.scrollWidth <= innerWidth"
                )
        assert not external, external
        page.close()
    print(theme, "static / script-free / offline / dark / mobile OK", flush=True)


def live(browser, theme):
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    host = f"127.0.0.1:{port}"
    url = f"http://{host}/manual/"
    before = project.read_bytes()
    server = subprocess.Popen(
        cli + ["serve", "--strict", "-a", host, "-f", theme + ".yml"], cwd=root
    )
    try:
        for _ in range(80):
            try:
                with urllib.request.urlopen(url, timeout=1):
                    break
            except OSError:
                if server.poll() is not None:
                    raise
                time.sleep(0.15)
        page = browser.new_page()
        with page.expect_request("**/livereload/**", timeout=6000):
            page.goto(url)
        img = page.locator("figure img")
        first = img.get_attribute("src", timeout=5000)
        assert first
        project.write_bytes(before.replace(b"Build 02", b"Build 03"))
        page.wait_for_function(
            "orig=>{const img=document.querySelector('figure img');return img?.naturalWidth>0 && img.getAttribute('src')!==orig}",
            arg=first,
            timeout=12000,
        )
        page.close()
        print(theme, "project change reloaded", flush=True)
    finally:
        server.terminate()
        server.wait(timeout=10)
        project.write_bytes(before)


publishing()
with sync_playwright() as driver:
    browser = driver.chromium.launch()
    for theme in ["mkdocs", "material"]:
        offline(browser, theme)
        live(browser, theme)
    browser.close()
