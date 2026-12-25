# Diagram field notes

Unzip the archive and run commands from the directory containing this file.
The sample data is synthetic. Use Python 3.11 with assertions enabled.
No model keys or production services are needed.

## Why does the SQL agent double-count an order?

Run `python3 sql_agent/totals.py` with the Python standard library.
The join returns 90. Deduplicating prices returns 30. Checking for a matching
item once per order returns 60. [Read the SQL walkthrough](https://iso-topology.beauty/examples/langchain-sql-agent).

## Replay the LangChain tools

These commands use a POSIX shell. Installing dependencies requires network access.
The replays run locally. They use scripted model messages, real LangChain tool
calls and assertions on the results. The test for an unbound tool is implemented
in `replay.py`. It does not test database permissions.

```sh
python3.11 -m venv .venv
. .venv/bin/activate
python -m pip install -r requirements.txt
python -m sql_agent.trace
python -m supervisor.trace
```

Expect three compiled queries and only one correct total. In the
[supervisor example](https://iso-topology.beauty/examples/langchain-multi-agent)
expect four calls, a nine-day interval and a rejected direct lookup.

## Which cable moved?

With PyYAML installed, run `python network/check.py`.
The observed patch list matches the diagram's device pairs but has a
deliberate Gi0/6 versus Gi0/8 discrepancy. The test passes when it detects
the mistake. [Read the switch migration guide](https://iso-topology.beauty/articles/switch-migration-wiring-diagram).

## Reopen and recover a diagram

Install [iso-topology](https://iso-topology.beauty/getting-started/01-install)
(tested with 0.28.0). Keep a copy before editing any of the projects in Studio.

```sh
isotopo studio sql_agent/langchain-sql-agent.isotopo.json
isotopo studio supervisor/langchain-multi-agent.isotopo.json
```

Run `python3 history/rehearse.py` on a pristine download with Git and a local
commit identity configured. The exercise creates a disposable repository with
no remote, changes a label and verifies both the recovered and edited copies.
[Recover a saved revision](https://iso-topology.beauty/guides/preserve-diagram-layout).
