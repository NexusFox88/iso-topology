"""Run with python -m sql_agent.trace from the kit root."""

from contextlib import closing
from replay import run, tool
from .totals import receipts, SQL

question = "What is the full value of all orders that include tea?"


@tool
def list_tables() -> str:
    """List tables in the sales fixture."""
    with closing(receipts()) as db:
        return ", ".join(
            r[0]
            for r in db.execute(
                "SELECT name FROM sqlite_master WHERE type='table' ORDER BY name"
            )
        )


@tool
def schema() -> str:
    """Show the table definitions."""
    with closing(receipts()) as db:
        return " ".join(
            r[0]
            for r in db.execute(
                "SELECT sql FROM sqlite_master WHERE type='table' ORDER BY name"
            )
        )


@tool
def check_query(candidate: str) -> str:
    """Compile a fixed query. This checks SQLite syntax and references only."""
    with closing(receipts()) as db:
        db.execute("EXPLAIN " + SQL[candidate]).fetchall()
        return "compiles"


@tool
def run_query(candidate: str) -> str:
    """Return a total from a known fixture query."""
    with closing(receipts()) as db:
        return str(db.execute(SQL[candidate]).fetchone()[0])


for name, expected in [("join", 90), ("distinct", 30), ("exists", 60)]:
    steps = [
        ("list_tables", {}),
        ("schema", {}),
        ("check_query", {"candidate": name}),
        ("run_query", {"candidate": name}),
    ]
    outputs, reply = run(
        question, [list_tables, schema, check_query, run_query], steps, str(expected)
    )
    assert outputs[0] == "items, orders" and "CREATE TABLE orders" in outputs[1]
    assert outputs[2] == "compiles" and outputs[3] == reply == str(expected)
    print(
        name,
        "→",
        outputs[2],
        "→",
        outputs[3],
        "→",
        "matches" if int(outputs[3]) == 60 else "wrong",
    )
