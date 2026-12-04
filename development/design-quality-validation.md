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


## Matched-content release comparison

A final comparison used the pinned open-diagram renderer and the downloaded
v0.18.0 CLI with the same two components, five body entries and one relationship:
Order service (`POST /orders`, `Publishes OrderCreated`, `Owner: Commerce`) →
Fulfillment (`Consumes OrderCreated`, `Retries failed jobs`). No coordinates or
geometry dimensions were authored for the iso-topology input. Both outputs were
inspected at 960 px; the native SVG was rasterized with its embedded font bytes,
not the rasterizer's system fallback.

Open-diagram produced a 1069×287 horizontal panel composition with no reported
problems and a 12 px source minimum font (about 10.8 px at 960 px wide). Its body
entries remain horizontal and compact. Iso-topology selected a measured flow
composition, retained all content and the relationship, and reported no text/body
occlusions, tunnels, overlaps or crossings. Its projected minimum em was 20.28 px
at 960 px, with a 569 px recommended width for the 12 px reference. Body content
wraps onto the visible side faces, using substantially more vertical space.

The result demonstrates information preservation and a different spatial design
vocabulary, not a universal aesthetic win. Dense horizontal reading remains an
advantage of the reference's panel arrangement. Projection, intended width and
reading task must remain part of any comparison; neither project's diagnostic
success is a subjective beauty score.

## Published release verification

v0.18.0 is tagged at `e78e4414ddc24660dcebc37d30322a47a4a796fb`. All six
GitHub CLI/MCP archives were downloaded, SHA-256 checked and inspected for both
executables and the upstream MIT notice. The downloaded macOS arm64 CLI generated
the documentation default-design SVG byte-for-byte; its Studio edited, saved,
exported and reopened a portable project. An external Go module fetched v0.18.0
and reproduced the same design from saved state.

The MCPB was validated, packed and unpacked with official MCPB 2.1.2. Its public
SHA-256 is `98f6d60295b1e1a10b4bf198df2e9919fdfd4ce427d1ba2d54fb67b2b510c6fb`.
macOS and Linux manifest execution exercised all eight advertised tools' presence,
validation/render/design, portable state replay and clean protocol termination.
The Registry publication workflow verified the public 0.18.0 metadata and package.
Cross-compilation and archive checks do not claim Windows or every CPU's runtime
was exercised, nor that installation through every desktop MCP host was tested.

The public Playground reports the release engine commit and passes edit/export,
state-only revision, project reopening, undo/redo, invalid-source and mobile checks.
All 24 maintained diagrams (46 SVG/PNG files) were checked against the live docs:
29 files match byte-for-byte; 17 SVGs differ only by observed CDN normalization of
path trailing whitespace and redundant `xml:lang`. Element structure, content,
geometry and styling match after only those transformations.
