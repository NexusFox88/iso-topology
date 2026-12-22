"""Build the downloadable lab or check the contents of an existing archive."""
import argparse
from pathlib import Path
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

HERE = Path(__file__).resolve().parent
ASSETS = HERE.parents[1] / "docs/assets"
BUNDLE = ASSETS / "labs/kite-v1.zip"


def files():
    for name in ["README.md", "brief.md", "network.yaml", "embed.py"]:
        yield name, (HERE / name).read_bytes()
    for mark in sorted((HERE / "brand").glob("*.svg")):
        yield "brand/" + mark.name, mark.read_bytes()
    for name in ["draft.isotopo.json", "kite.isotopo.json", "draft.svg", "kite.svg"]:
        yield name, (ASSETS / "kite" / name).read_bytes()
    yield "LICENSE", (HERE.parents[1] / "LICENSE").read_bytes()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--write", action="store_true")
    if parser.parse_args().write:
        with ZipFile(BUNDLE, "w") as archive:
            for name, data in files():
                archive.writestr(ZipInfo(name), data, compress_type=ZIP_DEFLATED)
    with ZipFile(BUNDLE) as archive:
        assert archive.namelist() == [name for name, _ in files()]
        for name, data in files():
            assert archive.read(name) == data, f"stale Kite lab file: {name}"
