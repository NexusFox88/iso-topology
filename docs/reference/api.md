---
title: "Go library and APIs"
description: "Parse, render, validate, and edit diagrams through the programmable interfaces."
---

Look up the [complete Go signatures](/reference/functions) or [Studio HTTP endpoints](/reference/http).

Use this reference to embed parsing, rendering and source editing in your application. The table below links to the relevant interfaces.

| Surface | What it is | Contract |
|---|---|---|
| **DSL** (input format) | the YAML / JSON / d2 you author or an agent generates | [CAPABILITIES.md](../agent/CAPABILITIES.md) (generated) · [dsl.schema.json](../agent/schema/dsl.schema.json) (generated) · [YAML](./dsl-yaml.md) · [d2](./dsl-d2.md) · [Style/Theme](./dsl-theme.md) |
| **Go library** | import the engine — parse, render, validate, **and edit** DSL | **this page (below)** · generated godoc on [pkg.go.dev](https://pkg.go.dev/github.com/NexusFox88/iso-topology) |
| **HTTP API** | the Studio server's `/api/*` endpoints | [studio.md → Endpoints](../guides/studio.md#endpoints-for-tooling) |
| **CLI** | the `isotopo` command | [cli.md](./cli.md) |
| **MCP** | tool server for Claude / Cursor / any MCP client | [MCP.md](../agent/MCP.md) |

> The Go API is documented on
> [pkg.go.dev/github.com/NexusFox88/iso-topology](https://pkg.go.dev/github.com/NexusFox88/iso-topology)
> — select the version matching your dependency. Tagged GoDoc can lag these main-branch docs. The sections below are the
> hand-written tour.

---

## Go library

Module path: `github.com/NexusFox88/iso-topology`

```bash
go get github.com/NexusFox88/iso-topology@latest
```

Three things you can do with the library:

1. **Render** a DSL document to SVG — [Quick example](#quick-example)
2. **Edit** a DSL document by applying direct-manipulation ops (drag, set field,
   add/delete/duplicate) while preserving comments — [Editing for embedders](#direct-manipulation-editing-for-embedders)
3. **Introspect** the DSL contract — `CapabilityReport()`

### Quick example

```go
package main

import (
    "fmt"
    "os"
    isotopo "github.com/NexusFox88/iso-topology"
)

func main() {
    yaml := []byte(`
canvas: {background: "#FAFBFC", grid: iso}
nodes:
  scene:
    shape: composite
    parts:
      - id: api
        shape: rectangle
        geom: {w: 120, d: 80, h: 30}
        label: API
      - id: db
        shape: cylinder
        offset: {wx: 200, wy: 0}
        geom: {w: 100, d: 100, h: 36}
        label: DB
    connectors:
      - {from: api, to: db, arrow: triangle}
`)
    // One-shot: validate + render any DSL text (yaml | json | d2) to one SVG.
    svg, issues, err := isotopo.RenderSource("yaml", yaml)
    for _, i := range issues {
        fmt.Fprintln(os.Stderr, i.Severity, i.Path, i.Message)
    }
    if err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
    fmt.Print(svg)
}
```

`RenderSource` is the convenience entry. For finer control (intercept a stage,
render per-part, pick the layout engine) use the pipeline functions in
[Public API surface](#public-api-surface).

### Consume the emitted scene

Read [Consume the emitted scene](./diagnostics.md#consume-the-emitted-scene) for the complete emitted-result contract and its scope.

### Observe content fitting

Read [Observe content fitting](./diagnostics.md#observe-content-fitting) for the complete emitted-result contract and its scope.

### Observe connector geometry

Read [Observe connector geometry](./diagnostics.md#observe-connector-geometry) for the complete emitted-result contract and its scope.

### Direct-manipulation editing (for embedders)

See [source editing](./editing.md#direct-manipulation-editing-for-embedders) for operations, error handling and persistence.

### Public API surface

Pipeline (each step is a separate function so you can intercept any stage):

```go
// 1. Parse input
isotopo.Parse(data []byte) (*Document, error)        // YAML or JSON auto-sniffed
isotopo.ParseYAML(data []byte) (*Document, error)
isotopo.ParseJSON(data []byte) (*Document, error)
isotopo.LoadInput(ctx, format string, data []byte, engine LayoutEngine) (*Document, error) // yaml|json|d2

// 2. For .d2 input: compile then translate
isotopo.CompileD2(ctx, src string, engine LayoutEngine) (*d2target.Diagram, error)
isotopo.Translate(diag *d2target.Diagram, opts *RenderOpts) *Document

// 3. Validate (optional)
isotopo.Validate(doc *Document) []Issue
isotopo.UnknownKeyIssues(data []byte) []Issue        // misspelled/unknown DSL keys

// 4. Render
isotopo.Render(n *Node, theme *Theme) string                          // single node, no canvas
isotopo.RenderWithCanvas(n, theme, canvas, anns) string                // scene with backdrop + callouts
                                                                       //   (canvas.Projection == "top" → flat plan view)
isotopo.RenderDocument(doc *Document) map[string]string                // every node → SVG
isotopo.RenderScene(doc *Document) SceneResult                        // SVG + routes + final screen labels
isotopo.RenderSceneWithInteraction(doc *Document) SceneResult         // same submitted scene + world interaction model
isotopo.RenderSceneWithReport(doc *Document) (SceneResult, RenderReport)
isotopo.RenderParts(doc *Document) map[string]string                   // atomic per-part SVGs
isotopo.NodeHTML(id, svg, yamlFragment string) string                  // self-contained viewer page for ONE node (svg + source)
isotopo.NodesIndexHTML(ids []string) string                            // gallery index page linking every per-node view
isotopo.RenderPlan(n, theme, canvas, anns) string                      // flat top-down plan view directly
```

One-shot render + the stateless edit contract (the embedding surface):

```go
isotopo.RenderSource(format string, src []byte) (svg string, issues []Issue, err error)
isotopo.ApplyOp(format string, src []byte, op EditOp) (newSrc []byte, svg string, issues []Issue, err error)
isotopo.ApplyOpText(format string, src []byte, op EditOp) (newSrc []byte, err error)
```

Layout evaluation — score the connection quality from the flat geometry
(see [`isotopo evaluate`](./cli.md)):

```go
isotopo.EvaluatePlan(n, theme, canvas) *PlanReport          // plan-router routes
isotopo.EvaluateIso(n, theme, canvas) *PlanReport           // the engine's REAL routes
isotopo.EvaluatePlanText(format string, src []byte) (*PlanReport, error)
isotopo.EvaluateIsoText(format string, src []byte) (*PlanReport, error)
isotopo.RenderPlanAnnotated(n, theme, canvas) (svg string, report *PlanReport)  // plan view + red problem marks
```

Auxiliary:

```go
// Document model
doc.Scene() *Node                       // resolves the topology-level composite
isotopo.PartIDs(doc) []string           // every renderable part id
isotopo.PartFragments(doc) map[string]*Document  // each part as a standalone doc
isotopo.MarshalFragmentYAML(d) ([]byte, error)

// Resolve what the renderer actually uses (cascade + layout) for a part —
// the basis of Studio's "effective value" hints.
isotopo.ResolvePartStyle(doc *Document, id string) *Style
isotopo.ResolvePartGeom(doc *Document, id string) (w, d, h float64, ok bool)
isotopo.ResolvePartOffset(doc *Document, id string) (wx, wy, wz float64, ok bool)

// Theme cascade
isotopo.ResolveStyle(theme, shape, preset string, override *Style) *Style
isotopo.MergeStyle(base, over *Style) *Style

// Iso lowering
isotopo.Flatten(n *Node, theme *Theme) (shape string, opts iso25d.ConvertOpts)

// Introspection
isotopo.CapabilityReport() Capabilities
```

### Types worth knowing

| Type | What it is |
|---|---|
| `Document` | top-level parsed DSL (Canvas + Theme + Nodes + Annotations) |
| `Node` | one element. `Shape == "composite"` makes it a scene; nested `Parts` allowed |
| `CompositePart` | one sub-element inside a composite |
| `EditOp` | one direct-manipulation edit for `ApplyOp`/`ApplyOpText` (see table above) |
| `Stack` | replicate a part N times vertically |
| `Connector` | directed line between parts |
| `Annotation` | screen-space callout with a leader line |
| `Canvas` | document-level backdrop (`background`, `grid`, `gridColor`, `gridStep`, `projection`) |
| `Theme` | document-level default Style with optional per-shape overrides |
| `Style` | `{palette, stroke, text, effects}` — see [Style/Theme](./dsl-theme.md) |
| `Issue` | a validation finding: `{Severity, Path, Message, Suggest}` |
| `PlanReport` | layout-quality scorecard from `EvaluatePlan`/`EvaluateIso` (crossings, edges-through-nodes, backward edges, bends, length, flow axis) |
| `LayoutEngine` | `LayoutDagre` (default) or `LayoutELK` |

### Sub-package: `yamledit`

`github.com/NexusFox88/iso-topology/yamledit` — comment- and
format-preserving text surgery on DSL source. `ApplyOp` is built on it; import it
directly only if you need a single operation (e.g. just `SetField`). Every
function takes the source string and returns the edited string, touching only
the lines it must:

```go
import "github.com/NexusFox88/iso-topology/yamledit"

out, ok := yamledit.SetField(src, line, []string{"style","palette","top"}, "#FFF")
```

Notable functions: `SetField`, `UpsertInlineKey`, `UpsertInlineList`,
`FreezeLayoutText`, `AddPart`, `DeletePart`, `DuplicatePart`,
`FindPartIDLine`, `FindConnectorLine`, `FindCanvasLine`, `ReadPath`. Full list
on [pkg.go.dev](https://pkg.go.dev/github.com/NexusFox88/iso-topology/yamledit).

### Sub-package: `iso25d`

The low-level iso renderer, if you want geometry without the DSL:

```go
import "github.com/NexusFox88/iso-topology/iso25d"

svg := iso25d.Convert2DTo25D("cylinder", iso25d.ConvertOpts{
    Width: 100, Depth: 100, Height: 40,
    TopFill: "#FFF", LeftFill: "#888", RightFill: "#BBB",
})
```

### Browser / WASM

The engine compiles for `GOOS=js GOARCH=wasm`, so `RenderSource` and
`ApplyOp`/`ApplyOpText` can run **client-side** for local editing and preview. The
only filesystem touch — inlining a local-file icon — is build-tagged off in the
js build and degrades to passing the reference through, so a wasm build never
fails on a local icon. Inline local icons as `data:` URIs before handing the DSL
to the module if you need them in the browser.


### Measured connector labels

Read [Measured connector labels](./diagnostics.md#measured-connector-labels) for the complete emitted-result contract and its scope.

### Top projection node titles

Read [Top projection node titles](./diagnostics.md#top-projection-node-titles) for the complete emitted-result contract and its scope.

### Plan route separation

Read [Plan route separation](./diagnostics.md#plan-route-separation) for the complete emitted-result contract and its scope.

### Plan title clearance and local movement

Read [Plan title clearance and local movement](./diagnostics.md#plan-title-clearance-and-local-movement) for the complete emitted-result contract and its scope.

### Automatic plan routes around unresolved titles

Read [Automatic plan routes around unresolved titles](./diagnostics.md#automatic-plan-routes-around-unresolved-titles) for the complete emitted-result contract and its scope.

### Isometric route clearance and conservative repair

Read [Isometric route clearance and conservative repair](./diagnostics.md#isometric-route-clearance-and-conservative-repair) for the complete emitted-result contract and its scope.
