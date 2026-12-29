# Contributing to iso-topology

Start with a reproducible diagram or a concrete user interaction. Include the
source, expected behavior, and a screenshot for visual issues. Keep behavior
changes separate from structural refactors so reviewers can assess each one.

## Set up

Install the Go version declared in `go.mod` (currently Go 1.25), then run:

```sh
go mod download
go run ./cmd/isotopo capabilities
go run ./cmd/isotopo render samples/topology/ai-platform/input.yaml ./tmp/preview
go run ./cmd/isotopo serve samples/topology/ai-platform/input.yaml
```

Studio can save edits to the file it serves. Copy a sample into `tmp/` first if
you want to experiment without changing the fixture. SVG rendering needs no
browser. PNG checks require a supported rasterizer; Studio browser tests require
Chrome/Chromium, Python 3, and `websocket-client`.

## Navigate the repository

- [AGENTS.md](AGENTS.md): task-to-code map and development constraints.
- [Renderer extension guide](docs/guides/extending.md): adding shapes, fields,
  composition features, or layout engines.
- [Product documentation](docs/README.md) and [examples](samples/README.md).

The root Go package is the stable library interface. Keep CLI and MCP consumers
using that interface; add implementation inside the owning module. The root
aliases and forwarding functions preserve existing source imports, signatures,
and method sets. Do not start a second implementation in a facade function.

Choose the owning domain before adding code: `layout` resolves positions,
`routing` resolves connector geometry and label placement, `render` emits output,
`diagnostics` evaluates it, and `editing` changes authored source. Shared scene
and geometry contracts sit below those domains. [Dependency tests](tests/architecture/) enforce this
direction. Put cross-domain regressions in [integration tests](tests/integration/).

## Before submitting

```sh
scripts/check.sh core
```

| Change | Additional checks |
| --- | --- |
| Layout, geometry, routing or text | `scripts/check.sh wasm` and inspect the affected diagrams |
| Studio or its HTTP handlers | `scripts/check.sh studio` |
| DSL, samples, capabilities or documentation | `scripts/check.sh docs` |

Preview documentation with `mint dev` from `docs/`. Keep private planning
and review material outside the checkout.

For generated documentation changes, run `go run ./tools/gen-docs`
and `go run ./tools/gen-discovery` and include their
outputs. Do not update golden SVGs during a behavior-preserving refactor. When
an output change is intentional, update only the affected sample and include a
before/after explanation in the change description.

Keep commits focused. Explain the user-visible behavior, the relevant design
choice, the checks you ran, and any checks that could not run. The existing
GitHub release workflow owns binary releases. See the [release guide](distribution/RELEASING.md)
for versioning, publishing the CLI and integrations, checking public installs
and recovering from a partial release.
