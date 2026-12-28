"""A staged worker must carry its own complete, matching license and WASM files."""

from pathlib import Path
from shutil import copytree
from subprocess import run
from tempfile import TemporaryDirectory
import sys

worker = Path(sys.argv[1]).resolve()
with TemporaryDirectory(prefix="SDK input ") as temp:
    root = Path(temp)
    staged = root / "renderer"
    copytree(worker, staged)
    output = root / "kit"

    def reject(path, replacement, expected):
        original = path.read_bytes()
        path.write_bytes(replacement)
        result = run(
            ["node", "integrations/distribution/package.mjs", staged, output],
            text=True,
            capture_output=True,
        )
        assert result.returncode != 0 and expected in result.stderr, result.stderr
        assert not output.exists(), "Invalid build left an installable kit"
        path.write_bytes(original)

    reject(staged / "LICENSES/Geist-OFL.txt", b"TODO", "Geist-OFL.txt")
    reject(staged / "LICENSES/DEPENDENCIES.txt", b"old", "DEPENDENCIES.txt")
    reject(
        staged / "engine.wasm.gz",
        (staged / "lite.wasm.gz").read_bytes(),
        "Mismatched compressed worker",
    )
    print("Rejected two incorrect notices and a mixed WASM pair before packaging.")
