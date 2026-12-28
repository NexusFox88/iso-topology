"""Run against an unpacked local design gallery."""

import json
import sys
from pathlib import Path

from playwright.sync_api import sync_playwright

root = Path(sys.argv[1]).resolve()
shots = root.parent / (root.name + "-review")
shots.mkdir(exist_ok=True)
with sync_playwright() as pw:
    browser = pw.chromium.launch()
    for width in [320, 576, 1600]:
        for mode in ["light", "dark"]:
            for dpr in [1, 2]:
                page = browser.new_page(
                    color_scheme=mode,
                    offline=True,
                    java_script_enabled=False,
                    viewport={"width": width, "height": 920},
                    device_scale_factor=dpr,
                )
                page.goto((root / "index.html").as_uri())
                assert page.evaluate(
                    "Array.from(document.images).filter(i=>i.naturalWidth>0).length===10"
                )
                if width == 1600 and dpr == 1:
                    page.screenshot(path=shots / (mode + ".png"), full_page=True)
                for directory in sorted(root.glob("*/index.html")):
                    data = json.loads((directory.parent / "design.json").read_text())
                    page.goto(directory.as_uri())
                    assert page.evaluate(
                        "document.body.scrollWidth <= innerWidth && Array.from(document.images).every(el=>el.naturalWidth>0) && document.querySelectorAll('main img').length===2"
                    ), directory
                    assert page.locator("li").count() == len(data["connections"])
                    page.get_by_text("Trace endpoints").click()
                    assert page.locator("li:target").is_visible()
                    if width == 320 and mode == "light" and dpr == 1:
                        for trigger in page.locator("li:not(:target) summary").all():
                            trigger.click()
                        assert page.evaluate(
                            "Array.from(document.querySelectorAll('details .crop')).every(el=>el.offsetWidth>200 && el.offsetHeight>20)"
                        )
                        assert page.evaluate(
                            "document.documentElement.scrollWidth<=innerWidth"
                        )
                        for trigger in page.locator("li:not(:target) summary").all():
                            trigger.click()
                    if mode == "light" and dpr == 1:
                        page.screenshot(
                            path=shots
                            / (directory.parent.name + "-" + str(width) + ".png"),
                            full_page=True,
                        )
                page.close()
                print(width, mode, dpr, "10 offline pairs")
    browser.close()
