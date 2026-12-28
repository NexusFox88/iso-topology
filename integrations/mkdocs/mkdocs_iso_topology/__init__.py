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
PROJECT_SUFFIXES = (".isotopo.json", ".isotopo.yaml", ".isotopo.yml")
COMPILER = Path(__file__).with_name("compiler.cjs")


class Topology(BasePlugin):
    config_scheme = (
        ("binary", config_options.Type(str, default="isotopo")),
        ("publish_sources", config_options.Type(bool, default=False)),
    )

    def on_startup(self, *, command, dirty):
        if dirty and not self.config["publish_sources"]:
            raise PluginError(
                "Use a clean MkDocs build. Dirty builds can leave old diagram "
                "sources in the output or skip pages that reference them."
            )

    def on_files(self, files, *, config):
        # Each live reload gets a new file list. Collect aliases of project
        # files too, including ones no longer linked from a page.
        self.inputs = set()
        if not self.config["publish_sources"]:
            for file in list(files):
                if file.src_uri.lower().endswith(PROJECT_SUFFIXES):
                    if file.abs_src_path:
                        self.inputs.add(Path(file.abs_src_path).resolve())
                    files.remove(file)

    def on_env(self, env, *, config, files):
        # MkDocs has compiled all pages but hasn't copied static files yet.
        # Remove only from the output manifest, never from the user's tree.
        if self.config["publish_sources"] or not self.inputs:
            return
        for file in list(files):
            if file.abs_src_path and Path(file.abs_src_path).resolve() in self.inputs:
                files.remove(file)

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
        self.inputs.update(Path(path).resolve() for path in output["dependencies"])
        target = Path(config.site_dir) / "assets" / "iso-topology"
        for filename, svg in output["assets"]:
            if not re.fullmatch(r"diagram-[0-9a-f]{64}\.svg", filename):
                raise PluginError(f"{name} — invalid generated asset name")
            target.mkdir(parents=True, exist_ok=True)
            (target / filename).write_bytes(svg.encode("utf8"))
        return output["markdown"]
