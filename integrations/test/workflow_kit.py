"""Test the shipped ZIP, including Git history, not the assembly directory."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory
from zipfile import ZipFile

SAMPLE = Path(__file__).resolve().parents[2] / "docs/assets/office-network"


def unpack(archive, folder):
    kit = folder / "Office C17"
    with ZipFile(archive) as bundle:
        for name in ("Office C17/bin/isotopo", "Office C17/bin/isotopo-mcp"):
            if name in bundle.namelist() and not (bundle.getinfo(name).external_attr >> 16) & 0o100:
                raise ValueError(f"Missing executable bit: {name}")
        bundle.extractall(folder)
    for line in (kit / "SHA256SUMS").read_text().splitlines():
        sha, path = line.split("  ", 1)
        assert hashlib.sha256((kit / path).read_bytes()).hexdigest() == sha
    if os.name != "nt":
        for tool in (kit / "bin").iterdir():
            tool.chmod(0o755)
    meta = json.loads((kit / "versions.json").read_bytes())
    guide = (kit / "START.html").read_text(encoding="utf8")
    assert "Preview with Source" in guide and "Preview change" in guide and "__" not in guide
    plugin = kit / "template/.obsidian/plugins/iso-topology"
    assert json.loads((plugin / "manifest.json").read_bytes())["version"] == meta["obsidian"]
    script = (plugin / "main.js").read_bytes()
    for action in ("Compare changes", "Save a copy", "Open latest"):
        assert guide.count(f"<b>{action}</b>") == 2 and action.encode() in script, action
    assert next(kit.glob("*.vsix")).name in guide
    assert meta["desktopVSIX"] in guide and meta["obsidian"] in guide
    return kit, meta


def inspect_mac(kit, meta):
    """Inspect the bundled tools on Linux without trying to launch macOS executables."""
    if meta["platform"] != "darwin-arm64":
        raise ValueError("Expected the Apple Silicon kit")
    for tool in ("isotopo", "isotopo-mcp"):
        binary = kit / "bin" / tool
        # Little-endian Mach-O 64, CPU_TYPE_ARM64. Check the actual header as well as Go's build info.
        with binary.open("rb") as source:
            if source.read(8) != bytes.fromhex("cf fa ed fe 0c 00 00 01"):
                raise ValueError(f"Expected an arm64 Mach-O executable: {tool}")
        build = subprocess.check_output(["go", "version", "-m", binary], text=True).splitlines()
        fields = {line.strip() for line in build}
        required = {"path\tgithub.com/NexusFox88/iso-topology/cmd/" + tool,
                    "build\tGOOS=darwin", "build\tGOARCH=arm64", "build\tCGO_ENABLED=0"}
        if not required.issubset(fields):
            raise ValueError(f"Wrong executable in the Mac kit: {tool}")
    vsix = kit / "iso-topology-darwin-arm64.vsix"
    with ZipFile(vsix) as ide:
        if not (ide.getinfo("extension/bin/isotopo").external_attr >> 16) & 0o100:
            raise ValueError("The VSIX renderer must be executable")
        if ide.read("extension/bin/isotopo") != (kit / "bin/isotopo").read_bytes():
            raise ValueError("VSIX and Office CLI differ")
    print("Verified Apple Silicon package contents. Native execution requires a Mac.")


def exercise(kit, meta):
    renderer = kit / "bin" / ("isotopo.exe" if os.name == "nt" else "isotopo")
    actual = subprocess.check_output([renderer, "version"], text=True).strip()
    if actual != "isotopo " + meta["cli"]:
        raise ValueError(f"Office CLI version mismatch: expected {meta['cli']}, got {actual}")
    vault = kit / "Office"
    project = vault / "Network/office.isotopo.json"
    candidate = project.parent / "proposal/candidate.isotopo.json"
    original = (SAMPLE / "before.isotopo.json").read_bytes()
    approved = (SAMPLE / "office-network.isotopo.json").read_bytes()
    assert not vault.exists() and not candidate.exists()

    def run(command, status=0):
        result = subprocess.run(["node", "office.mjs", command], cwd=kit, capture_output=True, timeout=90)
        if result.returncode != status:
            milestones = [vault, vault / "Cable schedule.md", project, vault / ".git",
                          vault / ".git/index", vault / ".git/refs/heads/main", kit / "Current.html"]
            reached = [file.relative_to(kit).as_posix() for file in milestones if file.exists()]
            raise AssertionError((command, result.returncode, reached, result.stdout, result.stderr))
        print(command, result.returncode)

    def git(*args):
        return subprocess.check_output(["git", *args], cwd=vault, text=True).strip()

    def snapshot(label, expected):
        revision = git("rev-parse", "HEAD")
        site = kit / f"Site-{label}-{revision[:8]}"
        assert site.name + "/index.html" in (kit / "Current.html").read_text(encoding="utf8")
        assert revision in (site / "index.html").read_text(encoding="utf8")
        assert project.read_bytes() == (site / project.name).read_bytes() == expected
        key = hashlib.sha256(expected).hexdigest()
        for view in ("top", "iso"):
            assert hashlib.sha256((site / (view + ".svg")).read_bytes()).hexdigest() == meta["views"][key][view]
        return revision, {p: p.read_bytes() for p in site.iterdir()}

    # Git must ignore an unrelated HOME config, including on Git for Windows.
    assert (kit / "gitconfig").read_bytes() == b""
    unrelated = kit / ".gitconfig"
    unrelated.write_bytes(b"[invalid")
    if os.name != "nt":
        unsafe = kit / "template" / "linked.md"
        unsafe.symlink_to(unrelated)
        run("start", 2)
        assert not (vault / unsafe.name).exists() and not (vault / unsafe.name).is_symlink()
        unsafe.unlink()
        shutil.rmtree(vault)
    run("start")
    assert unrelated.read_bytes() == b"[invalid"
    unrelated.unlink()
    # A relocated worktree must still be rejected even when .git is present.
    git("config", "--local", "core.worktree", str(kit))
    try:
        run("publish", 2)
    finally:
        git("config", "--local", "--unset", "core.worktree")
    base, before = snapshot("A08", original)
    run("start", 2)
    assert not git("remote") and not (vault / ".obsidian/community-plugins.json").exists()
    notes = {n: n.read_bytes() for n in vault.glob("*.md")}
    assert len(notes) == 3 and all(b"Network/office.isotopo.json" in n for n in notes.values())
    # The optional agent connects only to this folder. Do not start a client.
    config = project.parent / ".cursor/mcp.json"
    assert not config.exists()
    run("cursor")
    server = json.loads(config.read_bytes())["mcpServers"]["office-c17"]
    assert server["args"][-2] == "--guided"
    assert Path(server["args"][-1]).samefile(project.parent)
    assert Path(server["env"]["ISOTOPO_MCP_BINARY"]).parent.samefile(kit / "bin")
    run("cursor", 2)
    run("propose")
    assert candidate.read_bytes() == approved
    run("propose", 2)
    run("mistake", 1)
    run("review")
    for prefix, verdict in [("B07", "violation"), ("Review", "pass")]:
        report = next(kit.glob(prefix + "-*"))
        r = json.loads((report / "receipt.json").read_bytes())
        assert r["base"] == base and r["endpointStatus"] == "pass" and r["status"] == verdict
        assert r["unchanged"] == 8 and r["moved"] == 0 and (report / "player.html").is_file()
    assert candidate.read_bytes() == approved and project.read_bytes() == original
    candidate.write_bytes(approved.replace("C17 · B08".encode(), "C17 · B07".encode()))
    run("accept", 1)
    candidate.write_bytes(approved)
    note = next(iter(notes))
    note.write_bytes(notes[note] + b"\nLocal edit\n")
    run("accept", 2)
    assert note.read_bytes() == notes[note] + b"\nLocal edit\n" and git("rev-parse", "HEAD") == base
    note.write_bytes(notes[note])
    run("accept")
    head, after = snapshot("B08", approved)
    assert git("rev-parse", "HEAD^") == base
    run("publish")
    link = kit / "Current.html"
    saved = link.read_bytes()
    link.write_bytes(b"custom")
    run("publish", 2)
    assert link.read_bytes() == b"custom"
    link.write_bytes(saved)
    project.write_bytes(approved + b"\n")
    run("rollback", 2)
    assert project.read_bytes() == approved + b"\n" and git("rev-parse", "HEAD") == head
    project.write_bytes(approved)
    run("rollback")
    last, _ = snapshot("A08", original)
    assert git("rev-parse", "HEAD^") == head and last != base
    run("rollback", 2)
    assert not git("status", "--porcelain")
    for files in (notes, before, after):
        assert all(p.read_bytes() == data for p, data in files.items())
    print("Verified A08 -> B08 -> A08, both views, all notes and previous snapshots.")


if __name__ == "__main__":
    with TemporaryDirectory(prefix="Office 机房 ") as directory:
        kit, meta = unpack(Path(sys.argv[1]), Path(directory))
        if sys.argv[2:] == ["--inspect-mac"]:
            inspect_mac(kit, meta)
        else:
            exercise(kit, meta)
