"""Check the passive report against the actual rendered endpoint bounds."""

from pathlib import Path
import sys

from playwright.sync_api import sync_playwright


def endpoints(page, file, source):
    page.goto(file.as_uri())
    return page.evaluate(
        """source => {
          const svg = document.documentElement.getBoundingClientRect()
          return [source, 'build'].map(id => {
            const r = document.querySelector('[data-part-id="'+id+'"]').getBoundingClientRect()
            return [(r.left-svg.left)/svg.width, (r.top-svg.top)/svg.height,
                    (r.right-svg.left)/svg.width, (r.bottom-svg.top)/svg.height]
          })
        }""",
        source,
    )


def check(page, root, source):
    bounds = {}
    for projection in ("top", "iso"):
        for side, node in (("before", "sw_a"), ("after", source)):
            name = f"{side}-{projection}.svg"
            bounds[name] = endpoints(page, root / name, node)
    page.goto((root / "index.html").as_uri())
    toggle = page.get_by_role("checkbox", name="Focus on cable endpoints")
    assert not toggle.is_checked()
    assert page.locator("img").count() == 4
    toggle.focus()
    page.keyboard.press("Space")
    assert toggle.is_checked()
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    for name, targets in bounds.items():
        img = page.locator(f'img[src="{name}"]')
        frame = img.locator("..").bounding_box()
        box = img.bounding_box()
        assert box["width"] > frame["width"]
        for left, top, right, bottom in targets:
            x = box["x"] - frame["x"]
            y = box["y"] - frame["y"]
            assert -1 <= x + left * box["width"] < x + right * box["width"] <= frame["width"] + 1, name
            assert -1 <= y + top * box["height"] < y + bottom * box["height"] <= frame["height"] + 1, name
    labels = page.locator("figcaption strong")
    assert labels.count() == 4
    assert labels.evaluate_all("""els => els.every(el => {
        const s = getComputedStyle(el)
        return parseFloat(s.fontSize) >= 12 && el.offsetHeight <= Math.ceil(parseFloat(s.lineHeight))
    })""")
    page.emulate_media(media="print")
    assert not toggle.is_visible()
    assert page.evaluate("Array.from(document.images).every(i=>getComputedStyle(i).position==='static')")
    page.emulate_media(media="screen")
    page.locator("label[for=focus]").click()
    assert not toggle.is_checked()


if __name__ == "__main__":
    root = Path(sys.argv[1]).resolve()
    with sync_playwright() as playwright:
        for name in ("chromium", "webkit", "firefox"):
            browser = getattr(playwright, name).launch()
            page = browser.new_page(java_script_enabled=False, viewport={"width": 320, "height": 760})
            page.route("http*://**/*", lambda route: route.abort())
            page.set_default_timeout(5000)
            check(page, root / "b07", "sw_b")
            page.set_viewport_size({"width": 1600, "height": 960})
            check(page, root / "nas", "nas")
            browser.close()
            print(name, "Both endpoints visible in both projections without scripts.")
