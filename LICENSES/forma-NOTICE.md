# Forma node-building runtime

iso-topology's optional node appearance generator uses the separately loaded
Forma WebAssembly program. Existing saved models render without that program.

- Upstream: https://github.com/wrong-nebula/forma
- Pinned revision: `afa9ca56b33616542f741b6ebda256ad27cc92d1`
- Upstream workspace version: `0.4.5`
- Declared license in that revision's `Cargo.toml`: `GPL-3.0-or-later`
- Full license text: [forma.txt](forma.txt), copied verbatim from that revision.
- Program SHA-256: `a899888f3be36e9f636aae9c8dd52ff0c703d9c8b361ee88929643bcb9f4d2af`
- Program origin: https://raw.githubusercontent.com/wrong-nebula/forma/afa9ca56b33616542f741b6ebda256ad27cc92d1/wasm/forma.wasm
- Pinned source: https://github.com/wrong-nebula/forma/tree/afa9ca56b33616542f741b6ebda256ad27cc92d1

The native host verifies the program digest before execution. The browser host
verifies the same original bytes and then bounds the program's linear-memory
maximum before instantiation; the transformation is implemented in
`playground/appearance-runtime.js`. Both hosts execute in bounded environments
without exposing host filesystem or network access to the program.

The current source build retrieves the pinned program on explicit creation
unless a verified copy is supplied locally. The normal Go release archive does
not currently bundle the program. If a distribution adds the program, its
release preparation must also provide the applicable license, source and build
materials; this notice alone is not a corresponding-source package.

Upstream's `package.json` contains the `build:wasm` recipe. It uses the locked
Cargo dependency graph, the `wasm-release` profile, the
`wasm32-unknown-unknown` target, and optionally `wasm-opt`. A rebuild with another
toolchain is not asserted to match the pinned binary byte for byte.

This notice identifies the optional upstream component. It does not change
iso-topology's own license or silently relabel upstream code as Apache-2.0.
