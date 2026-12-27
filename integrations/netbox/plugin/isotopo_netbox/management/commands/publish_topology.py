import json
import os
import subprocess
from pathlib import Path
from tempfile import TemporaryDirectory

from django.contrib.auth import get_user_model
from django.core.management.base import BaseCommand, CommandError

from ...inventory import root, snapshot


class Command(BaseCommand):
    help = "Render a private snapshot for exactly the inventory visible to a NetBox user."

    def add_arguments(self, parser):
        parser.add_argument("kind", choices=["site", "rack"])
        parser.add_argument("pk", type=int)
        parser.add_argument("--viewer", required=True)
        parser.add_argument("--importer", required=True, type=Path)
        parser.add_argument("--binary", required=True, type=Path)

    def handle(self, *args, **options):
        viewer = get_user_model().objects.filter(username=options["viewer"], is_active=True).first()
        if not viewer:
            raise CommandError("Unknown or inactive viewer.")
        try:
            revision, data = snapshot(viewer, options["kind"], options["pk"])
        except ValueError as exc:
            raise CommandError(str(exc)) from exc
        if not revision:
            raise CommandError("No accessible devices in this scope.")
        directory = root()
        directory.mkdir(mode=0o700, parents=True, exist_ok=True)
        target = directory / revision
        if target.is_dir():
            self.stdout.write("Already rendered " + revision)
            return
        with TemporaryDirectory(dir=directory) as tmp:
            source = Path(tmp) / "inventory.json"
            source.write_text(json.dumps(data), encoding="utf-8")
            out = Path(tmp) / "output"
            try:
                subprocess.run(
                    ["node", str(Path(options["importer"]).resolve()), "--file", str(source), str(out)],
                    env={"PATH": os.environ["PATH"], "ISOTOPO_BINARY": str(Path(options["binary"]).resolve())},
                    cwd=tmp, check=True, timeout=120, capture_output=True,
                )
                out.rename(target)
            except (OSError, subprocess.SubprocessError) as exc:
                raise CommandError("Render failed. Check the local importer and CLI.") from exc
        self.stdout.write("Rendered " + revision)
