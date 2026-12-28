"""Publish editable PowerPoint text alongside diagrams in a local handoff."""

import argparse
import json
import subprocess
import tempfile
from pathlib import Path

from PIL import Image
from pptx import Presentation
from pptx.dml.color import RGBColor
from pptx.util import Inches, Pt


def build(folder, spec, target):
    """Use render outputs only. Slide notes identify the exact drawing."""
    deck = Presentation()
    deck.slide_width, deck.slide_height = Inches(13 + 1/3), Inches(7.5)
    if not isinstance(spec, list) or not 1 <= len(spec) <= 24:
        raise ValueError("Expected 1–24 slides")
    with tempfile.TemporaryDirectory() as temp:
        for page in spec:
            image = (folder / page["view"]).resolve(strict=True)
            if image.parent != folder.resolve() or image.suffix != ".svg":
                raise ValueError("Select one SVG in the handoff directory")
            png = Path(temp) / "figure.png"
            subprocess.run(["resvg", "--font-family", "Arial", "--width", "2400", str(image), str(png)], check=True)
            with Image.open(png) as frame:
                ratio = frame.width / frame.height
            slide = deck.slides.add_slide(deck.slide_layouts[6])
            dark = page.get("dark", False)
            bg = slide.background.fill
            bg.solid()
            bg.fore_color.rgb = RGBColor.from_string("0D1622" if dark else "FFFFFF")

            def text(value, y, height, size, bold, color):
                box = slide.shapes.add_textbox(Inches(.55), Inches(y), Inches(12.3), Inches(height))
                frame = box.text_frame
                frame.word_wrap = True
                frame.margin_left = frame.margin_top = frame.margin_bottom = 0
                frame.auto_size = None
                run = frame.paragraphs[0].add_run()
                run.text = value
                run.font.name, run.font.size, run.font.bold = "Arial", Pt(size), bold
                run.font.color.rgb = RGBColor.from_string(color)

            text(page["title"], .28, .62, 32, True, "F7FAFF" if dark else "172C46")
            text(page["caption"], 1.00, .66, 18, False, "C2D5EB" if dark else "354F6C")
            width = min(12.45, 5.48 * ratio)
            height = width / ratio
            pic = slide.shapes.add_picture(str(png), Inches((13 + 1/3 - width)/2),
                                            Inches(1.74 + (5.48-height)/2), width=Inches(width))
            pic.name = image.name
            slide.notes_slide.notes_text_frame.text = page['notes'] + '\n' + image.name

    with target.open('xb') as output:
        deck.save(output)


if __name__ == '__main__':
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument('folder', type=Path)
    cli.add_argument('slides', type=Path)
    cli.add_argument('output', type=Path)
    args = cli.parse_args()
    build(args.folder, json.loads(args.slides.read_text(encoding='utf8')), args.output)
