# Static model fixture

`device.glb` was generated from our authored `device.pipe` recipe by the unmodified
Forma WASM runtime, upstream commit `afa9ca56b33616542f741b6ebda256ad27cc92d1`
(version 0.4.5). The fixture includes two materials, a through-hole and two parts.
It is model output, not a copy of runtime implementation. The recipe and fixture
are distributed under this repository's Apache-2.0 license.

To regenerate, separately check out that upstream revision and run:

```
node meshasset/testdata/generate.mjs /absolute/path/to/forma/lib/index.mjs
```

This test-data generator does not download or bundle the upstream runtime.
The decoder is independently implemented from the Khronos glTF 2.0 specification:
https://registry.khronos.org/glTF/specs/2.0/glTF-2.0.html


`prefill-blades.glb` is generated with the same pinned runtime from the project
recipe at `development/visual-benchmarks/data-ai/recipes/prefill-blades.pipe`.
It preserves the narrow boundary triangles from real boolean model output.
Those triangles exposed missing contour ports when a model was moved, causing
valid architecture connections to disappear. `generate.mjs` regenerates both
fixtures. The expected SHA-256 for the blades fixture is
`0ea2e225f46927f4001a0d78ae0cf53392e926e568b570528fd09b8ca05c5279`.
