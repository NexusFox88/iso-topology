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


def build_reader(dist):
    """The read-only download has no editor, native executable or auto-start configuration."""
    with TemporaryDirectory(dir=dist) as tmp:
        archive = Path(tmp) / "office-ticket.zip"
        with ZipFile(archive, "w", ZIP_DEFLATED) as bundle:
            for item in ("lab.mjs", "ticket.mjs", "copilot.json"):
                bundle.write(ROOT / AGENT / item, AGENT / item)
            bundle.write(ROOT / "LICENSE", "LICENSE")
            bundle.write(ROOT / SAMPLE / "ticket.json", SAMPLE / "ticket.json")
            bundle.write(ROOT / SAMPLE / "office-network-flat.png", "office-plan.png")
            bundle.write(ROOT / SAMPLE / "office-network.png", "office-racks.png")
            bundle.write(ROOT / AGENT / "kit/ticket.html", "START.html")

        work = Path(tmp) / "Office ticket"
        with ZipFile(archive) as bundle:
            bundle.extractall(work)
        config = json.loads((work / AGENT / "copilot.json").read_bytes())
        server = config["mcpServers"]["office-ticket"]
        text = subprocess.check_output(["node", AGENT / "ticket.mjs"], cwd=work, timeout=15)
        requests = [
            ("initialize", {"protocolVersion": "2025-06-18"}),
            ("tools/list", {}),
            ("tools/call", {"name": "read_ticket", "arguments": {}}),
            ("tools/call", {"name": "preview_ticket", "arguments": {"ticket": "C17"}}),
        ]
        _, listed, read, denied = exchange(work, [server["command"], *server["args"]], requests)
        if [tool["name"] for tool in listed["tools"]] != ["read_ticket"] or not denied["isError"]:
            raise ValueError("The ticket reader must reject edits.")
        ticket = json.loads(read["content"][0]["text"])
        if ticket["requestedLabel"].encode() not in text or len(ticket["keepStorageLinks"]) != 2:
            raise ValueError("The offline ticket must match the reader.")
        archive.replace(dist / archive.name)


def exchange(work, command, requests, env=None):
    messages = "".join(
        json.dumps(dict(jsonrpc="2.0", id=i, method=method, params=params)) + "\n"
        for i, (method, params) in enumerate(requests, 1)
    )
    replies = subprocess.check_output(
        command, input=messages.encode(), timeout=90, cwd=work, env=env,
    )
    return [json.loads(line)["result"] for line in replies.splitlines()]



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
    _, listed, read, preview = exchange(
        office, [server["command"], *server["args"]], requests, {**os.environ, **server["env"]},
    )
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
    dist = ROOT / "dist"
    dist.mkdir(exist_ok=True)
    build_reader(dist)
    if sys.argv[1:] == ["--ticket-only"]:
        return
    platform, arch = subprocess.check_output(
        ["go", "env", "GOOS", "GOARCH"], text=True, cwd=ROOT,
    ).splitlines()
    binary = Path("bin") / ("isotopo-mcp.exe" if platform == "windows" else "isotopo-mcp")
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
            *(AGENT / f for f in ("c17.mjs", "views.mjs", "stdio.mjs", "lab.mjs", "ticket.mjs", "setup-cursor.mjs")),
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
        if sys.platform.startswith("linux") and (platform, arch) == ("darwin", "arm64"):
            # The Office package verifier checks these bytes. Don't execute a Mac binary on Linux.
            print("Cross-built Cursor server for Apple Silicon. No native execution on Linux.")
        else:
            exercise(archive, Path(tmp) / "Office kit", binary)
        digest = hashlib.sha256(archive.read_bytes()).hexdigest()
        archive.replace(dist / archive.name)
        print(f"{digest}  {archive.name}")


if __name__ == "__main__":
    build()
