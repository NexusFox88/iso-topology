"""Try the five readings in the built card without any network."""
from pathlib import Path
import sys
from playwright.sync_api import sync_playwright

with sync_playwright() as p:
    b = p.chromium.launch(channel=sys.argv[2] if len(sys.argv) > 2 else None)
    pg = b.new_page()
    errors = []
    pg.on("pageerror", lambda error: errors.append(str(error)))
    pg.on("request", lambda req: errors.append(req.url) if req.url.startswith("http") else None)
    pg.context.set_offline(True)
    pg.goto((Path(sys.argv[1]).resolve() / "index.html").as_uri())
    card = pg.locator("iso-energy")
    text = card.locator("section")
    for width in [320, 576, 1600]:
        pg.set_viewport_size({"width": width, "height": 850})
        for mode in ("light", "dark"):
            pg.emulate_media(color_scheme=mode, reduced_motion="reduce" if mode == "dark" else "no-preference")
            for state, expected in [("Day", "3200 W"), ("Night", "Battery → Home"),
                                    ("Export", "Home → Grid"), ("Idle", "0 W"), ("Offline", "Unknown")]:
                pg.get_by_role("button", name=state, exact=True).click()
                assert expected in text.inner_text(), state
                paths = card.locator("path")
                if state in ["Idle", "Offline"]:
                    assert paths.count() == 0 and text.inner_text().count(expected) == 3
                else:
                    assert paths.first.evaluate("e=>e.getAnimations().length") == int(mode == "light")
                assert pg.evaluate("document.documentElement.scrollWidth <= innerWidth")
    pg.get_by_role("button", name="Day").click()
    card.evaluate("""c=>c.setConfig({sensors:{
        solar:'sensor.other', grid:'sensor.grid', battery:'sensor.battery'}})""")
    assert text.inner_text().count("Unknown") == 3 and not card.locator("path").count()
    assert not errors, errors
    b.close()
    print("Five cases, three widths, light and reduced-motion dark, and sensor replacement passed.")
