"""Regenerate the two README views, or compare them without changing files."""

import argparse
import subprocess
import tempfile
from pathlib import Path


def update(root, check):
    project = root / "office.isotopo.json"
    images = root / "images"
    if project.is_symlink() or images.is_symlink():
        raise SystemExit("Use a project and image directory in this checkout.")
    with tempfile.TemporaryDirectory() as tmp:
        bundle = Path(tmp) / "render"
        subprocess.run(["isotopo", "bundle", project, bundle], check=True)
        stale = []
        for name in ("iso.svg", "top.svg"):
            image = images / name
            if image.is_symlink():
                raise SystemExit("Use ordinary SVG files in this checkout.")
            svg = (bundle / name).read_bytes()
            if image.is_file() and image.read_bytes() == svg:
                continue
            if check:
                stale.append(name)
            else:
                images.mkdir(exist_ok=True)
                image.write_bytes(svg)
        if stale:
            raise SystemExit(
                "Stale diagrams: " + ", ".join(stale) + ". Run python3 update.py."
            )


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    update(Path.cwd(), parser.parse_args().check)
