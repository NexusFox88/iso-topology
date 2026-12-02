---
title: "Extend the renderer"
description: "Find the implementation, preserve the public API, and verify new shapes, fields, layout engines, and composition features."
---

Start with the [repository development guide](https://github.com/NexusFox88/iso-topology/blob/main/CONTRIBUTING.md)
when changing the renderer itself. The root `api_*.go` files are the public Go
interface; implementation and white-box regression tests live in
`internal/engine/`. Run commands below from the repository root.

## Add a shape

1. Implement its geometry in `iso25d/shape_<name>.go`, following a nearby shape's
   option type, `apply<Name>` adapter, and `RenderIso<Name>` function.
2. Register the dispatch in `iso25d/shapes.go`. A fragment has no outer `<svg>`;
   scene assembly supplies that envelope.
3. For D2 input, add the mapping to `internal/engine/translate.go`'s
   `d2ShapeCatalog`. For a native-only shape, update the corresponding native
   capability entry in `internal/engine/capabilities.go`.
4. Run `go run ./cmd/isotopo capabilities` and check the accepted tokens.
   Studio's `shapeOptions()` in `internal/engine/fields.go` is derived from
   capabilities; do not introduce a second hand-maintained shape list.
5. Check `shapeClass()` in the same file so the editor exposes only meaningful
   color controls. Add the picker glyph to `studio/studio.js`'s `optGlyph`.
6. Add `samples/node/<name>/input.yaml` or a topology scene that exercises the
   shape in context. Create and visually inspect its expected SVG:

```sh
go test ./internal/engine -run '^TestGolden/node/<name>$' -update
go test ./internal/engine -run '^TestGolden/node/<name>$' -count=1
scripts/check.sh core
scripts/check.sh wasm
```

Run the documentation generators after changing the capability catalog. If the
shape affects Studio controls, run the browser gate too.

## Add a composition feature

A composition feature changes assembly, such as a group, stack, annotation, or
canvas grid. It may not correspond to a single geometry primitive.

1. Declare the data in `internal/engine/dsl.go`, preserving YAML/JSON tags and
   the distinction between an omitted value and an explicit zero.
2. Choose the owner: `lower.go` handles tree expansion; `inject.go` handles
   SVG overlays; `render.go` coordinates paint order. Files in this step are
   under `internal/engine/`.
3. Add structural validation in `validate.go`, including helpful suggestions
   for invalid references or tokens.
4. Describe the feature in `capabilities.go` and add a focused regression and
   representative golden scene.
5. If it introduces an intentionally public Go type or function, expose it in
   the appropriate root `api_*.go` file and extend the external client tests in
   `tests/compat/`.

Preview and diagnostics must not bake resolved coordinates into authored input.
Use the ownership conventions in `internal/engine/resolved_scene.go`.

## Expose a field in Studio

The detail editor is schema-driven. Add a `Field` to `nodeSchema(shape)`,
`edgeSchema()`, or `canvasSchema()` in `internal/engine/fields.go`.

- Specify its dotted YAML `Path`, label, description, type, and grouping.
- Keep controls appropriate to the shape; a control should affect its output.
- Add localization in `internal/engine/fields_i18n.go` where needed.
- Add a choice glyph or display label in `studio/studio.js` when needed.
- Verify reading through `/api/fields` and editing through `/api/edit`.
  These routes live in `cmd/isotopo/serve.go` and delegate to the core field and
  source-editing APIs. Source surgery lives in `yamledit/` and the engine's
  editing files.

Do not serialize the entire document merely to change one field: editing must
preserve source comments and unrelated authored values.

```sh
scripts/check.sh core
scripts/check.sh studio
```

## Add a layout engine

D2 compilation is isolated in `internal/d2input/compile.go`; YAML scene layout
is implemented in `internal/engine/layout*.go`.

1. Add the compiler/layout adapter and the engine token where appropriate.
2. Check the accepted YAML engine list in `internal/engine/layout_elk.go` and
   the associated validator. A CLI-only flag change is not sufficient for YAML.
3. Update flag acceptance in `cmd/isotopo/flags.go` and the capability catalog
   in `internal/engine/capabilities.go`.
4. Preserve existing public `LayoutEngine` constants and defaults in the root
   API, exposing a new constant only when it is part of the public contract.
5. Add fixtures and checks for deterministic placement, fixed authored offsets,
   invalid input, and native/WASM behavior as applicable.

## Verify the full change

```sh
scripts/check.sh core
scripts/check.sh wasm
go run ./tools/gen-docs
go run ./tools/gen-discovery
```

Review and stage generated documentation, then run `scripts/check.sh docs`.
Use `scripts/check.sh studio` when changing UI, embedded output, or HTTP handlers.
A structural refactor must leave existing golden SVGs unchanged. For an
intentional visual change, update only the relevant fixture and review it.

## Source-of-truth map

| Contract | Source | Related integration |
| --- | --- | --- |
| Shape geometry | `iso25d/shapes.go` and shape implementations | Capability catalog, shape class, Studio glyph |
| Accepted shape picker options | `CapabilityReport()` | Derived by `shapeOptions()`, not duplicated |
| DSL fields | `internal/engine/dsl.go` | Validation, field schemas, generated JSON Schema |
| Detail editor | `internal/engine/fields.go` | Localization, Studio glyphs, source surgery |
| Icons | `iso25d/brand_icons.go` | Capability discovery and generated icon index |
| Studio HTTP behavior | `cmd/isotopo/serve.go` | Real-browser regression suite |
| Public Go surface | Root `api_*.go` | External client checks in `tests/compat/` |

The generated capability and schema documents describe the product's supported
input. The repository's `AGENTS.md` and `development/` documents describe how to
change its implementation. Keep both accurate when extending the renderer.
