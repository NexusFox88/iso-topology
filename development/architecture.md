# Architecture and ownership

iso-topology turns authored YAML, JSON, or D2 into a rendered scene, an editable
source document, and diagnostics. The CLI, MCP server, and Studio use the same
library pipeline. The source document remains the user's durable artifact.

## Package boundaries

```text
cmd/isotopo       cmd/isotopo-mcp       external Go clients
      \                  |                  /
                  root isotopo API
                  /       |       \
 internal/d2input   internal/engine   internal/raster
                         |
       iso25d · textmetrics · yamledit · studio · themes
```

The engine also uses `internal/d2input` for D2 input and graph layout. Raster
integration tests exercise the engine's SVG through `internal/raster`; scene
geometry itself does not require a rasterizer.

| Module | Owns | Must not own |
| --- | --- | --- |
| Root `api_*.go` | Public signatures, aliases, compatibility binding | Layout or rendering algorithms |
| `internal/engine` | Authored scene model, scene resolution, rendering, diagnostics, editing | CLI dispatch and HTTP request handling |
| `internal/d2input` | D2 compiler and layout adapter | Studio state or source file saves |
| `internal/raster` | Rasterizer discovery, subprocesses, PNG cropping | Scene layout decisions |
| `iso25d` | Primitive geometry, projection, icons | CLI/MCP transport |
| `textmetrics` | Fonts, measured text geometry | Browser UI state |
| `yamledit` | Source-preserving YAML edits | Diagram rendering |
| `studio`, `themes` | Embedded assets at their existing source paths | Importing the engine |
| `cmd/isotopo` | Flags, commands, file I/O, local HTTP endpoints | Duplicating core algorithms |

The module path remains `github.com/MarkovWangRR/iso-topology` for existing Go
consumers. The repository lives at `github.com/NexusFox88/iso-topology`.

## Follow a scene through the engine

1. `load.go`, `parse.go`, and `translate.go` turn input into a `Document`.
   YAML/JSON normalization and named-theme resolution happen during parsing;
   D2 first passes through `internal/d2input`.
2. `resolved_scene.go`, `layout*.go`, and `lower.go` resolve layout and expand
   groups/stacks without baking preview coordinates into the authored document.
3. `render.go` and `planview.go` choose the projection. `flatten.go` and `iso25d`
   produce primitives; `inject*.go`, `connector_*.go`, `spatial_*.go`, and
   `screen_*.go` assemble connectors, visibility, and text.
4. `scene_result.go` returns submitted SVG and associated geometry.
   `RenderSceneWithInteraction` includes the interaction model;
   `RenderSceneWithReport` associates diagnostics with observed output.
   Some body/content diagnostic resolvers remain separate: do not assume every
   report field comes from one fully unified geometry pass.
5. `editops.go`, `route_edit.go`, `fields.go`, and `repair_source.go` apply
   source-aware edits. `yamledit` preserves comments and unrelated YAML.
6. `output.go` builds self-contained HTML using embedded `studio/` assets and
   creates per-part source fragments. CLI commands write the exported files.

## CLI navigation

- `main.go`: command dispatch and process exit behavior.
- `flags.go`: flag state, parsing, usage text.
- `render.go`: render, preview, and snapshot commands.
- `diagnostics.go`: validate, evaluate, repair, capabilities.
- `files.go`: source loading, classification, and file writes.
- `serve.go`: Studio routes, submitted-source rendering, disk read/write.

These files remain one command package. This keeps the existing flag lifecycle
and command behavior intact while making the HTTP surface easy to locate.

## Why the engine remains one package

The renderer has tightly connected layout, projection, routing, occlusion, and
text-placement calculations. This refactor separates its public interface and
independent adapters; it does not pretend these calculations are independent
packages. Prefixes such as `connector_`, `plan_`, and `spatial_` identify their
current implementation families.

Further extraction should start with a concrete input/output contract and a
one-way dependency graph. Do not export private helpers merely to move files,
or introduce packages that import each other. Keep geometry and its regression
tests together. Preserve the public facade and run the compatibility suite.

## Test ownership and resources

White-box engine tests live beside the engine. Their `TestMain` changes only the
package test process's working directory to the repository root, preserving
existing `samples/` fixture paths and golden-update destinations. Production
code never changes directory. External client contracts live in `tests/compat`.

`studio/assets.go` and `themes/assets.go` own `go:embed` at the resource source
locations. There are no copied asset trees or runtime dependencies on the
checkout. The embedded assets ship in CLI and MCP builds as before.
