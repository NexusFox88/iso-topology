"""Copy only plain workflow blobs, without checking out the proposed tree."""
from pathlib import Path
import re
import subprocess
import sys


def git(*args):
    return subprocess.check_output(["git", *args])


revision, target = sys.argv[1:]
if not re.fullmatch("[0-9a-f]{40}", revision):
    raise SystemExit("Expected a commit SHA.")
out = Path(target)
out.mkdir()
size = 0
for entry in git("ls-tree", "--full-tree", "-lz", revision, ".github/workflows/").split(b"\0"):
    if not entry:
        continue
    attrs, name = entry.split(b"\t", 1)
    mode, kind, oid, length = attrs.split()
    if not re.fullmatch(rb"\.github/workflows/[a-zA-Z0-9_-][a-zA-Z0-9_.-]*\.ya?ml", name):
        continue
    if kind != b"blob" or mode not in (b"100644", b"100755"):
        raise SystemExit("Expected regular workflow files.")
    size += int(length)
    if size > 16 * 1024 * 1024 or int(length) > 1024 * 1024:
        raise SystemExit("Workflow size limit exceeded.")
    (out / name.decode().split("/")[-1]).write_bytes(git("cat-file", "blob", oid))
