"""Check the rendered office example, including the encoded pixels."""

import json
import runpy
import subprocess
import sys
import xml.etree.ElementTree as ET
from io import BytesIO
from pathlib import Path
from unittest.mock import patch

import pymupdf
from PIL import Image, ImageChops, ImageStat
from playwright.sync_api import sync_playwright
from pptx import Presentation

root = Path(sys.argv[1]).resolve()
export = runpy.run_path(str(Path(__file__).parents[1] / "export/media.py"))["export"]
with patch("shutil.which", return_value=None):
    try:
        export(root, True)
    except RuntimeError as e:
        assert "FFmpeg" in str(e)
    else:
        raise AssertionError("Encoder failure was ignored")
media = json.loads((root / "media.json").read_text())
xml = ET.parse(root / "plan.drawio")
assert len(xml.findall(".//mxCell[@vertex='1']")) == 9
assert len(xml.findall(".//mxCell[@edge='1']")) == 9
deck = Presentation(root / "review.pptx")
assert len(deck.slides) == len(media["slides"]) == 4
for slide, obj in zip(deck.slides, media["slides"], strict=True):
    assert slide.shapes[0].text == obj["title"]
    assert obj["source"] in slide.notes_slide.notes_text_frame.text
    assert slide.shapes[2].image.blob == (root / obj["image"]).read_bytes()
    for item in slide.shapes:
        assert 0 <= item.left < item.left + item.width <= deck.slide_width
        assert 0 <= item.top < item.top + item.height <= deck.slide_height
for size, width in [("A4", 842), ("Letter", 792)]:
    with pymupdf.open(root / (size + ".pdf")) as pdf:
        assert len(pdf) == 4
        for ix, page in enumerate(pdf):
            assert abs(page.rect.width - width) < 2
            assert media["slides"][ix]["title"] in page.get_text()
            drawings = page.get_drawings()
            assert len(drawings) > 30
            assert all(page.rect.contains(d["rect"]) for d in drawings)
            print(
                size,
                ix + 1,
                len(drawings),
                "paths",
                sorted({f[3] for f in page.get_fonts()}),
            )
with sync_playwright() as pw:
    browser = pw.chromium.launch()
    for width in [390, 1280]:
        page = browser.new_page(
            java_script_enabled=False,
            offline=True,
            viewport={"width": width, "height": 840},
        )
        page.goto((root / "index.html").as_uri())
        assert page.evaluate(
            "document.images.length===4 && Array.from(document.images).every(i=>i.naturalWidth>0) && document.body.scrollWidth<=innerWidth"
        )
        for href in page.locator("a").evaluate_all(
            "els=>els.map(el=>el.getAttribute('href'))"
        ):
            assert (root / href).is_file()
        page.close()
    browser.close()
movie = media["movie"]
assert movie["frames"] == 107 and movie["fps"] == 20
assert "00:00:05.350" in (root / "captions.vtt").read_text()
for format in ["mp4", "gif"]:
    path = root / ("review." + format)
    seconds = float(
        subprocess.check_output(
            [
                "ffprobe",
                "-v",
                "error",
                "-show_entries",
                "format=duration",
                "-of",
                "csv=p=0",
                path,
            ]
        )
    )
    assert abs(seconds - 5.35) < 0.06
    for frame in [0, 53, 106]:
        data = subprocess.check_output(
            [
                "ffmpeg",
                "-loglevel",
                "error",
                "-i",
                path,
                "-vf",
                f"select=eq(n\\,{frame})",
                "-frames:v",
                "1",
                "-f",
                "image2pipe",
                "-vcodec",
                "png",
                "-",
            ]
        )
        image = Image.open(BytesIO(data)).convert("RGB")
        target = (
            Image.open(root / f"frame-{frame}.png").convert("RGB").resize(image.size)
        )
        error = max(ImageStat.Stat(ImageChops.difference(target, image)).mean)
        print(format, seconds, frame, round(error, 3))
        assert error < 4
print("Verified offline views, PPTX structure, PDF vectors, media and missing encoder.")
