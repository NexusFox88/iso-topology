# Browser playground

A small YAML editor around the existing Go parser, comment-preserving editing API,
and renderer. It runs in a Web Worker; diagram source is not sent to a server.
This is a trial surface, not the complete local Studio, and it does not call an AI model.

Build from the repository root with `scripts/build-playground.sh`, then serve
`dist/playground` with any static HTTP server. Go's `wasm_exec.js` is copied from
the same toolchain that builds the module. Build artifacts are ignored.

The source/preview revision guard disables both exports until the current source
has rendered successfully. A failed edit leaves the original source intact.
Workers have a render timeout and an explicit reload action; source text remains
available after a failure. Imported scenes are limited to 64 KiB and 40 nodes,
and external asset URLs are not supported. Templates are logical examples,
not deployments or third-party adoption claims.

GitHub Actions builds on PRs and deploys to GitHub Pages from main. Enable Pages
with the GitHub Actions build type. The workflow needs only contents:read for
build, and pages:write/id-token:write for deployment. No API secrets are required.
