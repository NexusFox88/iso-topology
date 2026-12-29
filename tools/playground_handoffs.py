"""Exercise published diagram handoffs in fresh browser contexts.

Set HANDOFF_EVIDENCE to retain recordings and candidate projects locally.
"""
import json
import os
from pathlib import Path
from urllib.parse import parse_qsl, urlencode, urlunsplit
from xml.etree import ElementTree as ET

from playwright.sync_api import expect


def check_handoff(browser, base, name, width):
    root = Path(__file__).resolve().parents[1]
    sources = {"queue": "articles/queue-edit/before", "store": "solutions/store-current", "sql": "field-notes/langchain-sql-agent",
               "team": "field-notes/langchain-multi-agent"}
    original = json.loads((root / f"docs/assets/{sources[name]}.isotopo.json").read_bytes())
    query = dict(parse_qsl(base.query))
    query.pop("task", None)
    query["example"] = name
    mobile = width < 800
    out = os.environ.get("HANDOFF_EVIDENCE")
    size = {"width": width, "height": 844}
    video = {"record_video_dir": out, "record_video_size": size} if out else {}
    context = browser.new_context(viewport=size, has_touch=mobile,
                                  color_scheme="dark" if mobile else "light", **video)
    page = context.new_page()
    errors = []
    page.on("pageerror", lambda e: errors.append(str(e)))
    page.on("request", lambda r: errors.append(r.method) if r.method not in ("GET", "HEAD") else None)
    page.set_default_timeout(45000)
    page.goto(urlunsplit(base._replace(query=urlencode(query))))
    prefix = Path(out or ".") / f"{name}-{width}"

    def shot(key):
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), (name, width)
        if out:
            page.wait_for_timeout(450)
            page.screenshot(path=f"{prefix}-{key}.png")

    def click(selector, keyboard=False):
        if mobile:
            page.tap(selector)
        elif keyboard:
            page.focus(selector)
            page.keyboard.press("Enter")
        else:
            page.click(selector)

    def act(selector, keyboard=False):
        src = page.get_attribute("#diagram", "src")
        click(selector, keyboard)
        expect(page.locator("#diagram")).not_to_have_attribute("src", src, timeout=45000)
        expect(page.locator("#download-project")).to_be_enabled(timeout=45000)

    def save(selector, suffix):
        with page.expect_download() as download:
            click(selector)
        data = Path(download.value.path()).read_bytes()
        if out:
            Path(f"{prefix}-{suffix}").write_bytes(data)
        return data

    def dirty():
        return page.evaluate("""() => {
          const event = new Event("beforeunload", {cancelable:true});
          dispatchEvent(event);
          return event.defaultPrevented;
        }""")

    expect(page.locator("#make-edit")).to_be_enabled(timeout=60000)
    assert not dirty() and page.input_value("#source") == original["source"]
    assert page.locator("#make-edit").bounding_box()["y"] < size["height"]
    shot("before")
    if name == "store":
        page.select_option("#till", "lane1")
        act("#make-edit", True)
        expect(page.locator("#difference")).to_contain_text("new.port-right → lane1.port-left")
        expect(page.locator("#difference")).to_have_attribute("data-status", "violation")
        assert dirty()
        shot("wrong")
        save("#download-project", "wrong.isotopo.json")
        act("#undo")
        expect(page.locator("#difference")).to_be_empty()
        act("#redo", True)
        expect(page.locator("#difference")).to_have_attribute("data-status", "violation")
        act("#undo")
        page.select_option("#till", "lane2")
    act("#make-edit")
    assert dirty()
    expect(page.locator("#difference")).to_have_attribute("data-status", "pass")
    shot("edit")
    if name == "queue":
        if mobile:
            expect(page.locator("#status")).to_contain_text("Zoom for labels")
        click("#difference summary", True)
        ports = page.locator("#difference details code")
        expect(ports).to_have_count(3)
        assert set(ports.all_text_contents()) == {
            "− api.port-front → worker.port-left", "+ api.port-front → queue.port-back",
            "+ queue.port-right → worker.port-left",
        }
        click("#difference summary", True)
    click("#original", True)
    expect(page.locator("#download-project")).to_be_disabled()
    page.keyboard.press("Escape")
    expect(page.locator("#download-project")).to_be_enabled()
    act("#top")
    shot("top")
    act("#iso")
    svg = save("#download-svg", "edit.svg")
    assert dirty()
    assert ET.fromstring(svg).tag.endswith("}svg") and b"data-handle" not in svg
    project = save("#download-project", "edit.isotopo.json")
    edited = json.loads(project)
    assert not dirty()
    if name == "queue":
        reference = json.loads((root / "docs/assets/articles/queue-edit/after.isotopo.json").read_bytes())
        assert edited == reference
    else:
        assert edited["layout_state"] == original["layout_state"]
    if name == "store":
        assert edited == json.loads((root / "docs/assets/solutions/store-pilot.isotopo.json").read_bytes())
    act("#undo")
    assert page.input_value("#source") == original["source"]
    act("#redo")
    assert page.input_value("#source") == edited["source"]
    preview = page.get_attribute("#diagram", "src")
    page.set_input_files("#file", {"name": "copy.isotopo.json", "mimeType": "application/json", "buffer": project})
    expect(page.locator("#diagram")).not_to_have_attribute("src", preview, timeout=45000)
    assert save("#download-svg", "reopened.svg") == svg
    assert not errors, errors
    recording = page.video
    context.close()
    if recording:
        recording.save_as(f"{prefix}.webm")
        recording.delete()
    print(f"{name} at {width}px: edit, comparison, history, SVG, project and reopen passed", flush=True)
