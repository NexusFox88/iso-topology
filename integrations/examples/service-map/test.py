"""Exercise both translations against the Pages build."""
from sys import argv

from playwright.sync_api import sync_playwright


def check(browser, lang, width):
    page = browser.new_page(viewport={"width": width, "height": 656})
    errors = []
    page.on("pageerror", lambda error: errors.append(str(error)))
    page.goto(argv[1].rstrip("/") + "/service-map/" + lang)
    page.set_default_timeout(5000)
    page.locator("#pick").select_option("traces")
    for mode in ("iso", "plan", "map"):
        page.locator(f"[data-view={mode}]").click()
        assert page.evaluate("document.body.scrollWidth <= innerWidth")
        if mode == "map":
            continue
        assert page.locator(f"svg[data-projection={mode}]").is_visible()
        assert page.locator("[data-object=traces][data-active]").count() == 1
        assert page.locator("[data-edge][data-active]").count() == 2
        assert not page.locator("[data-edge='2'][data-active]").count()
    page.locator("[data-path=errors]").click()
    page.locator("#palette").click()
    page.locator("[data-view=iso]").click()
    assert page.locator("[data-object=errors][data-active]").count() == 1
    assert page.locator("#pick").input_value() == "errors"
    page.locator("[data-view=map]").click()
    page.locator('a[href="#logs"]').click()
    assert page.locator("article:visible code").inner_text() == "query_logs"
    page.locator('article:visible a[href="#top"]').click()
    assert not page.locator("article:visible").count()
    with page.expect_download() as info:
        page.locator("a[download]").click()
    assert info.value.suggested_filename == "service.isotopo.json"
    assert not info.value.failure()
    assert not errors, errors
    page.close()


if __name__ == "__main__":
    with sync_playwright() as playwright:
        with playwright.chromium.launch() as browser:
            for locale in ("index.html", "zh.html"):
                for size in (320, 760, 1200):
                    check(browser, locale, size)
