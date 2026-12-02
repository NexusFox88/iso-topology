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
- [Architecture](development/architecture.md): module boundaries and data flow.
- [Testing](development/testing.md): focused tests, full gates, golden workflow.
- [Renderer extension guide](docs/guides/extending.md): adding shapes, fields,
  composition features, or layout engines.
- [Documentation maintenance](docs/MAINTAINING.md): local site preview and publishing.

The root Go package is the stable library interface. Keep CLI and MCP consumers
using that interface; add implementation inside the owning module. The root
aliases and forwarding functions preserve existing source imports, signatures,
and method sets. Do not start a second implementation in a facade function.

Choose the owning domain before adding code: `layout` resolves positions,
`routing` resolves connector geometry and label placement, `render` emits output,
`diagnostics` evaluates it, and `editing` changes authored source. Shared scene
and geometry contracts sit below those domains. See the architecture map for
the enforced dependency direction and integration-test locations.

## Before submitting

```sh
scripts/check.sh core
```

Use the additional gates in [the test matrix](development/testing.md) for the
areas you changed. A green Go suite does not replace browser interaction tests
or inspection of an intentionally changed visual result.

For generated documentation changes, run both generators and include their
outputs. Do not update golden SVGs during a behavior-preserving refactor. When
an output change is intentional, update only the affected sample and include a
before/after explanation in the change description.

Keep commits focused. Explain the user-visible behavior, the relevant design
choice, the checks you ran, and any checks that could not run. The existing
GitHub release workflow owns binary releases; a source push is not a versioned
release.
