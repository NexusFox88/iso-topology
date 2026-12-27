"""Bundle notices from the exact modules used by a local renderer build."""
import os
import shutil
import subprocess
import sys
from pathlib import Path
from tempfile import TemporaryDirectory


def go_license() -> Path:
    goroot = Path(subprocess.check_output(["go", "env", "GOROOT"], text=True).strip())
    return (goroot if (goroot / "LICENSE").exists() else goroot.parent) / "LICENSE"


def notices(out: Path, worker: bool, *, mcp: bool = False):
    env = dict(os.environ)
    if worker:
        env.update(GOOS="js", GOARCH="wasm")
    target = "./cmd/isotopo-worker" if worker else "./cmd/isotopo"
    if mcp:
        target = "./cmd/isotopo-mcp"
    template = "{{if .Module}}{{if not .Module.Main}}{{.Module.Path}}\t{{.Module.Version}}\t{{.Module.Dir}}{{end}}{{end}}"
    data = subprocess.check_output(["go", "list", "-deps", "-f", template, target], text=True, env=env)
    out.mkdir(parents=True, exist_ok=True)
    shutil.copyfile("LICENSE", out / "LICENSE")
    for file in ("Geist-OFL.txt", "forma-NOTICE.md", "forma.txt", "lobehub-icons.txt", "open-diagram.txt"):
        shutil.copyfile(Path("LICENSES") / file, out / file)

    contents = ["Go runtime", go_license().read_text(encoding="utf8")]
    for row in sorted(set(data.splitlines()) - {""}):
        module, version, path = row.split("\t")
        directory = Path(path)
        files = sorted(p for p in directory.iterdir()
                       if p.is_file() and p.stem.upper() in {"LICENSE", "NOTICE", "COPYING"})
        if not any(f.stem.upper() in {"LICENSE", "COPYING"} for f in files):
            raise ValueError("Missing license for " + module)
        if module == "oss.terrastruct.com/d2":
            files.append(directory / "d2renderers/d2fonts/NOTICE.txt")
        if module == "github.com/golang/freetype":
            files.extend(sorted((directory / "licenses").glob("*.txt")))
        contents.append(module + " " + version)
        if worker and module == "github.com/yuin/goldmark":
            contents.append("Browser build uses a bounded repetition expansion in extension/linkify.go.")
        for file in files:
            contents.append(file.read_text(encoding="latin1" if file.name == "ftl.txt" else "utf8"))
    (out / "DEPENDENCIES.txt").write_text("\n\n".join(contents), encoding="utf8")


def verify_worker(worker: Path):
    """Compare staged notices with the exact dependency set before packing."""
    if (worker / "LICENSES").is_symlink():
        raise ValueError("Expected a local LICENSES directory")
    with TemporaryDirectory() as tmp:
        expected = Path(tmp) / "LICENSES"
        notices(expected, True)
        files = {Path("LICENSES") / f.name: f for f in expected.iterdir()}
        goldmark = subprocess.check_output(
            ["go", "list", "-f", "{{.Dir}}", "github.com/yuin/goldmark/extension"], text=True
        ).strip()
        files[Path("go-LICENSE.txt")] = go_license()
        files[Path("goldmark-LICENSE.txt")] = Path(goldmark).parent / "LICENSE"
        for name, original in files.items():
            staged = worker / name
            if staged.is_symlink() or not staged.is_file() or staged.read_bytes() != original.read_bytes():
                raise ValueError(f"Rebuild worker notices. Missing or changed file: {name}")


if __name__ == "__main__":
    if "--verify-worker" in sys.argv:
        verify_worker(Path(sys.argv[1]))
    else:
        notices(Path(sys.argv[1]), "--worker" in sys.argv, mcp="--mcp" in sys.argv)
