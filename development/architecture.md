# Architecture and ownership

iso-topology turns authored YAML, JSON, or D2 into rendered diagrams, editable
source, and diagnostics. The Go library, CLI, MCP server, and Studio share one
pipeline. The authored source remains the user's durable artifact.

## Domain boundaries

The root `api_*.go` files preserve the public Go API. They delegate directly to
the owning domain. `internal/engine` contains only report orchestration: it joins
rendered results, diagnostics, and repair suggestions. Domain packages never
import that coordinator.

```mermaid
flowchart TD
    Clients[Go clients / CLI / MCP / Studio] --> API[Root public API]
    API --> Engine[engine: report coordination]
    API --> Editing[editing: source changes and repair]
    API --> Diagnostics[diagnostics: validation and evaluation]
    API --> Render[render: SVG / HTML / interaction]
    Engine --> Editing
    Engine --> Diagnostics
    Engine --> Render
    Editing --> Diagnostics
    Diagnostics --> Render
    Render --> Routing[routing: connector and label geometry]
    Render --> Layout[layout: positions and graph solving]
    Routing --> Quality[quality: pure scoring]
    Layout --> Scene[scene: lowering and geometry observation]
    Routing --> Scene
    Quality --> Scene
    Scene --> Foundations[model / style / geometry / typography]
```

The diagram shows the main dependency direction, not every utility import.
`tests/architecture` checks explicit allowed internal imports, including files
behind native and WASM build tags.

| Package | Responsibility and entry points |
| --- | --- |
| `internal/model` | Authored document/DSL, options, tokens, issues, private authored/generated state |
| `internal/input` | `LoadInput`, `Parse`, D2 translation and input normalization |
| `internal/style` | Theme resolution, flattening style into primitives, icon loading, role binding |
| `internal/catalog` | Capability discovery from accepted input and style contracts |
| `internal/geometry` | Projection and numeric primitives, clipping, intersection, bounds |
| `internal/typography` | Measured text blocks and shared screen-label records |
| `internal/svgdoc` | SVG scanning and output inspection utilities |
| `internal/scene` | Lowering groups/stacks, offsets, tree walking, scene cloning and body/content observations |
| `internal/layout` | Graph layout, force/ELK adapters and resolved positions |
| `internal/quality` | Pure plan scoring and shared defect records used by routing and diagnostics |
| `internal/routing` | Anchors, ports, connector paths, visibility, provenance, label placement, route refinement |
| `internal/render` | SVG serialization, compositing, plan/isometric assembly, HTML, interaction models |
| `internal/diagnostics` | Structural validation, lint, readability, overlap, fit and route evaluation |
| `internal/editing` | Source operations, field schemas, repair, composition, source-preserving patches |
| `internal/engine` | `BuildRenderReport`, `RenderSceneWithReport`: report and repair coordination |
| `internal/d2input` | D2 compiler/layout adapter |
| `internal/raster` | Rasterizer discovery, subprocesses and PNG cropping |

Rendering consumes routing decisions; routing never emits SVG markup or imports
rendering. Shared plan scores live in `quality` because route acceptance and
user-facing diagnostics need the same math. Diagnostics can observe rendered
geometry but cannot invoke source edits. Repair and report orchestration sit
above diagnostics, which avoids a render/diagnose/repair dependency cycle.

An internal exported helper is not a new public Go API. Only deliberate aliases
and forwarders in the root facade expose a contract to external callers. Avoid
adding a facade alias merely to make tests convenient.

## Routing and rendering navigation

Routing owns decisions about paths and text placement. Rendering consumes those
results and owns SVG serialization, layer insertion, viewport expansion, and
submitted-paint bookkeeping. The routing package cannot import `svgdoc`; shared
analytic stroke bounds live in `geometry` and return a geometric rectangle.

| Work | Owner |
| --- | --- |
| Scene-level anchors, nested endpoint promotion, fan-out counts | `routing/iso_scene.go`, `routing/anchors.go` |
| Isometric paths, authored bends/waypoints, clipping, provenance | `routing/iso_route.go`, `routing/connector_provenance.go` |
| Obstacle-aware orthogonal search | `routing/orthogonal_search.go` |
| Plan route selection and cost | `routing/plan_route.go`; refinements in `plan_route_*.go` |
| Connector, plan-title, and screen-label placement | `routing/connector_text_*.go`, `plan_text*.go`, `screen_label_compact.go`, `textplace.go` |
| Plan footprints after layout | `layout/resolved_scene.go`, `scene/plan_geometry.go` |
| Connector paths, arrows, overlays, viewport adaptation | `render/connectors.go` |
| Measured connector/plan text emission and screen labels | `render/labels.go`, `render/screen_labels.go` |
| Backgrounds and annotations | `render/background.go`, `render/annotations.go` |
| Visibility markup and paint order | `render/connector_visibility.go`, `spatial_painter.go`, `spatial_body_order.go` |
| Submitted geometry/paint collection | `render/routecollect.go` |

`IsoRouter` is scoped to one request and resolves connectors in authored order.
It owns channel indices and previously placed world routes, including routes
that are subsequently clipped. Its result separates final drawable points from
historical pre-clip observations: only orthogonal routes contribute `data-route`.
Straight and Bezier observations must not add that SVG attribute. Collection
and provenance flags affect observation, never path selection. The standalone
routing test covers these invariants without importing a renderer.

Plan orchestration remains in `render/plan_scene.go`: it joins resolved layout,
routing refinement, final content, and diagnostic observations. SVG painting
stays in `render/planview.go`. Painter ordering remains with rendering because
it must use actual submitted fragments and fall back to clipping atomically.

Small emitters with the same lifecycle share a file. Different solvers retain
separate files when they have distinct geometry, budgets, or acceptance rules;
file count alone is not a reason to merge them.

## Follow a scene

1. `input` builds a `model.Document` from YAML, JSON, or D2. Theme resolution uses
   `style`; D2 parsing uses `d2input`.
2. `scene` expands groups/stacks and resolves local geometry; `layout` solves
   graph positions. Preview operations must not bake resolved coordinates into
   authored input. See `internal/scene/resolved_scene.go` and the clone helpers.
3. `render` selects plan or isometric assembly. It calls `routing` for connectors,
   visibility, and text placement, then serializes the submitted geometry.
4. `RenderSceneWithInteraction` returns SVG with its interaction model.
   `engine.RenderSceneWithReport` adds diagnostics and repair suggestions.
   Some body/content diagnostic resolvers remain separate: do not assume every
   report field comes from one fully unified geometry pass.
5. `editing` changes authored source through `yamledit`, preserving comments and
   unrelated fields. It uses diagnostics to evaluate repair candidates.
6. `render` builds self-contained HTML with the embedded `studio` assets. CLI
   commands own file I/O; `raster` owns external rasterizer processes.

## Compatibility details

The published module path remains `github.com/MarkovWangRR/iso-topology`; the
repository is `github.com/NexusFox88/iso-topology`. Existing imports do not change.
Root aliases retain signatures, fields, tags, and method sets. The mutable
`RoleNames` variable remains bound to `style` through the facade so assigning a
new slice still affects validation and capability discovery.

`internal/model` retains the declared package name `isotopo` because the strict
YAML decoder includes it in error messages. Import it explicitly as `model`.
Authored/generated flags remain private fields. Internal pointer accessors allow
owners to share that state without changing public structs or serialization.
The existing private geometric type names are retained behind internal aliases.

## CLI and resource ownership

`cmd/isotopo/main.go` dispatches commands; `flags.go` parses options; `render.go`
handles render/preview/snapshot; `diagnostics.go` handles evaluation and repair;
`files.go` owns file operations; `serve.go` owns the Studio HTTP API. The command
package uses the public library rather than duplicating domain algorithms.

`iso25d` owns primitive geometry and icons; `textmetrics` owns font measurement;
`yamledit` owns YAML surgery. `studio/assets.go` and `themes/assets.go` embed files
at their source locations. Builds do not depend on a checkout at runtime.

## Test ownership

Domain tests live beside the relevant package. Tests that exercise several
stages, shared scene fixtures, source-edit sequences, raster output, and golden
SVGs live in `tests/integration`. `tests/compat` exercises the public client
surface; `tests/architecture` prevents reverse dependencies.

Migrated fixture suites use a package `TestMain` to set only the test process's
working directory to the repository root, preserving sample paths and golden
update destinations. Production code never changes directory. All original
regression entry points are retained; sample and golden baselines are unchanged.
