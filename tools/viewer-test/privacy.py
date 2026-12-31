"""Exercise local Studio's shared preference without contacting the collector."""
import os
from pathlib import Path
import shutil
import socket
import subprocess
import sys
from tempfile import TemporaryDirectory
from time import sleep
from urllib.request import urlopen

from playwright.sync_api import expect, sync_playwright


def run(browser, cli, home):
    env = dict(os.environ, HOME=home, APPDATA=home, XDG_CONFIG_HOME=home,
               HTTPS_PROXY="http://127.0.0.1:1", NO_PROXY="localhost,127.0.0.1")
    for key in ("CI", "GITHUB_ACTIONS", "GITLAB_CI", "BUILDKITE", "TF_BUILD", "JENKINS_URL",
                "DNT", "DO_NOT_TRACK", "ISOTOPO_TELEMETRY"):
        env.pop(key, None)
    project = Path(home) / "case.isotopo.json"
    shutil.copyfile("docs/assets/claude-code/studio.isotopo.json", project)
    original = project.read_bytes()
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        port = s.getsockname()[1]
    env["ISOTOPO_PORT"] = str(port)
    url = f"http://localhost:{port}"
    server = subprocess.Popen([cli, "serve", project], env=env, stdout=subprocess.DEVNULL)
    try:
        for _ in range(100):
            try:
                with urlopen(url + "/api/ping", timeout=1):
                    break
            except OSError:
                sleep(.1)
        page = browser.new_page(viewport={"width": 1360, "height": 860})
        errors = []
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.goto(url)
        expect(page.locator("#privacy-notice")).to_be_visible()
        page.click("#privacy-disable")
        expect(page.locator("#privacy-notice")).to_contain_text("Off")
        assert not list(Path(home).rglob("telemetry-v1"))
        page.click("#privacy-open")
        page.click("#privacy-dialog summary")
        expect(page.locator("#privacy-dialog details")).to_contain_text("PostHog US")
        page.click("#privacy-dialog summary")
        switch = page.get_by_role("switch", name="Share usage statistics")
        expect(switch).not_to_be_checked()
        switch.click()
        expect(page.locator("#privacy-status")).to_contain_text("On")
        expect(switch).to_be_checked()
        expect(switch).to_be_enabled()
        switch.press("Space")
        expect(page.locator("#privacy-status")).to_contain_text("Off")
        assert "Telemetry: off" in subprocess.check_output([cli, "telemetry", "status"], env=env, text=True)
        assert not list(Path(home).rglob("telemetry-v1"))
        switch.click()
        expect(page.locator("#privacy-status")).to_contain_text("On")
        assert "Telemetry: on" in subprocess.check_output([cli, "telemetry", "status"], env=env, text=True)
        page.keyboard.press("Escape")
        subprocess.check_call([cli, "telemetry", "disable"], env=env, stdout=subprocess.DEVNULL)
        page.click("#langtoggle")
        page.set_viewport_size({"width": 390, "height": 844})
        page.click("#privacy-open")
        expect(page.get_by_role("switch", name="分享使用统计")).not_to_be_checked()
        expect(page.locator("#privacy-status")).to_contain_text("已关闭")
        assert page.locator("#privacy-dialog").evaluate("d => d.scrollWidth <= d.clientWidth")
        page.reload()
        page.click("#privacy-open")
        expect(page.locator("#privacy-status")).to_contain_text("已关闭")
        expect(page.locator("#privacy-notice")).to_be_hidden()
        assert project.read_bytes() == original and not errors, errors
        page.close()
    finally:
        server.terminate()
        server.wait(timeout=5)


if __name__ == "__main__":
    with TemporaryDirectory() as home, sync_playwright() as p:
        browser = p.chromium.launch()
        run(browser, sys.argv[1], home)
        browser.close()
        print("Studio privacy, CLI opt-out and bilingual controls passed")
