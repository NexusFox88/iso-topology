---
title: "LangChain SQL agent architecture: why did two orders total $90?"
sidebarTitle: "SQL agent"
description: "Two orders at 30 dollars each should add up to 60. Trace the query that returned 90."
mode: "wide"
---

[Compare three SQL results](https://nexusfox88.github.io/claude-code-architecture-diagrams/#sql). Switch between Join, Distinct and Exists. The agent follows the same path each time, yet the total changes from $90 to $30 to $60. [Run the SQLite fixture](https://github.com/NexusFox88/claude-code-architecture-diagrams/blob/main/check.py) to inspect the rows.

[Edit with your agent](#edit-the-diagram-with-your-agent) · [Project](/assets/field-notes/langchain-sql-agent.isotopo.json) · [SVG](/assets/field-notes/langchain-sql-agent.svg) · [Exercises](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/labs/field-notes-v1.zip)

[![A question leads to table discovery, schema inspection and a draft query. The query passes through a check before execution and the final answer.](/assets/field-notes/langchain-sql-agent.png)](/assets/field-notes/langchain-sql-agent.svg)

[Rename Check to Compile in your browser](https://nexusfox88.github.io/iso-topology/?example=sql). Compare the arrows with **Show original**, then return to the edit and download the **Editable project** for Studio.

A sales analyst asks, “What is the full value of all orders that include tea?” The query runs without errors. To find the extra 30 dollars, look at the rows that reach the sum.

## What each step knows

Start at the top and follow the arrows clockwise. This is one successful execution path through a SQL agent. The orange step is where a reviewer should ask what the check actually guarantees.

| Step | Evidence to keep from this run |
| --- | --- |
| Question | Count each qualifying order once. Include the entire receipt. |
| Tables → Schema | `orders.id` is unique. Several `items` rows can share an `order_id`. |
| Draft SQL | Keep the generated query so you can inspect the join. |
| Check | In this replay, SQLite can compile the statement. |
| Run SQL → Answer | The database returns 90 and the scripted agent repeats it. |

The [LangChain SQL tutorial](https://docs.langchain.com/oss/python/langchain/sql-agent) uses a model to check the query for common errors and can retry after a failure. This replay uses SQLite `EXPLAIN` to make the check reproducible. All three queries compile. None throws an error that would trigger a retry.

## Find the extra receipt

| Order | Full receipt (USD) | Item rows |
| --- | ---: | --- |
| 41 | 30 | tea, tea |
| 42 | 30 | tea |
| 43 | 12 | cake |

Try the draft with the sum removed.

```sql
SELECT o.id, o.total
FROM orders o
JOIN items i ON i.order_id = o.id
WHERE i.sku = 'tea'
ORDER BY o.id
```

Order 41 appears twice. Put `SUM(o.total)` back and you get 30 + 30 + 30. Changing the expression to `SUM(DISTINCT o.total)` gives **30**. The two receipts have the same price, so one disappears.

Use the items table to answer a yes-or-no question about each order.

```sql
SELECT SUM(o.total)
FROM orders o
WHERE EXISTS (
  SELECT 1 FROM items i
  WHERE i.order_id = o.id AND i.sku = 'tea'
)
```

The outer query now sees one row for 41 and one for 42. That gives the correct total of **60 dollars**. If the question were “How much did we sell in tea alone?”, these tables would be missing the line prices.

## Run it with and without LangChain

Unpack the [exercises](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/labs/field-notes-v1.zip). From the folder containing `requirements.txt`, use Python 3.11 in a POSIX shell. The tools run locally with synthetic data and scripted model replies.

```bash
python3.11 -m venv .venv
. .venv/bin/activate
python -m pip install -r requirements.txt
python -m sql_agent.trace
```

For just the database comparison, `python3 sql_agent/totals.py` needs only the Python standard library.

```text
join → compiles → 90 → wrong
distinct → compiles → 30 → wrong
exists → compiles → 60 → matches
```

The replay in `sql_agent/trace.py` uses LangChain to call four tools against a disposable SQLite database. The model’s choices and replies are scripted. The database results are computed on every run. This isolates the effect of changing the query.

## What to change in your own diagram

Open a copy of the project in Studio. Rename **Check** to the check your system runs, such as **Compile**. If your evaluation suite also verifies the expected total, show that comparison after execution in the test flow. Only draw a runtime check if it runs on live requests.

Keep the two equal receipts in the test suite. Remove either the repeated item or the equal price and one of the bad queries starts looking right. For a warehouse example, follow the [order-line grain in a star schema](/examples/star-schema).

Follow the [model and tool loop](/examples/langchain-agent-loop) to see how a retry would work, or [split the tools between two specialists](/examples/langchain-multi-agent).

## Edit the diagram with your agent

Paste this into a coding agent that can run commands in an empty folder.

```text
If isotopo is missing, run npm install -g @nexusfox88/iso-topology@latest.
Download this project and keep the original.
https://iso-topology.beauty/assets/field-notes/langchain-sql-agent.isotopo.json
Edit a copy named edit.isotopo.json. Rename the Check node to Compile.
Keep IDs, placement, colors and all 6 connections.
Run isotopo design edit.isotopo.json out
Run isotopo review langchain-sql-agent.isotopo.json out/project.isotopo.json
Inspect the labels and arrows. Show me the SVG and the saved project.
```

Prefer to move things yourself? [Install the CLI](/getting-started/01-install) and run `isotopo studio langchain-sql-agent.isotopo.json` from your download folder. Check that the 6 arrows still connect the same nodes after the rename.

[Compare two edits to the SQL check](/articles/sql-agent-diagram-review)
