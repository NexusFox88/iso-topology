"""Render a trusted bundle offline. Requires Playwright Chromium and python-pptx."""

import argparse
import base64
import json
import math
import shutil
import subprocess
import tempfile
from html import escape
from pathlib import Path

from playwright.sync_api import sync_playwright
from pptx import Presentation
from pptx.dml.color import RGBColor
from pptx.util import Inches, Pt

FPS = 20
SIZE = (1440, 900)
POLICY = """<meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src data:; font-src data:; style-src 'unsafe-inline'; base-uri 'none'">"""


def uri(file):
    return "data:image/svg+xml;base64," + base64.b64encode(file.read_bytes()).decode()


def stamp(ms):
    return (
        f"{ms // 3600000:02}:{ms // 60000 % 60:02}:{ms // 1000 % 60:02}.{ms % 1000:03}"
    )


def render_images(page, root, slides):
    for file, _ in slides:
        page.set_content(
            POLICY
            + '<style>body{margin:0}img{display:block;width:100vw;height:100vh;object-fit:contain}</style><img src="'
            + uri(root / file)
            + '">'
        )
        page.wait_for_function("document.images[0].naturalWidth>0")
        page.screenshot(
            path=root / Path(file).with_suffix(".png"), omit_background=True
        )


def print_pages(page, root, slides):
    for size in ["A4", "Letter"]:
        content = (
            POLICY
            + f"""<style>@page{{size:{size} landscape;margin:12mm}}body{{margin:0;color:#163445;font:15px system-ui}}
        section{{page-break-before:always;break-inside:avoid}}section:first-child{{page-break-before:auto}}
        h1{{margin:0;font-size:18pt;line-height:11mm}}img{{margin-top:5mm;width:100%;height:162mm;object-fit:contain}}</style>"""
        )
        content += "".join(
            f'<section><h1>{escape(title)}</h1><img src="{uri(root / file)}"></section>'
            for file, title in slides
        )
        page.set_content(content)
        page.wait_for_function("Array.from(document.images).every(i=>i.naturalWidth>0)")
        page.pdf(
            path=root / (size + ".pdf"),
            prefer_css_page_size=True,
            print_background=True,
        )


def presentation(root, slides, events):
    deck = Presentation()
    deck.slide_width = Inches(13 + 1 / 3)
    deck.slide_height = Inches(7.5)
    objects = []
    for ix, (file, title) in enumerate(slides):
        slide = deck.slides.add_slide(deck.slide_layouts[6])

        def heading(text, x, y, w, size, bold=False, slide=slide):
            frame = slide.shapes.add_textbox(
                Inches(x), Inches(y), Inches(w), Inches(0.6)
            ).text_frame
            run = frame.paragraphs[0].add_run()
            run.text = text
            run.font.size = Pt(size)
            run.font.bold = bold
            run.font.color.rgb = RGBColor(22, 49, 71)

        heading(title, 0.5, 0.18, 10, 24, True)
        heading(f"{ix + 1:02} / {len(slides):02}", 11.7, 0.29, 1.2, 13)
        image = Path(file).with_suffix(".png")
        picture = slide.shapes.add_picture(
            str(root / image), Inches(1.55), Inches(0.91), width=Inches(10.24)
        )
        picture.name = title
        source = (
            "baseline.isotopo.json" if file == "before.svg" else "project.isotopo.json"
        )
        notes = [source, file]
        if ix >= 2:
            notes.extend(e["caption"] for e in events if (e["step"] == 0) == (ix == 2))
        slide.notes_slide.notes_text_frame.text = "\n".join(notes)
        objects.append(
            {
                "page": ix + 1,
                "image": image.name,
                "title": title,
                "source": source,
                "editable": ["heading", "page number", "notes"],
            }
        )
    deck.save(root / "review.pptx")
    return objects


def movie(page, root, timeline, encoder):
    duration = timeline["duration_ms"]
    if not 0 < duration <= 120000:
        raise ValueError("Export a revision up to two minutes long.")
    events = timeline["events"]
    cues = ["WEBVTT", ""]
    for event in events:
        cues.extend(
            [
                stamp(event["start_ms"]) + " --> " + stamp(event["until_ms"]),
                escape(event["caption"]),
                "",
            ]
        )
    (root / "captions.vtt").write_text("\n".join(cues), encoding="utf8")
    page.set_content(
        POLICY
        + """<style>
    body{margin:0;background:#f4f5f2}svg{display:block;width:100vw;height:calc(100vh - 76px)}
    footer{height:76px;line-height:76px;text-align:center;color:white;background:#13293e;font:600 28px/76px system-ui}</style>
    <main></main><footer></footer>"""
    )
    page.evaluate(
        """async source=>{
      const doc=new DOMParser().parseFromString(source,'image/svg+xml')
      if(doc.documentElement.localName!=='svg'||doc.querySelector('script,foreignObject'))throw Error('Unsupported SVG')
      const svg=document.importNode(doc.documentElement,true)
      document.querySelector('main').append(svg)
      svg.pauseAnimations()
      svg.setCurrentTime(0)
      await document.fonts.ready
    }""",
        (root / "diagram.motion.svg").read_text(encoding="utf8"),
    )
    count = math.ceil(duration * FPS / 1000)
    with tempfile.TemporaryDirectory() as folder:
        for index in range(count):
            ms = index * 1000 // FPS
            cue = next(
                (e["caption"] for e in events if e["start_ms"] <= ms < e["until_ms"]),
                "",
            )
            page.evaluate(
                """([ms,caption])=>{
              document.querySelector('svg').setCurrentTime(ms/1000)
              document.querySelector('footer').textContent=caption
            }""",
                [duration if index == count - 1 else ms, cue],
            )
            path = Path(folder) / f"{index:04}.png"
            page.screenshot(path=path)
            if index in [0, count // 2, count - 1]:
                shutil.copyfile(path, root / f"frame-{index}.png")
        common = [
            encoder,
            "-nostdin",
            "-n",
            "-loglevel",
            "error",
            "-framerate",
            str(FPS),
            "-i",
            str(Path(folder) / "%04d.png"),
        ]
        subprocess.run(
            [
                *common,
                "-c:v",
                "libx264",
                "-pix_fmt",
                "yuv420p",
                "-crf",
                "17",
                "-movflags",
                "+faststart",
                str(root / "review.mp4"),
            ],
            check=True,
            timeout=300,
        )
        subprocess.run(
            [
                *common,
                "-vf",
                "scale=960:-1:flags=lanczos,split[a][b];[a]palettegen[p];[b][p]paletteuse=dither=bayer",
                "-loop",
                "0",
                str(root / "review.gif"),
            ],
            check=True,
            timeout=300,
        )
    return {
        "fps": FPS,
        "frames": count,
        "duration_ms": duration,
        "captions": "captions.vtt",
        "source": "diagram.motion.svg",
    }


def export(root, video):
    timeline = None
    slides = [("plan.svg", "Wiring plan"), ("isometric.svg", "Isometric view")]
    if (root / "manifest.json").exists():
        timeline = json.loads((root / "manifest.json").read_text(encoding="utf8"))[
            "timeline"
        ]
        slides.extend(
            [("before.svg", "Before the change"), ("diagram.svg", "After the change")]
        )
    if video and not timeline:
        raise ValueError("Video requires a baseline project.")
    encoder = shutil.which("ffmpeg")
    if video and not encoder:
        raise RuntimeError("Install FFmpeg with libx264 or omit --video.")
    for name in [
        *(["review.mp4", "review.gif", "captions.vtt", "frame-0.png"] if video else []),
        "review.pptx",
        "Letter.pdf",
        "A4.pdf",
        "media.json",
        *(str(Path(file).with_suffix(".png")) for file, _ in slides),
    ]:
        if (root / name).exists():
            raise FileExistsError("Choose a fresh bundle. " + name + " already exists.")
    if video and any(root.glob("frame-*.png")):
        raise FileExistsError("Choose a fresh folder without existing frames.")
    with sync_playwright() as pw:
        browser = pw.chromium.launch()
        page = browser.new_page(viewport={"width": SIZE[0], "height": SIZE[1]})
        page.route("**/*", lambda route: route.abort())
        render_images(page, root, slides)
        print_pages(page, root, slides)
        outputs = {
            "slides": presentation(
                root, slides, timeline["events"] if timeline else []
            ),
            "pdf": {
                "sizes": ["A4 landscape", "Letter landscape"],
                "margin_mm": 12,
                "paint": "Chromium SVG print, effects may rasterize",
                "fonts": "Embedded SVG fonts where available. Missing glyphs require local fonts. Use the PNG fallback to freeze appearance.",
            },
            "fidelity": "All diagram objects are appearance only. Edit project.isotopo.json and regenerate.",
        }
        if video:
            outputs["movie"] = movie(page, root, timeline, encoder)
        browser.close()
    links = [
        "plan.png",
        "isometric.png",
        "A4.pdf",
        "Letter.pdf",
        "review.pptx",
        "media.json",
    ]
    if video:
        links.extend(["review.mp4", "review.gif", "captions.vtt"])
    index = root / "index.html"
    content = index.read_text(encoding="utf8")
    nav = "".join(f'<a href="{file}">{file}</a>' for file in links)
    index.write_text(
        content.replace("</main>", f'</main><nav aria-label="Downloads">{nav}</nav>'),
        encoding="utf8",
    )
    (root / "media.json").write_text(
        json.dumps(outputs, indent=2) + "\n", encoding="utf8"
    )


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("bundle", type=Path)
    parser.add_argument("--video", action="store_true")
    args = parser.parse_args()
    export(args.bundle, args.video)
