# Replaying a diagram edit

These checks work on v1 YAML projects saved by iso-topology. Use Python 3.10+
with PyYAML 6.0.2 and run the examples at the repository root.

## Did anything else change?

```sh
python3 -m pip install PyYAML==6.0.2
p=docs/assets/articles/queue-edit
python3 tools/diagram_review/diff.py "$p/before.isotopo.json" "$p/after.isotopo.json"
```

The result contains the added queue, two new connections, the removed direct
connection and an empty list of moved nodes. Ports are part of the endpoint.
The full changes array also covers ordering, parallel edges, dimensions, style,
icons and non-scene fields. Nested groups are compared as part of their parent.
Long values are represented by a hash and length. Review comments and formatting
in a source diff. For an exact approved target, add
`--expect path/to/approved.isotopo.json`. The exit code is 1 for a discrepancy
and 2 for an input error. Use a trusted target, kept separate from the candidate.

## Run the reference cases

```sh
mkdir -p tmp
go build -o tmp/isotopo ./cmd/isotopo
python3 tools/diagram_review/benchmark.py --cli tmp/isotopo > tmp/replay.json
python3 tools/diagram_review/benchmark.py --prompts
python3 -m unittest discover -s tools/diagram_review
```

| Cases | Supplied input | What the check covers |
|---|---|---|
| B01, B04, B05 | Three service IDs and two directed edges | Build a graph, add Redis, split a service |
| B02, B12 | `docs/assets/articles/queue-edit` | Add the queue, then rename it |
| B03, B09 | `docs/assets/read-routing/primary.isotopo.json` | Reroute one query or change the background |
| B06, B07 | [Service and Deployment](deployment.yaml), [S3 versioning](storage.tf) | Map a selector or reference to an edge |
| B08 | `wrong.isotopo.json` from `docs/assets/labs/read-routing-v2.zip` | Catch an unintended database write |
| B10 | `docs/assets/agent-handoff-0.23.8/studio-project.isotopo.json` | Preserve an earlier manual adjustment |
| B11 | `docs/assets/aws-agent/before.isotopo.json` | Keep the AWS icons when renaming the API |

The default run uses known answers. It verifies CLI replays and saved files.
It measures no agent's performance. B06 and B07 use two small fixed fixtures.
They neither deploy resources nor provide general infrastructure parsers.

## Score another run

Give an agent the selected prompt and starting files, withholding the reference.
Save each result as `B02.isotopo.json`, etc. Run a single case with

```sh
python3 tools/diagram_review/benchmark.py --cli tmp/isotopo --case B02 --submissions tmp/submissions
```

Omit `--case` to score all twelve. Missing submissions stay missing. Every run
checks IDs and directed edge multiplicities against the rendered SVG, then opens
the project again and compares SVG bytes and structured state. New diagrams are
scored on topology, not label wording or aesthetics. The fixed edit cases require
the approved state including routing and appearance. Other valid layouts may fail
a strict edit. Inspect the reported paths before interpreting the result.

Record the client, model, prompt, tool calls, retries and elapsed agent time separately.
`replay_ms` includes the CLI verification work only. Keep first attempts separate
from repairs. A successful replay cannot establish first-time user success.

## Browser review

Install Playwright and its Chromium, Firefox and WebKit binaries. Build the
playground first to include generated starters.

```sh
scripts/build-playground.sh
python3 tools/diagram_review/visual.py
```

Open `tmp/browser-review/index.html`. A broken decode, blank diagram or detached
arrow fails the check. Small nominal text and blocked placement flags need visual
review. The SVG image test samples three background composites in each browser.
It complements the existing Go projection, visibility, routing and typography tests.
