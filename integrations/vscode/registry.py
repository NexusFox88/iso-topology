"""Publish checked desktop artifacts or independently audit an exact public version."""
import argparse
from hashlib import sha256
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import time
from urllib.parse import urlsplit
from xml.etree import ElementTree
from zipfile import ZipFile

from check_package import check_channel

ROOT = Path(__file__).resolve().parents[2]
DESKTOP = ROOT / "integrations/vscode"
TARGETS = ("darwin-arm64", "linux-x64", "win32-x64")
STORES = ("marketplace", "open-vsx")


def manifest_version(version):
    manifest = json.loads((DESKTOP / "package.json").read_bytes())
    if (manifest["publisher"], manifest["name"]) != ("NexusFox88", "iso-topology"):
        raise ValueError("Unexpected extension identity")
    if version != manifest["version"] or not re.fullmatch(r"\d+\.\d+\.\d+", version):
        raise ValueError("Expected the exact stable version in integrations/vscode/package.json")


def package_name(target):
    return f"iso-topology-{target}.vsix"


def validate(path, version, target, digest):
    if sha256(path.read_bytes()).hexdigest() != digest:
        raise ValueError(f"Checksum mismatch for {path}")
    with ZipFile(path) as archive:
        meta = ElementTree.fromstring(archive.read("extension.vsixmanifest"))
        check_channel(meta, "stable")
        identity = meta.find(".//{*}Identity")
        expected = dict(TargetPlatform=target, Publisher="NexusFox88", Id="iso-topology", Version=version)
        if identity is None or any(identity.get(k) != v for k, v in expected.items()):
            raise ValueError("Wrong platform, publisher, name or version")
        pkg = json.loads(archive.read("extension/package.json"))
        if (pkg["publisher"], pkg["name"], pkg["version"]) != ("NexusFox88", "iso-topology", version):
            raise ValueError("Wrong package.json identity")
        if len(archive.namelist()) != len(set(archive.namelist())):
            raise ValueError("Duplicate archive entries")


def fetch(store, version, target, output):
    if store == "marketplace":
        url = ("https://marketplace.visualstudio.com/_apis/public/gallery/publishers/"
               f"NexusFox88/vsextensions/iso-topology/{version}/vspackage?targetPlatform={target}")
    else:
        endpoint = f"https://open-vsx.org/api/NexusFox88/iso-topology/{target}/{version}"
        if not request(endpoint, output):
            return False
        data = json.loads(output.read_bytes())
        if (data["namespace"], data["name"], data["version"], data["targetPlatform"]) != (
                "NexusFox88", "iso-topology", version, target):
            raise ValueError("Wrong Open VSX metadata")
        url = data["files"]["download"]
        if urlsplit(url).hostname != "open-vsx.org":
            raise ValueError("Unexpected Open VSX download host")
        if not request(url, output):
            raise RuntimeError("Listed Open VSX package is unavailable")
        return True
    return request(url, output)


def request(url, output):
    # Never interpret auth, rate limits or connectivity failures as a missing version.
    status = subprocess.check_output([
        "curl", "-q", "--proto", "=https", "-sSL", "--compressed", "--retry", "2",
        "--max-time", "90", "-o", output, "-w", "%{http_code}", url
    ], text=True)
    if status == "404":
        output.unlink(missing_ok=True)
        return False
    if status != "200":
        raise RuntimeError(f"Registry returned HTTP {status} for {output.name}")
    return True


def upload(store, path):
    cli = ROOT / "integrations/node_modules/.bin"
    command = ([cli / "vsce", "publish", "--oidc"] if store == "marketplace" else
               [cli / "ovsx", "publish", "--trusted-publishing"])
    subprocess.run([*command, "--packagePath", path.resolve()], check=True, cwd=DESKTOP)


def run(mode, store, version, directory, wait):
    manifest_version(version)
    receipt = ROOT / f"distribution/vscode/{version}.sha256"
    if mode == "publish" and (receipt.exists() or os.getenv("GITHUB_REPOSITORY") != "NexusFox88/iso-topology"
                              or os.getenv("GITHUB_REF") != "refs/heads/main"
                              or os.getenv("GITHUB_EVENT_NAME") != "workflow_dispatch"
                              or not os.getenv("ACTIONS_ID_TOKEN_REQUEST_URL")):
        raise ValueError("Publishing requires an unreleased version and the main release workflow")
    if mode == "audit" and receipt.exists():
        lines = receipt.read_text().splitlines()
    else:
        lines = [(directory / (package_name(t) + ".sha256")).read_text().strip() for t in TARGETS]
    digests = {name: digest for digest, name in (line.split() for line in lines)}
    if len(lines) != len(TARGETS) or set(digests) != set(map(package_name, TARGETS)):
        raise ValueError("Expected exactly one checksum per desktop target")
    if mode != "audit":
        for target in TARGETS:
            name = package_name(target)
            validate(directory / name, version, target, digests[name])
        if mode == "check":
            return

    output = directory / store
    output.mkdir(parents=True, exist_ok=True)
    missing = []
    for target in TARGETS:
        name = package_name(target)
        path = output / name
        with tempfile.TemporaryDirectory(dir=output) as scratch:
            downloaded = Path(scratch) / name
            deadline = time.monotonic() + (wait if mode == "audit" else 0)
            while not fetch(store, version, target, downloaded):
                if time.monotonic() >= deadline:
                    missing.append(name)
                    break
                time.sleep(20)
            else:
                validate(downloaded, version, target, digests[name])
                downloaded.replace(path)
                print(f"{store} {version} {name} verified {digests[name]}", flush=True)
    if missing and mode == "audit":
        raise RuntimeError(f"{store} not public: {', '.join(missing)}")
    # Verify every existing artifact before sending the first missing one.
    for name in missing:
        upload(store, directory / name)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("check", "publish", "audit"))
    parser.add_argument("version")
    parser.add_argument("--store", choices=STORES, default="marketplace")
    parser.add_argument("--directory", type=Path, default=ROOT / "dist/vscode/stable")
    parser.add_argument("--wait", type=int, default=0, help="Seconds to wait for public downloads per target")
    args = parser.parse_args()
    run(args.mode, args.store, args.version, args.directory, args.wait)
