# Node design system and evidence

The node is a composable visual object, not a shape name plus a color. A node
has a semantic outline, proportions, material, information hierarchy and
surface details. Those layers must remain coherent when dimensions or graph
structure change. Decorative density is not an architectural fact: a ventilation
slot never invents a service port, a status light never invents deployment state.

## Design contract

| Layer | Responsibility | Current implementation |
| --- | --- | --- |
| Outline and volume | Recognizable family and correct docking/occlusion | Existing shape providers, projected body and paint contracts |
| Proportions | Shared dimensions for a family, without copying coordinates | `theme.shapeGeoms`; authored geom, then role geometry, then shape geometry |
| Material | Fixed lighting direction and coherent face contrast | Theme palette and per-face fills/strokes; rounded split faces now honor both |
| Surface composition | Panels, vents, bands, separators and indicators | Normalized `faces.*.details`; clipped SVG primitives, native and WASM |
| Information | Label/icon hierarchy and legibility at delivery size | Shared top-face fitting/measurement; new family defaults grow before layout. Header/rows/cells share measurement and rendering; final-width reports expose limits |
| State | Meaning that survives color loss | Explicit label/legend plus authored dashed planned state or emphasis stroke |
| Composition | Node quality survives neighboring nodes and edits | Measured ring clearance and projected track expansion; explicit source/state history preserves incremental composition |

`technical` establishes one consistent material system: warm paper, matte faces,
quiet internal strokes, darker outer edges, shallow service/compute housings,
curved storage bands, port-like gateway recesses, and a taller host rack. The
palette is subordinate to silhouette and construction. There are no luminous
halos or decorative gradients. This is one art direction, not a restriction on
what authored palettes, patterns and face materials can express.

Surface coordinates belong to the face. Box/prism faces use affine plane frames;
cylinder walls use angular coordinates and the same rim ellipse as the body.
The actual face clips all decorative ink. Details never add interactive targets,
change routing anchors or write resolved geometry back to source. Validation
identifies unsupported faces and invalid component regions. For transparent
materials the paint model explicitly marks unmodeled extra detail coverage as
uncertain rather than claiming exact visibility.

The design atlas is `samples/topology/node-design-system/input.yaml`; the
five-node relationship example is `samples/topology/technical-system/input.yaml`.
Both use engine placement without authored coordinates. Surface presets are
reused from the embedded theme, not individually authored SVGs.

## What the reference projects prove

Research pins:

- [open-diagram](https://github.com/lukendeasy/open-diagram/tree/3d281382eeae250069fdd19e6b72546cc2d95834), MIT, Luke Deasy.
- [isometric-game-skills](https://github.com/0xheycat/isometric-game-skills/tree/6d2ddb08f2aac81005b62a3e5ebc9caeefc4dd8d), MIT, 0xheycat.

| Evidence | Useful mechanism | Local treatment |
| --- | --- | --- |
| open-diagram `blocks.py`: Block/Tile/Resource/Panel/Row | Measure words, headers, body sections, footer, status and icons before choosing dimensions; do not reduce width below measured need | Reuse our font-backed metrics. Content-first sizing, headers/rows/cells and final-width observations are integrated |
| `fonts.py`, bundled Inter resources | Deterministic measurements and explicit font licensing | Keep our bound Source Sans Pro path; do not add a second font engine or copy fonts unnecessarily |
| `diagram.py`: columns, relative placement, ring | Layout uses measured blocks; ring checks all rectangle pairs | Analytic ring clearance adopted with MIT notice. Existing relative/track APIs retained |
| `diagram.py`: endpoint buckets, straighten, tracks, labels, checks | Treat endpoint order, lanes and label placement as connected problems | Compare against existing silhouette-aware routing; keep named ports and authored path constraints |
| `theme.py`, Panel/Tile rendering | Hierarchy, shallow depth, status text plus dash, unified spacing | Adopt construction and information hierarchy, not decorative badges on every surface |
| `templates/*.json`, `templates/README.md` | Offline icons, service names, licensing, bounded output dimensions, minimum text size, tested previews | Preserve our asset provenance; extend final-width review. These cloud templates use explicit x/y coordinates: they do not prove arbitrary-graph auto layout |
| `mcp_server.py`: guide/template/check/describe/draw | Return useful problems, semantic description, file paths, dimensions, minimum text size and actual picture | Reuse shared CLI/MCP pipeline; ensure new DSL is discoverable. No need for another Python runtime |
| game `STYLE.md` and art-direction/object/building skills | One projection, light direction, anchor convention, palette and scale; small-size silhouette review | Apply these invariants to native vector objects. Painterly hero assets are bitmap art, not the output of its graph renderer |
| game `engine/iso.js` | Invertible 2:1 dimetric projection and row+column depth | Do not replace our 30-degree projection or spatial painter. The simple sort does not model intersecting extruded bodies |
| game `depth-sorting-occlusion` guidance | Multi-tile anchors and splitting tall objects when needed | Keep exact visible-face geometry and use tall-object regressions |
| game `pack_atlas.py`, `cleanup_alpha.py`, `build_assets.py` | Stable ordering, explicit anchors, alpha cleanup, edge extrusion, stale-file pruning, missing asset validation | Relevant to bitmap asset imports; no texture atlas is required for procedural SVG. Adopt repeatable provenance/validation, not an unnecessary raster pipeline |
| game camera/picking/pathfinding/autotile/performance skills | Separate camera transform, picking inverse, bounded culling; profile before optimizing | Existing SVG workspace remains appropriate. Navigation/gameplay algorithms are outside architecture-diagram semantics |

Verified executions at these pins: open-diagram core 56 tests, cloud 28,
portability 8, MCP helper suite 9 with 2 server-runtime tests skipped because the
optional review environment did not install the MCP runtime. An actual two-panel
render reported no problems, 640×287 and 12 px minimum text. Game engine 24 tests
passed; its skill validator checked 21 skills with no errors. These results do
not imply all upstream outputs are visually optimal.

No game artwork or scripts were copied into the product. The adapted ring
clearance mechanism retains the open-diagram license in `LICENSES/` and release
archives. Surface primitives and curved mapping are native implementations.

## Visual findings and acceptance boundaries

The first six-family atlas exposed a real failure: a tall foreground host covered
part of the compute label despite non-overlapping ground footprints. Track
layout now derives forbidden spacing intervals from projected convex envelopes
and chooses the smallest common track expansion outside them. It keeps row and
column membership and applies authored deltas afterwards. Top-down layout is
unchanged. This is conservative body separation, not a complete label/edge
composition score; captions outside the body and nested tall children require
separate acceptance.

The atlas is one part of product quality. The release also integrates content
hierarchy, final-width typography observations, graph/route/label evaluation,
explicit incremental layout state and the shared default design workflow.
See the validation record below for regression evidence and limits.

## Structured information, not just surface decoration

The shared renderer now consumes `Content.Header`, `Rows`, `RowColors`, `Cells`
and `CellColors`; the previous primitive dispatch ignored rows, and flattening
omitted cells entirely. Box titles occupy the top, rows the right wall, and cells
a top-face grid below the title. Rounded faces use their actual outline clips.
SVG text positions, projected content observations and fitting consume the same
layouts. Cells receive separate padding observations; two-dimensional spacing
avoids the old single-column diagnostic assumption. Source-owned dimensions
stay fixed; shape-inherited geometry can grow before layout.

`samples/topology/structured-nodes` supplies only content and row layout. It is
reviewed at 960, 576 and 320 px. At 960 px the semantic hierarchy is visible;
at 576 px side-row text is too small for comfortable reading, and at 320 px it
is an overview only. This density limit is exposed in the final-width report and documented beside
the full-size SVG link; the narrow inline image is not certified for body-text
reading. The default workflow measures the emitted text and recommends a wider
delivery size rather than silently shrinking it further.


Group captions now share a text contract between automatic substrate sizing,
scene lowering and the SVG renderer. This fixes the old 11 px reservation vs
13 px rendering mismatch and lost family/weight. Bound-font and multiline free
captions share baseline positions and projected observations; CJK fallback
remains explicitly estimated. The `group-content` fixture covers a long English
caption and a Chinese/English multiline caption without authored dimensions.

The unchanged historical `samples/bench/bad-occlusion.yaml` now clears caption
occlusion in the first layout, with repair disabled. The current corpus label
is updated to reflect that output; its historical source is preserved. A new
`bad-fixed-caption.yaml` retains a real constrained failure for detection and
patch-actionability checks. Native rendering at the parent commit and this
implementation confirms the caption moves off the child wall onto the substrate.
The replacement failure's emitted padding patch clears its target (1/1).

The completed workflow and regression boundaries are recorded in [design quality validation](design-quality-validation.md).
