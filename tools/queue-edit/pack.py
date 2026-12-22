"""Build the updated routing exercise without altering the published v1."""

import argparse
import hashlib
import io
import zipfile
from pathlib import Path

folder = Path(__file__).resolve().parents[2] / "docs/assets"
bundle = folder / "labs/queue-v3.zip"
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--write", action="store_true")
opts = parser.parse_args()
files = {}
with zipfile.ZipFile(folder / "labs/queue-v2.zip") as previous:
    for name in previous.namelist():
        if name == "SHA256SUMS":
            continue
        file = folder / "articles/queue-edit" / name
        files[name] = file.read_bytes() if file.exists() else previous.read(name)
files["check.py"] = Path(__file__).with_name("check.py").read_bytes()
files["README.md"] = files["README.md"].replace(b"Fixture v2", b"Fixture v3") + (
    b"\nRun python3 check.py to review the supplied pair. The script checks saved "
    b"positions before rendering, then checks the rendered edges and layout. "
    b"Exit 1 means the review failed.\n"
)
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
