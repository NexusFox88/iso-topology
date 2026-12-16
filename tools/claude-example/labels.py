"""Generate a shipping label locally. Python 3.10+, standard library only."""
import sqlite3
from html import escape
from pathlib import Path
from sys import argv


def render_label(order):
    label = Path("label.svg")
    label.write_text(
        '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 360 90">'
        '<rect width="360" height="90" fill="#ffcb62"/>'
        '<text x="20" y="58" font-family="monospace" font-size="36">'
        f'Order {escape(order)}</text></svg>', encoding="utf-8"
    )
    with sqlite3.connect("jobs.db") as db:
        db.execute("CREATE TABLE IF NOT EXISTS jobs (order_id TEXT, file TEXT)")
        db.execute("INSERT INTO jobs VALUES (?, ?)", (order, str(label)))


def submit(order):
    render_label(order)


if __name__ == "__main__":
    submit(argv[1])
