"""Make the two versions of a disposable SQLite catalog used in the walkthrough."""
from pathlib import Path
from subprocess import run
import sqlite3
import sys

root = Path(__file__).resolve().parent
folder = Path(sys.argv[1])
folder.mkdir(mode=0o700)
database = folder / "payments.sqlite"
for script, target, extra in [
    ("setup.sql", "base.json", []),
    ("migrate.sql", "next.json", ["--previous", folder / "base.json"]),
]:
    db = sqlite3.connect(database)
    try:
        db.executescript((root / script).read_text())
    finally:
        db.close()
    run([sys.executable, root.parent / "capture.py", database, folder / target, *extra], check=True)
