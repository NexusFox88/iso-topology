---
title: "Catch a misrouted database write in GitHub Actions"
sidebarTitle: "Check a diagram in CI"
description: "Compare two saved architecture diagrams, catch a write sent to a replica and reproduce the failure in a pull request."
---

<div className="iso-post-meta"><a href="/blog">All posts</a><a href="/zh/articles/verify-architecture-diagram-changes" hrefLang="zh">简体中文</a></div>

Four services. Three arrows. Every label is spelled correctly. An approved change moves reporting queries to a read replica. In the proposed diagram, **Orders also writes to the replica**.

![Orders writes to Primary while Reports queries Replica.](/assets/read-routing/replica.svg)

The image above shows the **intended** route. Follow Orders to Primary, then follow the green line from Reports to Replica. The [exercise ZIP](https://nexusfox88.github.io/iso-topology/files/7dafd1f23e5abe40886fa43c7da582a6fc2a897be3ae276feb21caf2b0795e0a/read-routing-v2.zip) contains a second drawing with the mistake, the editable files and a standalone SVG checker.

## Check the exported drawing

Unzip the exercise and run these separately with Python 3.10 or newer.

```sh
python3 check.py wrong.svg
python3 check.py correct.svg
```

The first command should fail. The second should pass. Both drawings have the same edge count. The destination of the write is what matters.

```diff
- orders.port-back  → replica.port-back
+ orders.port-right → primary.port-left
```

The replica may lag behind the primary. Only send reads there when your application tolerates that delay. A diagram check cannot establish how the running service connects to a database.

## Check the two project revisions with the CLI

From an [iso-topology checkout](https://github.com/NexusFox88/iso-topology), build the CLI and run this example. The rule allows only Reports to move. Both the baseline and the rule should come from the reviewed base commit.

```sh
go build -o ./isotopo ./cmd/isotopo
python3 tools/diagram_review/verify_replay.py --write-examples tmp/review-examples
p=tmp/review-examples/replica
./isotopo verify "$p/before.isotopo.json" "$p/approved.isotopo.json" --expect "$p/policy.json"
```

Expect `pass`. Substitute `"$p/wrong.isotopo.json"` as the second file and look for the Orders endpoint. A violation exits 1. Missing evidence or bad input exits 2. Use [the CLI reference](/reference/cli) to allow a particular label change or inspect an unverified route.

For a pull request, the [workflow example](https://github.com/NexusFox88/iso-topology/blob/main/tools/diagram_review/verify_pr.yml) builds the checker from the base commit, reads only the proposed project from the other revision, and attaches both drawings at the same scale. It uses the [Till 2 switch change](/articles/switch-migration-wiring-diagram). For the reporting example, change the project path to `docs/assets/read-routing/replica.isotopo.json` and the case argument to `replica`.

## Compare with a complete approved drawing

From the [repository](https://github.com/NexusFox88/iso-topology) root, unpack the same files into a temporary directory. The following example runs in a POSIX shell inside a Python virtual environment.

```sh
python3 -m pip install PyYAML==6.0.2
dir=$(mktemp -d)
unzip -q docs/assets/labs/read-routing-v2.zip -d "$dir"
python3 tools/diagram_review/diff.py \
  "$dir/correct.isotopo.json" \
  "$dir/wrong.isotopo.json" \
  --expect "$dir/correct.isotopo.json"
```

Use the approved diagram as the baseline here to isolate the wrong write. In the [regression test](https://github.com/NexusFox88/iso-topology/blob/main/tools/diagram_review/check_examples.py), reopening the approved project returns 0. Redirecting Orders adds `orders.port-back → replica.port-back` and returns 1. The reviewer decides which database accepts writes. The script compares the connections.

Read `connected` and `disconnected` to see what the edit did. Read `unexpected` to see where the proposed result differs from the approved project. Replace `wrong.isotopo.json` with `correct.isotopo.json` and run it again. You should get an empty `unexpected` list and exit code 0.

Without `--expect` the command prints a report. With it, a mismatch exits 1. An unreadable project exits 2. The checker compares saved positions, node fields, ports, connector order and styles. Large values such as embedded icons appear as digests. YAML comments and whitespace are outside this comparison. Review those in the Git diff.

## Make a pull request fail for the right reason

Copy [diff.py](https://github.com/NexusFox88/iso-topology/blob/main/tools/diagram_review/diff.py) into your repository. Start with a reviewed baseline and an approved target on your base branch. In this example the proposed project is the only file taken from the pull request.

```yaml
name: Check the reporting route
on: pull_request
permissions:
  contents: read
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          ref: ${{ github.event.pull_request.base.sha }}
          persist-credentials: false
      - uses: actions/checkout@v4
        with:
          path: proposed
          persist-credentials: false
      - uses: actions/setup-python@v5
        with:
          python-version: '3.12'
      - run: python -m pip install PyYAML==6.0.2
      - run: |
          python tools/diagram_review/diff.py \
            review/primary.isotopo.json \
            proposed/diagrams/reporting.isotopo.json \
            --expect review/approved.isotopo.json
```

This strict check fits a tightly scoped change. A designer moving a label intentionally will also produce a diff. For an open-ended redesign, omit `--expect`, read the report and inspect the rendered SVG at its intended size.

[Try the read-path edit](/guides/open-source-architecture-diagram-tools) · [Review a queue insertion](/articles/edit-architecture-diagrams-with-ai) · [Run the 12 reference cases](https://github.com/NexusFox88/iso-topology/tree/main/tools/diagram_review)

[The customer paid. Why is the order still pending?](/solutions/payment-processing)

[Spot a bypass with the same number of connections](/articles/pipeline-diagram-diff)

<div role="navigation" className="iso-next-post" aria-label="More from the blog"><a href="/articles/edit-architecture-diagrams-with-ai"><small>Read next</small>Can an AI add a queue without rearranging the diagram? →</a></div>
