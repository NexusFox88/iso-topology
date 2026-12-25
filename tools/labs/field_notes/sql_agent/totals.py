"""Compare three candidate answers with a hand-checked receipt total."""

import sqlite3
from contextlib import closing

JOIN = " FROM orders o JOIN items i ON i.order_id=o.id WHERE i.sku='tea'"
SQL = {
    "join": "SELECT SUM(o.total)" + JOIN,
    "distinct": "SELECT SUM(DISTINCT o.total)" + JOIN,
    "exists": """SELECT SUM(o.total) FROM orders o
        WHERE EXISTS (SELECT 1 FROM items i
                      WHERE i.order_id=o.id AND i.sku='tea')""",
}


def receipts():
    db = sqlite3.connect(":memory:")
    db.executescript("""
    CREATE TABLE orders(id INTEGER PRIMARY KEY, total INTEGER);
    CREATE TABLE items(order_id INTEGER, sku TEXT);
    INSERT INTO orders VALUES (41,30),(42,30),(43,12);
    INSERT INTO items VALUES (41,'tea'),(41,'tea'),(42,'tea'),(43,'cake');
    PRAGMA query_only=ON;
    """)
    return db


if __name__ == "__main__":
    with closing(receipts()) as db:
        for name, query in SQL.items():
            value = db.execute(query).fetchone()[0]
            print(f"{name:10} {value:2}   {'matches' if value == 60 else 'wrong'}")
            assert value == {"join": 90, "distinct": 30, "exists": 60}[name]
