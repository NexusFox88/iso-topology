"""A static, portable notebook output backed by the local bridge."""

import base64
import json
import os
import shutil
import subprocess
import tempfile
from concurrent.futures import ThreadPoolExecutor
from dataclasses import dataclass, field
from pathlib import Path

from playwright.sync_api import sync_playwright


def _png(svg):
    url = "data:image/svg+xml;base64," + base64.b64encode(svg.encode()).decode()
    with sync_playwright() as pw:
        browser = pw.chromium.launch()
        page = browser.new_page(
            offline=True,
            java_script_enabled=False,
            viewport={"width": 1280, "height": 840},
        )
        page.route("**/*", lambda route: route.abort())
        page.set_content(
            '<style>body{margin:0}img{width:100vw;height:100vh;object-fit:contain}</style><img src="'
            + url
            + '">'
        )
        if not page.locator("img").evaluate("el=>el.naturalWidth"):
            raise ValueError("No image returned by Chromium.")
        data = page.screenshot(omit_background=True)
        browser.close()
        return data


@dataclass(frozen=True)
class Diagram:
    """Rendered snapshot. Rerun render() after changing a project."""

    _project: bytes = field(repr=False)
    _image: bytes = field(repr=False)
    projection: str
    connections: tuple

    def _repr_png_(self):
        return self._image

    def save_project(self, destination):
        """Keep the exact source bytes. Never overwrite an existing project."""
        with Path(destination).open("xb") as file:
            file.write(self._project)


def render(path, projection="iso", *, binary=None):
    """Read a version 1 project and return a PNG with inspectable connections."""
    if projection not in ("top", "iso"):
        raise ValueError("Use top or iso.")
    with Path(path).open("rb") as src:
        project = src.read(2097153)
    if len(project) > 2097152:
        raise ValueError("Use the CLI for projects above 2 MiB.")
    request = {
        "protocol": 1,
        "operation": "render",
        "projection": projection,
        "format": "project",
        "source": project.decode("utf8"),
    }
    cli = binary or os.getenv("ISOTOPO_BINARY") or shutil.which("isotopo")
    if not cli or not Path(cli).is_absolute():
        raise ValueError(
            "Set ISOTOPO_BINARY to the absolute path of a trusted isotopo CLI."
        )
    with tempfile.TemporaryDirectory() as cwd:
        result = subprocess.run(
            [cli, "bridge"],
            input=json.dumps(request).encode(),
            cwd=cwd,
            capture_output=True,
            timeout=60,
            check=False,
        )
    try:
        response = json.loads(result.stdout)
    except ValueError as exc:
        raise RuntimeError("Install a CLI with bridge protocol 1.") from exc
    if result.returncode or response.get("protocol") != 1 or not response.get("svg"):
        raise ValueError(
            response.get("error", {}).get(
                "message", "Cannot render project. Check the CLI version."
            )
        )
    # A running IPython event loop cannot own a synchronous Playwright session.
    with ThreadPoolExecutor(max_workers=1) as pool:
        png = pool.submit(_png, response["svg"]).result()
    edges = tuple(
        (edge["fromRef"], edge["toRef"]) for edge in response.get("connections", [])
    )
    return Diagram(project, png, projection, edges)
