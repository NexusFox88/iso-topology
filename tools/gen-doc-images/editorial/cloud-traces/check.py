"""Check the two published label edits against the working CLI, without a cloud account."""

import hashlib
import json
import re
import sqlite3
import subprocess
import tempfile
from pathlib import Path

here = Path(__file__).resolve().parent
assets = Path("docs/assets/cloud-traces")
for filename, digest in json.loads((here / "hashes.json").read_text()).items():
    assert hashlib.sha256((assets / filename).read_bytes()).hexdigest() == digest, (
        filename
    )

with tempfile.TemporaryDirectory() as directory:
    cli = Path(directory).resolve() / "isotopo"
    subprocess.run(["go", "build", "-o", cli, "./cmd/isotopo"], check=True)
    for name, slug, node, count in [
        ("azure", "azure-private-link-dns", "spoke/pep2", 9),
        ("google", "google-cloud-rag-evaluation", "serve/app", 18),
    ]:
        article = Path(f"docs/examples/{slug}.md").read_text()
        for asset in assets.glob(name + ".*"):
            assert str(asset)[4:] in article, asset
        project = assets / f"{name}.isotopo.json"
        changed = Path(directory) / f"{name}-test.isotopo.json"
        edit = re.search(r"^sed 's/label: (.+?)/label: (.+?)/'", article, re.M)
        original = project.read_text()
        assert original.count("label: " + edit[1]) == 1
        changed.write_text(original.replace("label: " + edit[1], "label: " + edit[2]))
        review = json.loads(
            subprocess.check_output([cli, "review", project, changed, "--json"])
        )
        assert review["nodes"]["changed"] == [{"id": node, "fields": ["label"]}]
        assert review["connections"] == {"preserved": count}
        assert review["routes"]["unchanged"] == count
        assert review["before"] == review["after"]
        assert f"{count} connections preserved and {count} routes unchanged" in article
        if name == "google":
            query = re.search(r"```sql\n(.*?)```", article, re.S)[1]
            assert sqlite3.connect(":memory:").execute(query).fetchall() == [
                ("A", 0, 0, 1),
                ("B", 1, 0, 0),
                ("C", 1, 1, 0),
                ("D", 1, 1, 1),
            ]
