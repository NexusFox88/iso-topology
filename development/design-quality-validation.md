# Design workflow validation

The default workflow is `DesignScene` / `isotopo design` / MCP `iso_design`.
It is distinct from rendering an explicitly styled, positioned source unchanged.
The CLI, Studio project files and browser playground share the design engine.

## Evidence and comparison

The reproducible tests are in `tests/integration/design_benchmark_test.go`,
`design_scene_test.go`, `design_edit_test.go` and the fixed architecture-only
inputs under `tests/integration/testdata/design/`. They contain no tuned positions.

| Case | Previous limitation | Current observed result |
| --- | --- | --- |
| Three-node service chain | Automatic shortest routing left a final approach of about 8.9 SVG units next to the database | A wider automatic candidate gives about 84 units, two straight relationships, and no arrow-approach warning at 960 px |
| Grouped deployment | Nested `auto` ignored internal relationships; a short blocked route could survive because escape needed more bends | Nested ranks use scoped relationships; safe bounded escape lanes can precede bend minimization. The fixed deployment input has no observed critical defects or crossings |
| Three additions to an existing root graph | The first insertion could consume the whole local search budget | Budget shared among changed nodes; existing positions remain unchanged, no observed critical defects or crossings |
| Three additions inside a group | Cold-layout dimensions and distant insertion seeds inflated the group and caused global rearrangement | Dimensions follow restored content. Only the enlarged group relocates; existing child-local positions and other groups remain unchanged. No observed critical defects or crossings |
| 12 / 30 mixed rectangle-cylinder nodes, tree and pipeline | A source font-size check could hide unreadable delivery scaling | All four retain every relationship with no observed critical defects or crossings. The 30-node outputs request about 1830–1860 px for a 12 px transformed-em reference; 960 px is an overview |

These are observed regression cases, not a proof of globally optimal layout.
The engine does not delete edges, shrink its default font indefinitely, or silently
claim that fitting a large diagram to a phone makes the text readable.

## Visual acceptance

The documentation generator maintains the source/hash relationship for all
published topology assets and produces 320/576/1600 px captures. Gallery sources
retain their authored architecture and geometry; decorative backglow, colored
blur and violet gradients were removed from the maintained older showcases.
The new default-design, node-family and structured-content examples also have
reproducible generation paths. Narrow structured-content views require the
linked full-size SVG; the inline image is an overview.

Checks include submitted relationship count and endpoint identity, body coverage,
arrow pixels, actual projected typography, source ownership, deterministic cold
runs, saved-state replay, native/WASM execution and Studio edit/save/history.
An unresolved coverage warning is not a visibility certificate. Screen-em
measurement excludes contrast, glyph ink and unbound fallback font differences.

## Reference projects

See [node design evidence](node-art-direction.md) and
[open-diagram integration](open-diagram-integration.md) for pinned source,
upstream tests, actual rendered outputs, migration decisions and MIT attribution.
Open-diagram's measured panels are especially useful for information density;
its coordinate-authored cloud templates do not establish arbitrary-graph or
incremental-layout quality. The game project's illustrated artwork likewise is
not evidence that its tile engine generates those images. We adopt verified
mechanisms, and make no unmeasured claim of aesthetic superiority over either.
