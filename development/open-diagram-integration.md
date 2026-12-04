# Adopting open-diagram layout mechanisms

Source reviewed: [lukendeasy/open-diagram](https://github.com/lukendeasy/open-diagram),
commit `3d281382eeae250069fdd19e6b72546cc2d95834`.
Upstream's code is MIT licensed, copyright 2026 Luke Deasy. The full notice is
retained in `LICENSES/open-diagram.txt` and included in release archives.

The product objective is a readable, deliberately composed first diagram that
remains useful after structural edits. Borrow the mechanisms that support that
objective; preserve iso-topology's native Go/WASM pipeline and authored source.
There is no Python subprocess or new runtime dependency.

## What upstream actually does

`src/open_diagram/diagram.py` combines measured blocks with relative placement
(`right_of`, `below`), measured columns/stacks, and an expanding ring layout.
Its routing pass sorts shared-side endpoints by destination position, aligns
available opposing ports, spreads overlapping middle runs, and chooses clear
label positions. Its checks name colliding blocks, insufficient gaps, wrong-way
ports, lines through blocks, and labels on blocks or group headings.

`src/open_diagram/blocks.py` measures text before choosing a block's size.
`fonts.py` supplies font-backed text measurements. These are useful design
primitives, not a graph-to-composition solver or a persistent incremental-layout
engine. The author/agent still chooses columns, relative relationships and lanes.

## Implemented: measured ring clearance

Upstream reference: `Diagram.ring` and `_separation` in `diagram.py`.
Local implementation: `internal/layout/layout_ring.go`, called by the existing
`arrangeRing` path for `layout.mode: ring` at the root and inside groups.

The old radius only considered the hub and largest satellite. It could leave
adjacent satellites too close or overlapping, especially after adding nodes.
The new radius accounts for every pair's measured world-space footprint,
including hub/satellite and satellite/satellite pairs.

Upstream repeatedly increases a trial radius until all rectangles have the
requested clearance. Our centres are linear in radius, so the same rectangle
separation condition is solved analytically for each pair. One O(n²) pass
finds a sufficient radius, without an unbounded trial loop or radius-step error.
The prior radius remains a lower bound: already-clear rings retain their size.

Compatibility choices:

- Retain the first-node hub and circular, clockwise ordering. Upstream's ellipse
  stretch is not imported because it would change the existing layout contract.
- Keep the existing gap units, padding, group sizing and authored offset deltas.
- Resolve on the existing scene clone; do not write coordinates into source.
- Do not route default `auto` graphs into rings or change explicit connectors.
- An explicit fine-tune delta can override automatic clearance. The engine does
  not cancel the author's movement to make a spacing metric pass.

Tests cover 48 combinations of satellite counts, unequal sizes and zero/nonzero
gaps, the existing four-satellite geometry contract, source-preserving previews,
add/resize/remove sequences, determinism, nested group bounds and authored deltas.
These tests run on native Go and through the WASM gate.

The pairwise ring result is a footprint-spacing guarantee; the design workflow
now evaluates routed output, submitted typography and final display width too.
An explicitly large authored ring remains large. Documentation provides a
full-size view instead of pretending all labels are readable in a 320 px overview.
See [validation evidence and boundaries](design-quality-validation.md).

## Integration decisions and acceptance contracts

| Mechanism to absorb | Existing owner and adaptation | Acceptance criterion |
| --- | --- | --- |
| Measure before arranging (`Block.measure`, `Tile.measure`) | Share final text metrics with `scene` content measurement; feed measured extents into `layout`. Reuse the existing `textmetrics` font bindings and explicit fallback instead of introducing a second font engine. | Long English/Chinese labels and rename operations reserve sufficient space at actual export size. Measurement and painting agree. |
| Measured columns and relative placement (`columns`, `right_of`, `below`) | Reuse our row/column/grid and `place` solvers. Let architecture roles and flow choose these arrangements as candidate compositions; avoid a second placement API. | Chain, branch/shared dependency and nested-deployment cases pass without fixture-specific coordinates. |
| Destination-ordered ports (`_route`) | Add geometric endpoint ordering inside `routing`, keeping connector evaluation in authored order. Preserve named ports and explicit face/waypoint contracts. | Reordering connector declarations does not introduce port-order crossings; existing crowding and observation invariance tests remain green. |
| Straighten free opposing endpoints (`_straighten`) | Compare with the existing `iso_route_simplify` endpoint/route candidates; retain the existing silhouette and obstacle checks rather than transplanting 2D rectangle assumptions. | Opposing free ports produce a straight connection when safe; fixed ports and cross-height routes retain their contracts. |
| Spread shared lanes (`_spread`, `_tracks`) | Generate bounded lane candidates in `routing`; check all affected routes against projected bodies and existing/future edges. Upstream enumerates permutations only for small groups; retain a strict work budget. | Reduced shared strokes without additional crossings, hidden arrows or unnecessary bends. |
| Route-attached label candidates (`_set_points`, `_place_labels`) | Reuse existing measured label placement and near-route candidates. Include group-title and previously placed-label obstacles using submitted screen geometry. | Labels remain associated with their edge; no body/title/label overlaps at document display width. |
| Named post-layout problems (`_check`) | Extend existing observational `diagnostics`; repair/candidate selection stays in its owning layer. Expose actionable quality observations through existing reports/MCP. | Enabling reports cannot change the image; problems identify the actual nodes/edges and do not claim an unsolved diagram is clean. |

Before implementing each row, compare its existing counterpart and demonstrate a
failing case; reuse or extend it instead of importing redundant algorithms.
The source file locations above refer to the pinned upstream commit, not moving
`main`. Ported code must retain the attribution and its applicable license.

## Native capabilities beyond the reference

The first-render composition policy and edit-stability policy are separate.
Initial layout can search multiple arrangements. Incremental editing needs stable
IDs, explicit previous-layout input, affected-neighbourhood analysis, hard user
locks and soft position preferences. Neither an expanding ring nor rerunning
upstream placement alone provides this.

Final quality checks must run in isometric screen space after routing and text
placement. Preserve exact semantic content and manual constraints before scoring
crossings, spacing, bends or compactness. A better average score cannot compensate
for an unreadable critical label or a missing relationship.

The implemented end-to-end benchmark is a six-node architecture evolved to twelve
nodes with a shared dependency, long labels, deletion, save/reopen and undo/redo.
Use held-out variations, native/WASM parity and actual-width image review. Keep
public documentation images isometric; top-down views remain internal diagnostics.

Implementation status: content sizing and structured panels share the native
measurement/painting contract; existing relative/track layout is reused; the new
design workflow evaluates finite composition alternatives and local edits.
Free-endpoint straightening, bounded obstacle lanes, route-attached label
placement and per-object quality gates reuse the existing routing/diagnostics
owners. We do not transplant upstream's endpoint permutation code or promise
connector-order invariance: request-owned routing intentionally processes
connectors in authored order, including fixed user ports. Shared-lane and future
route crowding tests protect its actual contract. CLI/MCP/Studio/Playground use
one explicit source/state workflow rather than maintaining a second renderer.
