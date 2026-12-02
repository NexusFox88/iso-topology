# Working on iso-topology

This repository implements a local architecture-diagram renderer, a Go library,
a CLI, an MCP server, and the embedded Studio editor. Read this file before
changing code. For a development setup, see [CONTRIBUTING.md](CONTRIBUTING.md).

## Find the right code

| Task | Start here |
| --- | --- |
| Public Go API and compatibility | `api_*.go`, `tests/compat/` |
| Scene types, parsing, theme resolution | `internal/engine/dsl.go`, `parse.go`, `themes.go` |
| Layout, lowering, isometric/plan rendering | `internal/engine/layout*.go`, `lower.go`, `render.go`, `plan*.go` |
| Connectors, visibility, labels | `internal/engine/connector_*.go`, `spatial_*.go`, `screen_*.go` |
| Validation, evaluation, repair | `internal/engine/validate*.go`, `planeval*.go`, `repair*.go` |
| Source editing and field schemas | `internal/engine/editops.go`, `fields.go`, `yamledit/` |
| D2 compilation | `internal/d2input/compile.go` |
| PNG export and external processes | `internal/raster/` |
| Geometry primitives and icons | `iso25d/` |
| Font resources and measurement | `textmetrics/` |
| CLI commands and Studio HTTP API | `cmd/isotopo/`; handlers are in `serve.go` |
| MCP tool contracts | `cmd/isotopo-mcp/` |
| Studio HTML, CSS, JavaScript | `studio/`; embedded by `studio/assets.go` |
| Built-in theme YAML | `themes/`; embedded by `themes/assets.go` |
| Product documentation and generators | `docs/`, `tools/gen-docs/`, `tools/gen-discovery/` |

See [the architecture map](development/architecture.md) for data flow and the
internal engine's navigation map. Do not import `internal/` from public clients.
The published Go module path remains `github.com/MarkovWangRR/iso-topology`.
The GitHub repository is `NexusFox88/iso-topology`; these identities are distinct.

## Preserve the contracts

- Keep public signatures, constants, methods, field names, YAML/JSON tags,
  defaults, errors, output ordering, and mutation behavior stable unless the task
  explicitly changes them. Root API functions delegate; algorithms belong inside.
- Do not write resolved layout coordinates into the authored document during a
  preview or diagnostic. Follow the ownership rules in `resolved_scene.go`.
- Keep world, SVG, and browser coordinates distinct. Rendered labels, routes,
  reports, and hit regions must refer to the same submitted geometry.
- Preserve source comments and unrelated fields when editing YAML. Use the
  existing editing layer rather than parsing and serializing the whole file.
- The public `RoleNames` variable is mutable. Its initialization-time binding in
  the facade preserves replacement of the slice as well as element edits.
  Do not copy it into a separate runtime configuration.
- Studio previews operate on submitted source; file-save endpoints deliberately
  write the served file. Preserve stale-response and new-input protection.
- Preserve native and WASM builds. Keep OS-dependent code behind the existing
  build tags or in the appropriate boundary module.
- Existing root type aliases retain the public source API and methods. Add or
  change an export deliberately, and update the compatibility tests with it.

## Verify the change

Run commands from the repository root. The complete Go suite is `go test ./...`.
**`go test .` no longer runs the renderer's tests.**

| Changed area | Required verification |
| --- | --- |
| Go code or public API | `scripts/check.sh core` |
| Geometry, layout, routing, text | Core checks plus `scripts/check.sh wasm`; inspect relevant sample SVGs |
| Studio, embedding, or serve handlers | Core checks plus `scripts/check.sh studio` |
| DSL, capabilities, samples, documentation | `scripts/check.sh docs`; commit regenerated artifacts |

For focused tests and optional rasterizer/fuzz gates, see
[testing](development/testing.md). Golden updates are intentional product changes:
use `go test ./internal/engine -run 'TestGolden/<category>/<sample>' -update`,
inspect the output, and never refresh all goldens to hide a regression.

## Source and generated files

Edit implementations and source pages first. `tools/gen-docs` generates the
capabilities, schema, icon/sample indexes, root `llms.txt`, and the capability
section of the prompt template. `tools/gen-discovery` generates discovery files
under `docs/`. Never fix a generated file without fixing its source.

Keep scratch notes and screenshots in ignored `tmp/`. Do not commit binaries,
credentials, browser profiles, or temporary render output. Do not change a
contributor's Git identity or install machine-specific hooks as part of setup.
For this repository's publishing workflow, authenticate GitHub as `NexusFox88`
and verify the authenticated login before writing to GitHub.
