"""Rebuild shipped worker bytes in a second, unrelated staging directory."""
import gzip
import os
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory


def verify(target, first):
    with TemporaryDirectory(prefix="iso worker ") as tmp:
        second = Path(tmp).resolve() / "output"
        checkout = Path.cwd()
        if os.name == "posix":
            alias = Path(tmp) / "linked checkout"
            alias.symlink_to(checkout, target_is_directory=True)
            checkout = alias
        subprocess.run(
            [sys.executable, "scripts/build-browser-engines.py", target, second],
            check=True, cwd=checkout,
            env={**os.environ, "PWD": str(checkout), "TMPDIR": tmp, "TEMP": tmp, "TMP": tmp},
        )
        for name in ("lite.wasm", "engine.wasm"):
            raw = (second / name).read_bytes()
            if not raw.startswith(b"\x00asm") or os.fsencode(tmp) in raw:
                raise ValueError(f"{name} is invalid or includes a local build path")
            if gzip.decompress((second / (name + ".gz")).read_bytes()) != raw:
                raise ValueError(f"{name} differs from its compressed payload")
            for file in (name, name + ".gz"):
                if (first / file).read_bytes() != (second / file).read_bytes():
                    raise ValueError(f"{file} differs between builds of {target}")
        print(f"{target} repeated build matched both workers and their gzip files")


if __name__ == "__main__":
    verify(sys.argv[1], Path(sys.argv[2]))
