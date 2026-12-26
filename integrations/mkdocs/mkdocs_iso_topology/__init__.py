"""Compile isotopo blocks before Markdown processing, with site-relative URLs."""

import json
import posixpath
import re
import subprocess
from pathlib import Path

from mkdocs.config import config_options
from mkdocs.exceptions import PluginError
from mkdocs.plugins import BasePlugin

FENCE = re.compile(r"^(?:[ >\t]*)(?:`{3,}|~{3,})[ \t]*isotopo(?:[ \t]|$)", re.MULTILINE)
COMPILER = Path(__file__).with_name("compiler.cjs")


class Topology(BasePlugin):
    config_scheme = (("binary", config_options.Type(str, default="isotopo")),)

    def on_page_markdown(self, markdown, *, page, config, files):
        if not FENCE.search(markdown):
            return markdown
        name = page.file.src_uri
        directory = posixpath.dirname(page.file.dest_uri)
        base = posixpath.relpath("assets/iso-topology", directory or ".") + "/"
        request = {
            "file": name,
            "root": str(config.docs_dir),
            "base": base,
            "markdown": markdown,
            "binary": self.config["binary"],
        }
        try:
            result = subprocess.run(
                ["node", str(COMPILER)],
                input=json.dumps(request),
                capture_output=True,
                encoding="utf-8",
                timeout=120,
                check=True,
            )
        except subprocess.CalledProcessError as exc:
            raise PluginError(f"{name} — {exc.stderr.strip()}") from exc
        except (OSError, subprocess.TimeoutExpired) as exc:
            raise PluginError(f"{name} — cannot run diagram compiler ({exc})") from exc
        output = json.loads(result.stdout)
        target = Path(config.site_dir) / "assets" / "iso-topology"
        for filename, svg in output["assets"]:
            if not re.fullmatch(r"diagram-[0-9a-f]{64}\.svg", filename):
                raise PluginError(f"{name} — invalid generated asset name")
            target.mkdir(parents=True, exist_ok=True)
            (target / filename).write_bytes(svg.encode("utf8"))
        return output["markdown"]
