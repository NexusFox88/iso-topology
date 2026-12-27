"""Build and exercise the Office kit for the local desktop platform."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory
from zipfile import ZipFile, ZIP_DEFLATED

ROOT = Path(__file__).resolve().parents[2]
SAMPLE = Path("docs/assets/office-network")
AGENT = Path("integrations/agent")


def exercise(archive, work, binary):
    # Test the actual archive with no checkout as the working directory.
    with ZipFile(archive) as bundle:
        bundle.extractall(work)
    # Python's zipfile drops executable bits on extraction.
    if os.name != "nt":
        (work / binary).chmod(0o755)
    subprocess.run(["node", "start.mjs"], cwd=work, check=True)
    office = work / "Office-C17"
    settings = json.loads((office / ".cursor/mcp.json").read_bytes())
    server = settings["mcpServers"]["office-c17"]
    if Path(server["env"]["ISOTOPO_MCP_BINARY"]) != (work / binary).resolve():
        raise ValueError("The workspace must use the bundled executable.")
    if (office / "proposal").exists():
        raise ValueError("The sample must start without a proposal.")
    requests = [
        ("initialize", {"protocolVersion": "2025-06-18"}),
        ("tools/list", {}),
        ("tools/call", {"name": "read_ticket", "arguments": {}}),
        ("tools/call", {"name": "preview_ticket", "arguments": {"ticket": "C17"}}),
    ]
    messages = "".join(
        json.dumps(dict(jsonrpc="2.0", id=i, method=method, params=params)) + "\n"
        for i, (method, params) in enumerate(requests, 1)
    )
    replies = subprocess.check_output(
        [server["command"], *server["args"]], input=messages.encode(), timeout=90,
        cwd=office, env={**os.environ, **server["env"]},
    )
    _, listed, read, preview = [json.loads(line)["result"] for line in replies.splitlines()]
    if [tool["name"] for tool in listed["tools"]] != ["read_ticket", "preview_ticket"]:
        raise ValueError("Unexpected Office tools")
    if read["isError"] or preview["isError"]:
        raise ValueError(preview["content"][0]["text"])
    receipt = json.loads(preview["content"][0]["text"])
    if receipt["status"] != "pending-review" or receipt["unchanged"] != 8 or receipt["moved"]:
        raise ValueError("Unexpected cable change")
    for name, reference in [
        ("office.isotopo.json", "before.isotopo.json"),
        ("proposal/candidate.isotopo.json", "office-network.isotopo.json"),
        ("proposal/plan.svg", "office-network-flat.svg"),
        ("proposal/isometric.svg", "office-network.svg"),
    ]:
        if (office / name).read_bytes() != (ROOT / SAMPLE / reference).read_bytes():
            raise ValueError("Unexpected file: " + name)
    for link in ("review", "replay"):
        if not (office / receipt[link]).is_file():
            raise ValueError("Missing offline page: " + link)


def build():
    platform, arch = subprocess.check_output(
        ["go", "env", "GOOS", "GOARCH"], text=True, cwd=ROOT,
    ).splitlines()
    binary = Path("bin") / ("isotopo-mcp.exe" if platform == "windows" else "isotopo-mcp")
    dist = ROOT / "dist"
    dist.mkdir(exist_ok=True)
    with TemporaryDirectory(dir=dist) as tmp:
        stage = Path(tmp) / "kit"
        (stage / "bin").mkdir(parents=True)
        subprocess.run([
            "go", "build", "-trimpath", "-ldflags=-s -w", "-o", stage / binary, "./cmd/isotopo-mcp",
        ], cwd=ROOT, check=True)
        subprocess.run([sys.executable, "integrations/notices.py", stage / "LICENSES", "--mcp"],
                       cwd=ROOT, check=True)
        for path in [
            SAMPLE / "before.isotopo.json", SAMPLE / "ticket.json", Path("LICENSE"),
            Path("integrations/sdk/project.js"),
            *(AGENT / f for f in ("c17.mjs", "views.mjs", "stdio.mjs", "lab.mjs", "setup-cursor.mjs")),
        ]:
            (stage / path).parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(ROOT / path, stage / path)
        (stage / "package.json").write_text('{"private":true,"type":"module"}\n', encoding="utf8")
        for f in ("start.mjs", "START.md"):
            shutil.copyfile(ROOT / AGENT / "kit" / f, stage / f)
        archive = Path(tmp) / f"office-cursor-{platform}-{arch}.zip"
        with ZipFile(archive, "w", ZIP_DEFLATED) as bundle:
            for f in sorted(stage.rglob("*")):
                if f.is_file():
                    bundle.write(f, f.relative_to(stage))
        exercise(archive, Path(tmp) / "Office kit", binary)
        digest = hashlib.sha256(archive.read_bytes()).hexdigest()
        archive.replace(dist / archive.name)
        print(f"{digest}  {archive.name}")


if __name__ == "__main__":
    build()
