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
available after a failure. Imported scenes are limited to 2 MiB and 40 nodes,
and external asset URLs are not supported. Templates are logical examples,
not deployments or third-party adoption claims.

GitHub Actions builds on PRs and deploys to GitHub Pages from main. Enable Pages
with the GitHub Actions build type. The workflow needs only contents:read for
build, and pages:write/id-token:write for deployment. No API secrets are required.

## README task

`?example=service&task=readme` opens the existing service starter with a short
edit/export/README guide. It preserves the default playground and all existing
example links. YAML progress is scoped to the source string; SVG progress also includes the
rendered layout state. Source or layout changes invalidate the corresponding
download marker. Save a project to preserve layout when reopening.
The page reports a download being started, not that a file was saved or committed.
Progress is local to the page; no analytics event or diagram source is uploaded.

`node tools/gen-playground-docs.mjs` generates `docs/assets/readme-starter.yaml`
from `templates.service.source`. The docs gate checks parity, and the image
manifest renders its preview. Rebuild both after changing the service starter.
The end-to-end smoke test opens this task, edits, downloads both artifacts,
checks README markup, and reopens the exported YAML before making another edit.


## Optional node appearance worker

`appearance-client.js` exposes `generateNodeAppearance(request, {signal})` and
`appearanceEdit(nodeID, result)` for the custom-appearance integration. A request
contains an Agent-authored `recipe`, optional `name` and original `brief`; this
is a modelling runtime adapter, not a natural-language model or a public recipe
editor. The main playground UI does not yet offer a generation button.

Generation runs in a disposable module Worker, with a 15-second deadline and
at most two active workers per page. The downloaded program is pinned by
revision and SHA-256. Before instantiation the host sets its one defined linear
memory's maximum to 2,048 pages (128 MiB); all other module sections are kept
unchanged. Imports, shared/memory64 declarations and extra memories are rejected.
This bounds guest linear memory, not the browser process's total memory.

The caller must reject stale source/node revisions before applying the returned
operation. The drawing worker validates generated GLB geometry, material and
aggregate resource budgets through the same Go decoder as native Studio.
Neither generation nor a failed edit mutates an accepted project. Geometry and
recipe metadata persist in the source, so subsequent rendering needs no generator.
The 2 MiB source / 6 MiB request limits still apply to portable projects.

Run `node tools/test-node-appearance-browser.mjs` for bounded-memory and worker
controls. Set `ISOTOPO_NODE_RUNTIME` to the verified program to additionally
compare actual browser-host output against the native-generated catalog.
The optional runtime retains its upstream GPL-3.0-or-later license; release
packaging and corresponding-source delivery remain a separate release gate.

The optional `?example=replica` and `?example=aws` exercises use the same source
files as the downloadable guides. The reporting shortcut only replaces the
known connector in the sample. A custom path can still be edited in YAML.
The AWS example permits the four reviewed embedded icon payloads by digest.
Remote resources and unknown data URLs remain blocked. Both guides also offer
local projects. Run the deployed exercise checks with `tools/playground_smoke.py`.

## Startup and recovery

The build uses Node 22 to read the four templates. The native Go request handler
renders their read-only starters. AWS and replica use the published PNGs.
An initial Worker downloads the small engine while YAML loads. An edit that
reaches the optional D2 layout backend is replayed with the full engine before
any result is accepted. Both engines use content-versioned request URLs.

With Playwright and Chromium installed, start an HTTP server in dist/playground
and run these from the repository root.

```sh
python3 tools/playground_startup_test.py http://localhost:8000
python3 tools/playground_perf.py http://localhost:8000 --runs 20
python3 tools/playground_perf.py http://localhost:8000 --runs 2 --mbps 3 --ms 140
```

These are controlled browser measurements. Each run uses a fresh context, then
loads the same example again with its HTTP cache intact. The first visible
starter and the first editable render are timed separately.
