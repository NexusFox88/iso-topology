"""Assemble one desktop exercise from the same build's tested artifacts."""
from hashlib import sha256
import json
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory
from zipfile import ZipFile, ZIP_DEFLATED, ZipInfo

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
SAMPLE = ROOT / "docs/assets/office-network"
INTEGRATIONS = ROOT / "integrations"


def digest(data):
    return sha256(data).hexdigest()


def output(*args):
    return subprocess.check_output(args, cwd=ROOT, text=True).strip()


def versions(dist, platform):
    approved = dist / "review/approved"
    receipt = json.loads((approved / "receipt.json").read_bytes())
    policy = (INTEGRATIONS / "test/c17.policy.json").read_bytes()
    views = {}
    for prefix, name in [("before", "before"), ("after", "office-network")]:
        key = digest((SAMPLE / f"{name}.isotopo.json").read_bytes())
        if key != receipt[prefix] or receipt["status"] != "pass":
            raise ValueError("Build the approved review from this checkout first.")
        views[key] = {v: digest((approved / f"{prefix}-{v}.svg").read_bytes())
                      for v in ("top", "iso")}
    return {
        "revision": output("git", "rev-parse", "HEAD"),
        "platform": platform,
        "desktopVSIX": json.loads((INTEGRATIONS / "vscode/package.json").read_bytes())["version"],
        "obsidian": json.loads((INTEGRATIONS / "obsidian/manifest.json").read_bytes())["version"],
        "cli": json.loads((ROOT / "distribution/release.json").read_bytes())["version"],
        "approved": receipt["after"],
        "policy": digest(policy),
        "views": views,
    }


def assemble(dist, tmp):
    platform = output("node", "-p", "process.platform+'-'+process.arch")
    target = "-".join(output("go", "env", "GOOS", "GOARCH").splitlines())
    if target == "darwin-arm64":
        platform = target
    exe = ".exe" if platform.startswith("win32-") else ""
    vsix = dist / f"vscode/iso-topology-{platform}.vsix"
    cursor = dist / f"office-cursor-{target}.zip"
    plugin = dist / "obsidian-install/iso-topology"
    meta = versions(dist, platform)
    archive = tmp / f"office-workflow-{target}.zip"
    notes = tmp / "notes"
    subprocess.run([sys.executable, INTEGRATIONS / "obsidian/examples.py", notes], check=True)
    checks = {}
    with ZipFile(archive, "w", ZIP_DEFLATED) as bundle, ZipFile(cursor) as mcp, ZipFile(vsix) as ide:
        def add(name, data, executable=False):
            entry = ZipInfo("Office C17/" + name)
            entry.external_attr = (0o100755 if executable else 0o100644) << 16
            bundle.writestr(entry, data, compress_type=ZIP_DEFLATED)
            checks[name] = digest(data)

        for name in mcp.namelist():
            if name in ("start.mjs", "START.md", "integrations/agent/setup-cursor.mjs"):
                continue
            if name.startswith(("docs/", "integrations/")) and mcp.read(name) != (ROOT / name).read_bytes():
                raise ValueError(f"Stale agent kit file: {name}")
            add(name, mcp.read(name), name == "bin/isotopo-mcp" + exe)
        if json.loads(ide.read("extension/package.json"))["version"] != meta["desktopVSIX"]:
            raise ValueError("VSIX version does not match this checkout.")
        if (plugin / "manifest.json").read_bytes() != (INTEGRATIONS / "obsidian/manifest.json").read_bytes():
            raise ValueError("Obsidian manifest does not match this checkout.")
        add(vsix.name, vsix.read_bytes())
        add("bin/isotopo" + exe, ide.read("extension/bin/isotopo" + exe), True)
        add("gitconfig", b"")
        add("office-ticket.zip", (dist / "office-ticket.zip").read_bytes())
        for name in ("main.js", "manifest.json", "styles.css"):
            add("template/.obsidian/plugins/iso-topology/" + name, (plugin / name).read_bytes())
        for name in ("Cable schedule.md", "Rack view.md", "Build 02.md"):
            body = (notes / name).read_text(encoding="utf8")
            add("template/" + name, body.replace("Network/office-network.", "Network/office.").encode())
        add("template/policy.json", (INTEGRATIONS / "test/c17.policy.json").read_bytes())
        for name in ("action/run.js", "action/check.js", "action/report.js", "sdk/index.js", "sdk/node.js", "sdk/targets.js"):
            add("integrations/" + name, (INTEGRATIONS / name).read_bytes())
        for name in ("page.html", "office.mjs"):
            add(name, (HERE / name).read_bytes())
        os_name, arch = platform.split("-")
        os_label = {"win32": "Windows", "linux": "Linux", "darwin": "macOS"}[os_name]
        page = (HERE / "START.html").read_text(encoding="utf8")
        for token, value in {
            "PLATFORM": f"{os_label} · {arch}", "SAVE": "⌘S" if platform.startswith("darwin-") else "Ctrl+S",
            "VSIX": vsix.name, "REV": meta["revision"][:7], "CODE": meta["desktopVSIX"],
            "OBSIDIAN": meta["obsidian"],
        }.items():
            page = page.replace(f"__{token}__", value)
        for view in ("iso", "top"):
            name = f"before-{view}.svg"
            add(name, (dist / "review/approved" / name).read_bytes())
        add("START.html", page.encode())
        add("versions.json", json.dumps(meta, indent=2).encode())
        add("SHA256SUMS", "".join(f"{checks[n]}  {n}\n" for n in sorted(checks)).encode())
    return archive


if __name__ == "__main__":
    dist = Path(sys.argv[1]).resolve()
    with TemporaryDirectory(dir=dist) as tmp:
        archive = assemble(dist, Path(tmp))
        check = [sys.executable, INTEGRATIONS / "test/workflow_kit.py", archive]
        if archive.name == "office-workflow-darwin-arm64.zip" and sys.platform.startswith("linux"):
            check.append("--inspect-mac")
        subprocess.run(check, check=True)
        dest = archive.replace(dist / archive.name)
        checksum = f"{digest(dest.read_bytes())}  {dest.name}"
        dest.with_suffix(".zip.sha256").write_text(checksum + "\n", encoding="ascii")
        print(checksum)
