"""Build both Go workers with bounded regexp compilation depth for WebKit."""
import gzip
import os
from pathlib import Path
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory

ROOT = Path(__file__).resolve().parents[1]


def go(*args, **env):
    return subprocess.check_output(
        ["go", *args], cwd=ROOT, text=True, env={**os.environ, **env}
    ).strip()


def worker_module(tmp, out):
    # Go simplifies {1,256} to a deeply nested optional chain at init time.
    # WebKit workers exhaust their native stack in regexp/syntax.compiler.
    # All groups consume the same class, preserving the greedy 1..256 range.
    # Stage our pinned dependency privately. Never edit the Go module cache.
    module = "github.com/yuin/goldmark"
    original = Path(go("list", "-f", "{{.Dir}}", module + "/extension")).parent
    local = tmp / "goldmark"
    shutil.copytree(original, local)
    file = local / "extension/linkify.go"
    source = file.read_text(encoding="utf-8")
    char = r"[-a-zA-Z0-9@:%._\+~#=]"
    if source.count(char + "{1,256}") != 2:
        raise RuntimeError("Review the goldmark linkifier and retest WebKit before upgrading.")
    file.chmod(0o600)
    file.write_text(source.replace(char + "{1,256}", char + "{1,16}" + (char + "{0,16}") * 15), encoding="utf-8")
    shutil.copyfile(local / "LICENSE", out / "goldmark-LICENSE.txt")
    mod = tmp / "browser.mod"
    shutil.copyfile(ROOT / "go.mod", mod)
    shutil.copyfile(ROOT / "go.sum", mod.with_suffix(".sum"))
    go("mod", "edit", f"-modfile={mod}", f"-replace={module}={local}")
    return mod


def build(target, out):
    out.mkdir(parents=True, exist_ok=True)
    goroot = Path(go("env", "GOROOT"))
    shutil.copyfile(goroot / "lib/wasm/wasm_exec.js", out / "wasm_exec.js")
    license_dir = goroot if (goroot / "LICENSE").exists() else goroot.parent
    shutil.copyfile(license_dir / "LICENSE", out / "go-LICENSE.txt")
    with TemporaryDirectory() as tmp:
        mod = worker_module(Path(tmp), out)
        for name, tags in (("lite", "playgroundlite"), ("engine", "")):
            wasm = out / (name + ".wasm")
            go("build", "-trimpath", f"-tags={tags}", "-ldflags=-s -w",
               f"-modfile={mod}", "-o", str(wasm), target, GOOS="js", GOARCH="wasm")
            with open(str(wasm) + ".gz", "wb") as file:
                with gzip.GzipFile(filename="", fileobj=file, mode="wb", mtime=0) as stream:
                    stream.write(wasm.read_bytes())


if __name__ == "__main__":
    build(sys.argv[1], Path(sys.argv[2]).resolve())
