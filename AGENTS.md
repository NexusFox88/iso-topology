# Working on iso-topology

This repository implements a local architecture-diagram renderer, a Go library,
a CLI, an MCP server, and the embedded Studio editor. Read this file before
changing code. For a development setup, see [CONTRIBUTING.md](CONTRIBUTING.md).

## Find the right code

| Task | Start here |
| --- | --- |
| Public Go API and compatibility | `api_*.go`, `tests/compat/` |
| Authored model, parsing, themes | `internal/model/`, `internal/input/`, `internal/style/` |
| Scene lowering and layout | `internal/scene/`, `internal/layout/` |
| SVG/HTML, interaction, paint order | `internal/render/`; `connectors.go`, `labels.go`, `spatial_painter.go` |
| Connector routing, visibility, label placement | `internal/routing/`; `iso_scene.go`, `iso_route.go`, `plan_route.go` |
| Validation and observed-output diagnostics | `internal/diagnostics/`; `validate*.go`, `route_quality.go`, `issuediff.go` |
| Repair, composition, source edits, field schemas | `internal/editing/`; `editops.go`, `move.go`, `structure.go`, `set_field.go`, `field_schema.go`; `yamledit/` |
| Render reports with repair suggestions | `internal/engine/` (coordination only) |
| Shared geometry, text, route quality | `internal/geometry/`, `internal/typography/`, `internal/quality/` |
| Capability catalog and SVG inspection | `internal/catalog/`, `internal/svgdoc/` |
| Cross-domain golden and edit regressions | `tests/integration/` |
| Dependency direction contracts | `tests/architecture/` |
| D2 compilation | `internal/d2input/compile.go` |
| PNG export and external processes | `internal/raster/` |
| Geometry primitives and icons | `iso25d/` |
| Font resources and measurement | `textmetrics/` |
| CLI commands and Studio HTTP API | `cmd/isotopo/`; handlers are in `serve.go` |
| MCP tool contracts | `cmd/isotopo-mcp/` |
| Studio HTML, CSS, JavaScript | `studio/`; embedded by `studio/assets.go` |
| Built-in theme YAML | `themes/`; embedded by `themes/assets.go` |
| Product documentation and generators | `docs/`, `tools/gen-docs/`, `tools/gen-discovery/`, `tools/gen-doc-images/` |

See [the architecture map](development/architecture.md) for data flow and the
domain dependency rules. Do not import `internal/` from public clients.
The Go module and GitHub repository use `github.com/NexusFox88/iso-topology`.
The owner authorized this module migration on 2026-12-03. Keep imports, install
commands, schema URLs and generated documentation aligned with that identity.

## Preserve the contracts

- Keep public signatures, constants, methods, field names, YAML/JSON tags,
  defaults, errors, output ordering, and mutation behavior stable unless the task
  explicitly changes them. Root API functions delegate; algorithms belong inside.
- Do not write resolved layout coordinates into the authored document during a
  preview or diagnostic. Follow the ownership rules in `internal/scene/resolved_scene.go`.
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

## Keep the domains separate

Dependencies flow from orchestration to editing, diagnostics, rendering,
routing/layout, scene/style, and shared data/geometry. `tests/architecture`
enforces these boundaries. `internal/engine` coordinates reports with repair
suggestions; it must not become a home for rendering or editing algorithms.

Place SVG serialization in `render`, route decisions in `routing`, and pure
shared scoring in `quality`. Routing must not import `svgdoc`: shared stroke
bounds belong in `geometry`, and SVG viewport adapters belong in `render`.
An `IsoRouter` owns one request; process its connectors in authored order so
fan-out and crossing costs see the same earlier routes. Observation flags must
never change the final drawable path. Share internal contracts through the lowest
responsible owner; do not introduce reverse imports or duplicate implementations.
Diagnostics owns read-only observations and issue classification. Editing owns
candidate mutations, acceptance/rollback, and source persistence. Diagnostics
must not import `yamledit`; editing must not inspect SVG directly. Use
`scene/tree.go` for shared traversal, ancestry, and offset reads.
`DiffIssues` matches path/message with duplicate counts; `MarkRepairable` matches
severity/path/message membership. Do not unify these different contracts.

Keep authored model flags private. Internal state accessors preserve the public
struct shape; they are not new facade exports. `internal/model` deliberately
retains the package name `isotopo` to preserve strict-decoder error text; import
it explicitly as `model`.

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
use `go test ./tests/integration -run 'TestGolden/<category>/<sample>' -update`,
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

Documentation topology images are generated from the manifest in
`tools/gen-doc-images/`. Run its generator and inspect the 320/576/1600px review
images when changing routes or examples. The docs gate checks source provenance
and pixel visibility; golden equality alone is not visual acceptance. Keep
historical evaluation evidence immutable and classify screenshots separately.

## Optional advanced node appearances

Forma-backed node appearances are an explicit opt-in visual capability. Do not
automatically replace ordinary nodes, alter existing default styling, or change
ordinary layout/routing behavior as a side effect of this integration. Product
UI calls this capability “node appearance”; users need not understand Forma.
Use demanding Data + AI architectures with cross-group dependencies, fan-out,
fan-in, feedback cycles and incremental edits as visual acceptance cases. Small
smoke tests remain useful but do not establish visual quality.

## Agent-first product entry

The primary promise is saving user time: install/connect, describe the architecture,
see a rendered diagram, then iterate on the saved project. Quickstart, README and
homepage must not require users to author YAML or learn rendering internals before
the first result. First-time installation commands must be visible before setup
commands; do not hide required installation in a collapsed section or assume it
has already happened. Quickstart assumes readers already have a coding agent;
do not repeat assistant installation, account signup, or login instructions.
Make both iso-topology installation routes visible at the start: a complete request
for the agent to install and draw, and an explicit manual installation/setup path.
Explain where to paste commands or prompts and what successful output looks like.
The agent authors/checks source; Studio is optional refinement.
Verify this with real client tool calls and source/state handoff, not only install
smoke tests. Maintained docs must not depend on the hosted GitHub Pages editor.

Agent setup must not assume a particular harness. Provide current, documented
client integrations plus a portable local stdio MCP configuration and a CLI path.
Distinguish configuration compatibility from real model-driven acceptance.
