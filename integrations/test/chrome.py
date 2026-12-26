"""Exercise the unpacked extension in its own temporary Chromium profile."""

import hashlib
import json
import subprocess
import sys
import tempfile
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

folder = Path(sys.argv[1]).resolve()
record = len(sys.argv) > 2
out = folder.parent / (folder.name + "-review")
out.mkdir(exist_ok=True)
manifest = json.loads((folder / "manifest.json").read_text())
assert not set(manifest).intersection(
    {
        "permissions",
        "host_permissions",
        "background",
        "content_scripts",
        "web_accessible_resources",
        "optional_permissions",
        "optional_host_permissions",
    }
)
id_hex = hashlib.sha256(str(folder).encode()).hexdigest()[:32]
origin = "chrome-extension://" + "".join(chr(ord("a") + int(c, 16)) for c in id_hex)
fixture = Path("docs/assets/office-network/office-network.isotopo.json").resolve()
original = fixture.read_bytes()
with tempfile.TemporaryDirectory() as profile, sync_playwright() as pw:
    size = {"width": 1220, "height": 880}
    ctx = pw.chromium.launch_persistent_context(
        profile,
        channel="chromium",
        headless=True,
        args=[
            "--disable-extensions-except=" + str(folder),
            "--load-extension=" + str(folder),
        ],
        offline=True,
        viewport=size,
        **({"record_video_dir": out, "record_video_size": size} if record else {}),
    )
    remote = []
    ctx.on(
        "request",
        lambda req: (
            remote.append(req.url)
            if req.url.startswith(("http:", "https:", "ws:", "wss:"))
            else None
        ),
    )
    page = ctx.pages[0]
    page.goto(origin + "/open.html")
    with ctx.expect_page(timeout=7000) as window:
        page.get_by_text("Open a local diagram").click()
    tab = window.value
    tab.wait_for_load_state()
    assert not tab.workers

    def choose(file):
        with tab.expect_file_chooser() as selection:
            tab.get_by_text("Open file", exact=True).click()
        selection.value.set_files(file)

    choose(fixture)
    view = tab.locator("iso-diagram")
    expect(view.locator("footer")).to_contain_text("9 nodes", timeout=15000)
    view.locator("select").select_option("build")
    expect(view.locator("footer")).to_contain_text("Access B")
    for mode in ["Isometric", "Plan"]:
        view.get_by_text(mode, exact=True).click()
        tab.wait_for_timeout(1600 if record else 350)
        tab.screenshot(path=out / (mode + ".png"))
    tab.get_by_text("Clear", exact=True).click()
    expect(view).to_have_count(0)
    tab.wait_for_timeout(200)
    assert not tab.workers
    choose(
        {
            "name": "too-big.json",
            "mimeType": "application/json",
            "buffer": b" " * 2097153,
        }
    )
    expect(tab.locator("output")).to_contain_text("2 MiB")
    assert not tab.workers
    choose(Path("integrations/test/three.yaml").resolve())
    expect(view.locator("footer")).to_contain_text("3 nodes", timeout=15000)
    tab.wait_for_timeout(950 if record else 90)
    video = tab.video if record else None
    tab.close()
    assert not remote and not ctx.service_workers and fixture.read_bytes() == original
    print(
        "No permissions, no remote requests, no background worker. Preview, clear, limit and reopen OK."
    )
    ctx.close()
    if video:
        subprocess.run(
            [
                "ffmpeg",
                "-loglevel",
                "error",
                "-i",
                str(video.path()),
                "-c:v",
                "libx264",
                "-pix_fmt",
                "yuv420p",
                "-movflags",
                "+faststart",
                str(out / "preview.mp4"),
            ],
            check=True,
        )
