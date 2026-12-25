"""Exercise the real Mintlify SQL film in both languages, including touch seeking."""
import argparse
from pathlib import Path

from playwright.sync_api import expect, sync_playwright


def exercise(page, url, dest, zh, touch):
    page.goto(url, wait_until="domcontentloaded")
    video = page.locator("video[data-sql-walkthrough]")
    expect(video).to_be_visible()
    bar = page.locator(".iso-motion-guide")
    expect(bar).to_have_count(1, timeout=15000)
    expect(video).to_have_js_property("controls", False)
    # The docs shell may keep a video while replacing its sibling controls.
    # Exercise that lifecycle only in the local preview.
    if url.startswith(("http://localhost:", "http://127.0.0.1:")):
        bar.evaluate("el => el.remove()")
        expect(bar).to_have_count(1)
    video.evaluate("v => v.scrollIntoView({block: 'center', behavior: 'instant'})")
    for i, (ms, label) in enumerate([(4400, "检查 SQL 草稿" if zh else "Check the draft"),
                                     (5420, "发给数据库" if zh else "Run the checked")]):
        cue = bar.locator(".iso-motion-seek button").nth(i)
        if touch:
            cue.tap()
        else:
            cue.focus()
            cue.press("Enter")
        page.wait_for_function("""ms => {
            const v=document.querySelector('video[data-sql-walkthrough]');
            return !v.seeking && v.paused && Math.abs(v.currentTime*1000-ms)<2;
        }""", arg=ms)
        expect(bar.locator(".iso-motion-caption")).to_contain_text(label)
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
        assert bar.evaluate("""el => [...el.querySelectorAll('button,input,a')].every(
            n=>n.offsetWidth>=44 && n.offsetHeight>=44)""")
        # Only the 120 px burned-in caption gutter in the 1920x1080 movie may
        # be covered. The transport must stay entirely outside the image.
        bounds = video.bounding_box()
        assert bar.locator('.iso-motion-caption').bounding_box()['y'] >= (
            bounds['y'] + bounds['height'] - bounds['width'] / 16 - 1)
        assert bar.locator('input').bounding_box()['y'] >= bounds['y'] + bounds['height'] - 1
        page.screenshot(path=dest / f"{ms}.png")
    play = bar.locator(":scope > button")
    play.click()
    page.wait_for_function("document.querySelector('video[data-sql-walkthrough]').currentTime > 5.7")
    play.click()
    expect(video).to_have_js_property("paused", True)
    expect(bar).to_have_count(1)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    parser.add_argument("--base", default="http://localhost:3000")
    parser.add_argument("--engines", nargs="+", default=["chromium", "webkit"])
    args = parser.parse_args()
    with sync_playwright() as pw:
        for engine in args.engines:
            browser = getattr(pw, engine).launch()
            for width, zh in [(320, False), (390, True), (1360, False)]:
                path = "/zh" if zh else ""
                dest = args.output / engine / str(width)
                dest.mkdir(parents=True, exist_ok=True)
                page = browser.new_page(viewport=dict(width=width, height=820),
                                        has_touch=width < 400, color_scheme="dark" if zh else "light")
                exercise(page, args.base.rstrip("/") + path + "/guides/animate-a-path", dest, zh, width < 400)
                page.close()
                print("PASS", engine, width, flush=True)
            browser.close()


if __name__ == "__main__":
    main()
