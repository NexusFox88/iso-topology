"""Build the editable service map and its byte-reproducible Pages download."""

from pathlib import Path
import shutil
import subprocess
import tempfile
import zipfile


EXAMPLE = Path(__file__).resolve().parent
ROOT = EXAMPLE.parents[2]


def build(output):
    output.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        design = Path(tmp) / "design"
        site = Path(tmp) / "service-map"
        subprocess.run(["go", "run", "./cmd/isotopo", "design", "--reading-views",
                        "--width", "1040", str(EXAMPLE / "service.yaml"), str(design)],
                       cwd=ROOT, check=True)
        subprocess.run(["node", str(EXAMPLE / "build.mjs"), str(design), str(site)],
                       cwd=ROOT, check=True)
        # Package only freshly generated files. Stable paths, timestamps and
        # permissions let a separate checkout verify the complete download.
        with zipfile.ZipFile(output / "service-map.zip", "w") as archive:
            for file in sorted(site.rglob("*")):
                if file.is_file():
                    info = zipfile.ZipInfo(file.relative_to(tmp).as_posix())
                    info.create_system = 3
                    info.external_attr = 0o100644 << 16
                    archive.writestr(info, file.read_bytes())
        shutil.copytree(site, output / site.name, dirs_exist_ok=True)


if __name__ == "__main__":
    build(ROOT / "dist/playground")
