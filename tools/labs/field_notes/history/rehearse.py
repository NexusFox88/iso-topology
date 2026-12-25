"""Try a recovery without touching the working repository or any remotes."""

import json
import os
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory

original = (
    Path(__file__).resolve().parents[1] / "sql_agent/langchain-sql-agent.isotopo.json"
).read_bytes()
env = {
    k: v
    for k, v in os.environ.items()
    if k
    not in {
        "GIT_WORK_TREE",
        "GIT_DIR",
        "GIT_INDEX_FILE",
        "GIT_COMMON_DIR",
        "GIT_OBJECT_DIRECTORY",
        "GIT_ALTERNATE_OBJECT_DIRECTORIES",
        "GIT_NAMESPACE",
    }
}
with TemporaryDirectory() as folder:
    root = Path(folder)

    def git(*args):
        return subprocess.check_output(
            [
                "git",
                "-c",
                "core.hooksPath=disabled-hooks",
                "-c",
                "core.autocrlf=false",
                "-c",
                "commit.gpgSign=false",
                *args,
            ],
            cwd=root,
            env=env,
        )

    git("init", "-q", "--template=")
    current = root / "sales.isotopo.json"
    current.write_bytes(original)
    git("add", current.name)
    git("commit", "-qm", "Save sales query diagram")
    edit = json.loads(original)
    assert edit["source"].count("label: Run SQL") == 1
    edit["source"] = edit["source"].replace("label: Run SQL", "label: Execute")
    modified = (json.dumps(edit, indent=2, ensure_ascii=False) + "\n").encode()
    current.write_bytes(modified)
    copy = root / "before.isotopo.json"
    copy.write_bytes(git("show", "HEAD:" + current.name))
    subprocess.run(
        ["isotopo", "review", copy.name, current.name], cwd=root, env=env, check=True
    )
    assert copy.read_bytes() == original and current.read_bytes() == modified
    print("Recovered the committed bytes. The edit is still in the working file.")
