"""Read table metadata from a local SQLite database. Never export row values."""
import argparse
import hashlib
import json
from pathlib import Path
import sqlite3


def digest(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True).encode()).hexdigest()


def capture(db, parent):
    db.execute("PRAGMA trusted_schema=OFF")
    db.execute("PRAGMA query_only=ON")
    db.execute("BEGIN")
    names = sorted(row[1] for row in db.execute("PRAGMA main.table_list")
                   if row[2] == "table" and not row[1].startswith("sqlite_"))
    if not names:
        raise ValueError("No ordinary tables in main. Requires SQLite 3.37+.")
    tables, primary = {}, {}
    for table in names:
        cols = list(db.execute("SELECT name,pk FROM pragma_table_xinfo(?, 'main')", (table,)))
        primary[table] = [c for c, n in sorted(cols, key=lambda col: col[1]) if n]
        tables[table] = dict(name=table, columns={c: {"name": c} for c, _ in cols}, foreignKeys={})
    for table in names:
        groups = {}
        for row in db.execute("SELECT * FROM pragma_foreign_key_list(?, 'main') ORDER BY id,seq", (table,)):
            groups.setdefault(row[0], []).append(row)
        for rows in groups.values():
            _, _, ref, _, _, update, delete, _ = rows[0]
            left, right = [r[3] for r in rows], [r[4] for r in rows]
            if ref not in tables:
                raise ValueError("Missing or ambiguous target in main.")
            if all(c is None for c in right):
                right = primary[ref]
            if len(left) != len(right) or not all(right):
                raise ValueError("Incomplete composite reference.")
            base = "fk_" + digest([table, left, ref, right])[:16]
            key, n = base, 1
            fks = tables[table]["foreignKeys"]
            while key in fks:
                n += 1
                key = base + "_" + str(n)
            fks[key] = dict(name=key, tableFrom=table, tableTo=ref, columnsFrom=left,
                            columnsTo=right, onUpdate=update, onDelete=delete)
    return dict(version="6", dialect="sqlite", tables=tables, id=digest([parent, tables]),
                prevId=parent, origin="sqlite-catalog-v1")


def main():
    args = argparse.ArgumentParser()
    args.add_argument("database", type=Path)
    args.add_argument("target", type=Path)
    args.add_argument("--previous", type=Path)
    opts = args.parse_args()
    parent = None
    if opts.previous:
        before = json.loads(opts.previous.read_text())
        if before.get("origin") != "sqlite-catalog-v1" or before["id"] != digest([before["prevId"], before["tables"]]):
            raise ValueError("Expected an unmodified catalog from capture.py.")
        parent = before["id"]
    db = sqlite3.connect(opts.database.resolve(strict=True).as_uri() + "?mode=ro", uri=True)
    try:
        snapshot = capture(db, parent)
    finally:
        db.close()
    with opts.target.open("x", encoding="utf8") as out:
        json.dump(snapshot, out, indent=2, sort_keys=True)


if __name__ == "__main__":
    try:
        main()
    except (OSError, sqlite3.Error, ValueError, TypeError, KeyError) as error:
        raise SystemExit("Capture failed. Check the read-only source, previous snapshot and new output path.") from error
