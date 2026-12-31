"""Rasterize locally generated diagrams with their embedded face."""
from pathlib import Path
import base64
import re
import subprocess
import sys
import tempfile

source, target = sys.argv[1:]
text = Path(source).read_text()
with tempfile.TemporaryDirectory() as tmp:
    command = ["resvg", "--width", "1800"]
    for i, encoded in enumerate(re.findall(r"data:font/ttf;base64,([a-zA-Z0-9+/=]+)", text)):
        face = Path(tmp) / f"type-{i}.ttf"
        face.write_bytes(base64.b64decode(encoded, validate=True))
        command.extend(["--use-font-file", str(face)])
    copy = Path(tmp) / "image.svg"
    copy.write_text(re.sub(r"@font-face\{[^}]+\}", "", text))
    subprocess.run([*command, str(copy), target], check=True)
