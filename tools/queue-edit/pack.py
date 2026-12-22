"""Build the updated routing exercise without altering the published v1."""

import argparse
import hashlib
import io
import zipfile
from pathlib import Path

folder = Path(__file__).resolve().parents[2] / "docs/assets"
bundle = folder / "labs/queue-v2.zip"
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--write", action="store_true")
opts = parser.parse_args()
files = {}
with zipfile.ZipFile(folder / "labs/queue-v1.zip") as previous:
    for name in previous.namelist():
        if name == "SHA256SUMS":
            continue
        file = folder / "articles/queue-edit" / name
        files[name] = file.read_bytes() if file.exists() else previous.read(name)
files["README.md"] = files["README.md"].replace(b"Fixture v1", b"Fixture v2")
files["SHA256SUMS"] = "".join(
    f"{hashlib.sha256(raw).hexdigest()}  {name}\n"
    for name, raw in sorted(files.items())
).encode()
result = io.BytesIO()
with zipfile.ZipFile(result, "w") as archive:
    for name, raw in sorted(files.items()):
        archive.writestr(zipfile.ZipInfo(name), raw, compress_type=zipfile.ZIP_DEFLATED)
if opts.write:
    bundle.write_bytes(result.getvalue())
with zipfile.ZipFile(bundle) as archive:
    assert {f: archive.read(f) for f in archive.namelist()} == files
