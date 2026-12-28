"""Exercise real Word and PowerPoint packages through the offline CLI."""

from hashlib import sha256
from io import BytesIO
import json
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory
from zipfile import ZipFile

from docx import Document
from PIL import Image
from pptx import Presentation

cli = Path(__file__).resolve().parents[1] / "attachments/office.py"


def snapshot(folder, colors, width=36):
    (folder / "upload").mkdir(parents=True, exist_ok=True)
    key = "012345abcdef"
    receipt = {"version": 1, "key": key, "images": {}}
    images = {}
    for view, color in zip(("plan", "isometric"), colors, strict=True):
        path = folder / "upload" / f"diagram-{key}-{view}.png"
        Image.new("RGB", (width, 24), color).save(path)
        images[view] = path.read_bytes()
        receipt["images"][view] = sha256(images[view]).hexdigest()
    receipt["revision"] = sha256(b"".join(images.values())).hexdigest()
    (folder / "receipt.json").write_text(json.dumps(receipt))
    return images


def parts(file):
    with ZipFile(file) as package:
        return {name: package.read(name) for name in package.namelist()}


def trial(root, name, *views, reject=None):
    source = root / name
    target = root / ("copy-" + name)
    original = source.read_bytes()
    existing = target.read_bytes() if target.exists() else None
    args = [flag for v in views for flag in ("--view", v)]
    result = subprocess.run(
        [sys.executable, "-I", cli, source, target, "before", "after", *args],
        cwd=root,
        capture_output=True,
        text=True,
    )
    assert source.read_bytes() == original
    if reject:
        assert result.returncode and reject in result.stderr, result.stderr
        if existing is None:
            assert not target.exists()
        else:
            assert target.read_bytes() == existing
        return
    assert result.returncode == 0, result.stderr
    old, new = parts(source), parts(target)
    assert old.keys() == new.keys()
    changed = [k for k in old if new[k] != old[k]]
    assert len(changed) == len(views) and all("/media/" in k for k in changed)
    return target


with TemporaryDirectory(prefix="Office copy ") as work:
    root = Path(work)
    before = snapshot(root / "before", ["red", "blue"])
    after = snapshot(root / "after", ["orange", "purple"])
    doc = Document()
    doc.add_paragraph("Keep the heading")
    doc.add_picture(BytesIO(before["plan"]))
    doc.add_paragraph("Keep this note")
    doc.save(root / "brief.docx")
    fresh = Document(trial(root, "brief.docx", "plan"))
    assert [p.text for p in fresh.paragraphs] == ["Keep the heading", "", "Keep this note"]
    assert any(image.blob == after["plan"] for image in fresh.part.package.image_parts)

    deck = Presentation()
    for view in ("plan", "isometric"):
        page = deck.slides.add_slide(deck.slide_layouts[6])
        page.shapes.add_picture(BytesIO(before[view]), 0, 0)
        page.notes_slide.notes_text_frame.text = f"Check C17 in the {view} view."
    deck.save(root / "pair.pptx")
    for views in [("plan",), ("plan", "isometric")]:
        copy = trial(root, "pair.pptx", *views)
        for slide, view in zip(Presentation(copy).slides, before, strict=True):
            assert slide.shapes[0].image.blob == (after if view in views else before)[view]
            assert slide.notes_slide.notes_text_frame.text == f"Check C17 in the {view} view."
        saved = copy.read_bytes()
        trial(root, "pair.pptx", "plan", reject="new output")
        trial(root, copy.name, "plan", reject="unchanged")
        assert saved == copy.read_bytes()
        copy.unlink()

    # Roll back the entire selection if just the second picture is shared.
    page.shapes.add_picture(BytesIO(before["isometric"]), 30, 30)
    deck.save(root / "repeated.pptx")
    trial(root, "repeated.pptx", "plan", "isometric", reject="shared")
    doc.add_picture(BytesIO(before["plan"]))
    doc.save(root / "shared.docx")
    trial(root, "shared.docx", "plan", reject="shared")
    deck.slides[0].shapes.add_picture(BytesIO(before["isometric"]), 30, 30)
    deck.save(root / "shared.pptx")
    trial(root, "shared.pptx", "isometric", reject="shared")
    snapshot(root / "after", ["orange", "purple"], width=72)
    trial(root, "pair.pptx", "plan", reject="proportions")
    next((root / "after/upload").glob("*-plan.png")).write_bytes(b"modified")
    trial(root, "pair.pptx", "plan", reject="receipt")
    print("DOCX and PPTX: isolated refresh, two-view copy and conflict checks passed.")
