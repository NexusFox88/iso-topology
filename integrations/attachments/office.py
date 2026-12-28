"""Refresh unchanged diagram PNGs in a new copy of a trusted DOCX or PPTX."""

import argparse
from hashlib import sha256
import json
import os
from pathlib import Path, PurePosixPath
import posixpath
import re
import struct
from tempfile import TemporaryDirectory
from urllib.parse import unquote
import xml.etree.ElementTree as ET
from zipfile import BadZipFile, ZipFile

VIEWS = ("plan", "isometric")
EMBED = "{http://schemas.openxmlformats.org/officeDocument/2006/relationships}embed"
BLIP = "{http://schemas.openxmlformats.org/drawingml/2006/main}blip"


def snapshot(folder):
    receipt = json.loads((folder / "receipt.json").read_text(encoding="utf-8"))
    key = receipt["key"]
    if (
        receipt["version"] != 1
        or not re.fullmatch("[a-f0-9]{12}", key)
        or not re.fullmatch("[a-f0-9]{64}", receipt["revision"])
    ):
        raise ValueError("Invalid attachment receipt.")
    images = {}
    for view in VIEWS:
        data = (folder / "upload" / f"diagram-{key}-{view}.png").read_bytes()
        if (
            sha256(data).hexdigest() != receipt["images"][view]
            or data[:8] != b"\x89PNG\r\n\x1a\n"
            or data[12:16] != b"IHDR"
            or len(data) < 24
        ):
            raise ValueError(f"Check the {view} PNG against its original receipt.")
        images[view] = data
    return key, images


def aspect(data):
    width, height = struct.unpack_from(">II", data, 16)
    if not width or not height:
        raise ValueError("Invalid PNG dimensions.")
    return width / height


def owner(archive, media):
    # Office may reuse one media part across several slides, or one relationship
    # across several pictures on a slide. Replacing that part would change all.
    references = []
    for name in archive.namelist():
        if not name.endswith(".rels"):
            continue
        rels = PurePosixPath(name)
        part = rels.parent.parent / rels.name[:-5]
        for rel in ET.fromstring(archive.read(name)):
            if rel.get("TargetMode") == "External":
                continue
            path = posixpath.normpath(
                posixpath.join("/", str(part.parent), unquote(rel.attrib["Target"]))
            )
            if path.lstrip("/").casefold() == media.casefold():
                references.append((str(part), rel.attrib["Id"]))
    if len(references) != 1:
        raise ValueError("Missing or shared picture. Replace it manually.")
    name, rid = references[0]
    if not re.fullmatch(r"word/document\.xml|ppt/slides/slide[0-9]+\.xml", name):
        raise ValueError("Only pictures in the document body or on a slide can be refreshed.")
    xml = ET.fromstring(archive.read(name))
    uses = [
        (el.tag, key)
        for el in xml.iter()
        for key, value in el.items()
        if value == rid
    ]
    if uses != [(BLIP, EMBED)]:
        raise ValueError("Expected one embedded picture. Replace shared pictures manually.")
    return name


def refresh(source, target, before, after, views):
    kind = source.suffix.lower()
    if kind not in (".pptx", ".docx") or target.suffix.lower() != kind:
        raise ValueError("Use the same DOCX or PPTX extension for both files.")
    if target.exists():
        raise FileExistsError("Choose a new output filename.")
    key, previous = snapshot(before)
    next_key, current = snapshot(after)
    if key != next_key:
        raise ValueError("Choose two revisions from the same attachment series.")
    media = "word/media/" if kind == ".docx" else "ppt/media/"
    changes = {}
    with ZipFile(source) as package:
        names = package.namelist()
        if (
            len(set(name.casefold() for name in names)) != len(names)
            or any(name.lower().startswith("_xmlsignatures/") for name in names)
            or sum(item.file_size for item in package.infolist()) > 128 * 1024**2
        ):
            raise ValueError("Use an unsigned document under 128 MiB expanded with unique parts.")
        for view in views:
            old, new = previous[view], current[view]
            if abs(aspect(new) / aspect(old) - 1) > 0.01:
                raise ValueError(f"The {view} proportions changed. Place a new picture manually.")
            matches = [
                n for n in names
                if n.startswith(media) and n.lower().endswith(".png")
                and package.read(n) == old
            ]
            if len(matches) != 1 or matches[0] in changes:
                raise ValueError(f"Expected one unchanged {view} PNG. Check the original export.")
            part = matches[0]
            changes[part] = new
            print(f"{view}: {owner(package, part)}")
        with TemporaryDirectory(dir=target.parent) as folder:
            staged = Path(folder) / "copy.zip"
            with ZipFile(staged, "w") as output:
                output.comment = package.comment
                for info in package.infolist():
                    name = info.filename
                    data = changes[name] if name in changes else package.read(info)
                    output.writestr(name, data, compress_type=info.compress_type)
            # Publish only the completed copy. An existing target always wins.
            staged.chmod(0o600)
            os.link(staged, target)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    for arg in ("source", "target", "before", "after"):
        parser.add_argument(arg, type=Path)
    parser.add_argument("--view", choices=VIEWS, action="append", required=True, dest="views")
    args = parser.parse_args()
    try:
        refresh(**vars(args))
    except (BadZipFile, KeyError, ValueError, TypeError, OSError, ET.ParseError) as error:
        parser.exit(1, f"Could not refresh the copy. {error}\n")
    print(f"Created {args.target.name}. Review it before sharing.")
