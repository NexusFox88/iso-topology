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

## Final integration decisions and evidence

| Upstream mechanism | Delivered decision | Evidence and limit |
| --- | --- | --- |
| Measure before arranging (`Block.measure`, `Tile.measure`) | Shared native content measurement, font bindings, wrapping, headers/rows/cells and render observations. No second font engine. | Long labels, mixed Chinese/English captions and renames are regressions. Unbound fallback fonts remain estimates. |
| Measured columns and relative placement (`columns`, `right_of`, `below`) | Reused row/column/grid and `place` solvers in bounded candidate composition; added scoped graph relationships for nested auto groups. | Architecture-only chain, shared dependency and grouped-deployment cases need no fixture-specific positions. |
| Destination-ordered ports (`_route`) | Retained request-owned routing, authored connector order and existing crowding costs. Did not port upstream's endpoint permutation logic. | Named ports, explicit faces and waypoints remain authoritative. Connector-order invariance is not promised. |
| Straighten free opposing endpoints (`_straighten`) | Reused silhouette-aware endpoint simplification; extended safe bounded escapes when the short path cuts through a body. | Straight/simple-route cases and fixed-port/cross-height contracts pass. A necessary obstacle escape may have more bends. |
| Spread shared lanes (`_spread`, `_tracks`) | Reused existing lane candidates and existing/future route crowding; retained a bounded budget. | Shared-lane and observation-invariance regressions pass. This is not exhaustive lane permutation search. |
| Route-attached label candidates (`_set_points`, `_place_labels`) | Reused measured route-label candidates and evaluated final routed/text output in design candidate selection. | Per-object quality gates prevent accepting newly hidden content merely for a lower average cost. Constrained inputs can still report defects. |
| Named post-layout problems (`_check`) | Extended read-only diagnostics with final-width typography and connector approach-space observations; exposed reports across CLI/MCP/Studio/Playground. | Problems identify actual objects; unresolved body coverage is not a visibility certificate. |

Each mechanism was compared with its existing native counterpart. The source
locations refer to the pinned upstream commit, not moving `main`. Adapted ring
code retains attribution; no Python renderer or game artwork is bundled.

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
