# Coordinated routing acceptance

The initial release is opt-in with `canvas.routing: negotiated`. Automatic
connections participate in the search. Explicit ports, manual waypoints,
bends and routing choices remain constraints. The ordinary renderer keeps its
existing defaults. No electrical or PCB software is required.

## Search and acceptance

The isometric adapter sorts attachments along the tangent of a face and
generates world-space alternatives before projection. Each candidate has a
finite set of segments with transverse free widths. The pitch includes stroke
width, spacing and a reading-width factor. A passage can carry at most the
integer part of width divided by pitch. Parallel runs compete for that space.
Plan candidates use the existing attachment validator.

Visits follow source order. Congestion history discourages repeated conflicts.
The proposal cost favors physical clearance and label space over capacity,
then penalizes crossings, parallel overlap, route changes, bends and length.
An atomic change must improve the complete assignment. The acceptance order is
physical conflicts, blocked labels, capacity overflow, 32 times crossings plus
weighted overlap, crossings, overlap, saved route changes, bends and length.
The solver retains the incumbent on a tie. Work stops on a repeated assignment
or the documented budget. The final label counter uses submitted placements.

Resolved route state belongs to the project. A scene fingerprint gates exact
replay. Unchanged clear routes can remain fixed across local edits. Reflow
discards that preference. A drag can resize a parent implicitly. Searching
the existing parent as a new insertion previously triggered 37 layout trials
on the commerce case. The regression requires one candidate for both drags.

## Per-case observations at 960 px

Go 1.26.2 on Apple M4, macOS arm64. The baseline is the initial assignment
on the same resolved geometry before negotiation. It is not the output of a
different release. Pair intersections count segment pairs, including multiple
intersections between two routes. Overlap is weighted by separation in projected
units. Length is the sum of projected segment lengths, rounded for this table.

| Case | Physical | Labels | Overflow | Crossings | Overlap | Bends | Length |
| --- | --- | --- | --- | --- | --- | --- | --- |
| AI platform | 0 → 0 | 0 → 0 | 0 → 0 | 0 → 0 | 9.67 → 0 | 15 → 11 | 3189 → 3082 |
| Data fabric | 0 → 0 | 1 → 1 | 0 → 0 | 0 → 0 | 0 → 0 | 10 → 8 | 2461 → 2363 |
| LangChain app | 0 → 0 | 0 → 0 | 0 → 0 | 0 → 0 | 22 → 22 | 10 → 8 | 2811 → 3001 |
| Data + AI | 17 → 0 | 6 → 1 | 25 → 0 | 20 → 13 | 947.08 → 29.60 | 44 → 51 | 15221 → 17427 |
| Commerce | 13 → 0 | 6 → 2 | 9 → 0 | 30 → 21 | 492.47 → 59.26 | 42 → 48 | 16666 → 19142 |

The first three cases use the maintained source at its native geometry.
Both grouped cases retain all edges and reach the search limit. They are
reported as `budget-exhausted`. Physical clearance improved at the expense
of extra turns and longer perimeter routes. The retrieval and event paths
still need inspection at overview size, particularly around the commerce
gateway. A single overview does not establish that every label is readable.
The scarce-channel controls require zero overlap in both processing orders.

## Timings

Each row uses ten runs and nearest-rank percentiles. Memory is Go total
allocation per operation, not peak resident memory. Full design evaluates
35 layout candidates. Local editing uses the cached Studio design, moves
the first child by (12, 6), and includes source editing, rendering and
diagnostics. Timings exclude network and browser paint. Full design ran
alongside repository checks before the last corridor cache optimization.
The local rows were measured separately on the final implementation with
other test jobs stopped. The full rows are reference measurements for the
same 35 layouts, not a controlled comparison with local edits.

| Graph | Operation | p50 / p95 ms | Allocated MiB p50 / p95 | Coordination / search operations on selected scene | Changed routes |
| --- | --- | --- | --- | --- | --- |
| 18 nodes, 26 edges | Full | 16642 / 23448 | 5323 / 5331 | 32000 / 2000000 | No prior state |
| 18 nodes, 26 edges | Local | 118 / 119 | 52 / 52 | 1544 / 18774 | 1 |
| 16 nodes, 25 edges | Full | 15440 / 17957 | 5871 / 5873 | 32000 / 2000000 | No prior state |
| 16 nodes, 25 edges | Local | 241 / 277 | 117 / 117 | 27977 / 1208886 | 7 |

A Go timing overlay around `PrepareNegotiated` isolated the routing portion
of those local edits. Data + AI took 8.16 / 8.34 ms and commerce took
87.92 / 95.62 ms at p50 / p95. Under concurrent checks, commerce routing
p95 was 224.11 ms before caching spatial rejects and 120.66 ms afterwards.
This measures two graphs below 30 edges. It does not establish an upper bound
for all inputs or a latency guarantee for the full Studio interaction.

## Reproduce

Run at repository root. Artifacts are written under ignored `tmp/eda-routing/review`.
The performance test is opt-in and has no machine-dependent assertion.

```sh
ISO_EDA_REVIEW=1 go test ./internal/routing ./tests/integration -run TestNegotiated -count=1 -v
ISO_EDA_BENCH=1 go test ./tests/integration -run TestNegotiatedTimings -count=1 -timeout=20m -v
```
