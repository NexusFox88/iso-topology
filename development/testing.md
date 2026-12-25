# Verification guide

Run all commands from the repository root. The checks use the same commands as
CI. Do not treat `go test .` as a full suite: the root now contains the library
facade, while domain tests live beside their packages and cross-domain regressions live
in `tests/integration`.

## Standard gates

| Gate | Command | Coverage |
| --- | --- | --- |
| Core | `scripts/check.sh core` | Build, vet, dependency consistency, all Go packages |
| WASM | `scripts/check.sh wasm` | WASM build and selected geometry regressions under Node |
| Studio | `scripts/check.sh studio` | Real Chrome/CDP interactions, live saves, static output |
| Docs | `scripts/check.sh docs` | Generators, generated-file drift, diagram provenance and pixel visibility, SEO audit unit tests, Mintlify validation/links |
| All | `scripts/check.sh all` | Every gate above |

Core requires the Go version in `go.mod`. WASM additionally requires Node 22 or
newer on PATH. Studio uses Python 3, `websocket-client`, Chrome/Chromium and Playwright.
Run `python3 -m pip install websocket-client==1.9.0 playwright==1.56.0` and
`python3 -m playwright install chromium` before running the browser suite.
Set `HANDOFF_EVIDENCE` to a directory under `tmp/` to keep screenshots and ZIPs.
For the CDP checks,
set `CHROME_PATH` if browser discovery does not find your installation. The
browser suite owns temporary fixture copies, browser profiles, and its child
processes; it must not terminate an unrelated developer server.

Documentation checks require Python 3.10+, PyYAML, resvg 0.47.0, and the pinned Mintlify CLI:

```sh
python3 -m pip install PyYAML==6.0.2
npm install --global mint@4.2.808
go run ./tools/gen-docs
go run ./tools/gen-discovery
```

Review and stage regenerated artifacts before the docs gate's `git diff` check.
The gate compares generated working files against the index, so unexpected
regeneration fails. Site source and discovery output belong in the same commit.

## Cloud diagrams and portable projects

Build the local CLI, verify every bundled pack against the search index, and
reopen the downloadable projects with a temporary, empty pack directory.

```sh
mkdir -p tmp
python3 tools/cloud/verify.py --output tmp/cloud-coverage.json
go test ./internal/provider ./internal/editing ./tests/integration -run 'TestCloud|TestClone|TestServicePack' -count=1
```

The report lists the templates that exercise each pinned service ID. An ID in
`catalog_only` can be found in search and has no complete example. The catalog
uses generic symbols. Keep provider artwork and its distribution terms separate.
The local pack test builds two versions of an asymmetric SVG, compares the
versions and checks that the first saved project still opens with both removed.

For each template, compare the image digest for each node and the endpoint
IDs for each connector across the isometric and plan views. Check reading
coverage at 320, 576, 960, 1440 and 1600 pixels. The three region-copy cases also compare internal
edges and excluded links, then reopen the project from disk. Browser tests
exercise the preview, cancellation, undo, redo and save path.

The cloud CI jobs produce one JSON report per operating system. Download the
three reports into a directory and run
`python3 tools/cloud/verify.py --compare tmp/reports`. This requires Linux,
macOS and Windows results. Within one host, replay must produce an identical
SVG. Across hosts, compare the service and connection records independently
of font rasterization and the number of accepted detail views.

When changing a template, run `python3 tools/gallery/build.py` to update the
download and `go run ./tools/gen-doc-images -review tmp/docs-images` for
published images. Inspect the 320px thumbnails and the 576px and 1600px
renderings. A successful structural comparison cannot tell you whether a
caption looks attached to the wrong service.

## Public statement coverage

[Current main coverage](https://nexusfox88.github.io/iso-topology/coverage/) includes
per-package totals, source highlighting, a raw profile, and the exact commit.
The Browser playground workflow publishes it with the existing GitHub Pages
site after the full test suite passes. Pull requests build the same report as
an Actions artifact without publishing it. Every main push refreshes the report.

To reproduce locally:

```sh
mkdir -p tmp
go test ./... -coverpkg=./... -coverprofile=tmp/coverage.out
python3 tools/coverage_report.py tmp/coverage.out tmp/coverage-report
```

Cross-package instrumentation matters: integration tests live outside the packages
they exercise. The report merges repeated source blocks across test binaries,
counts each statement once, and includes all instrumented packages without
exclusions. Packages without executable statements do not appear. Platform-specific
code and optional dependency availability can affect the result; the public report
records the Go version and platform. Coverage does not replace assertions or visual
acceptance, and an overall percentage does not imply the same coverage in every package.

## Published documentation audit

After Mintlify deploys the intended commit, run from that checkout:

```sh
python3 tools/seo_audit.py --output tmp/seo-audit.json
```

The manual **Published documentation audit** GitHub workflow runs the same
read-only command. PR build validation checks local files and cannot prove that
the hosting provider serves a particular attachment extension.

The JSON report separates page metadata/discovery checks, `markdown`, and `downloads`.
Every owned, navigable Markdown entry in `llms.txt` is fetched. Missing responses,
unexpected redirects, HTML error documents, missing Markdown headings, and robots
restrictions for search/retrieval bots fail the audit. Markdown may retain MDX
components and use `noindex` to avoid competing with its HTML canonical page.
Training crawler permissions are a separate policy, not a search readiness gate.

Capture historical analytics **before** running this audit: Mintlify can count
Markdown requests as Agent views even with the explicit `iso-topology-seo-audit/1.0`
user agent. Record the probe window and exclude these checks where raw logs allow.
HTML and Markdown paths must be considered together; `llms-full.txt` reads cannot
be assigned as individual page reads. Dashboard Agent views are not a complete
search/training crawler log, and counts without HTTP status cannot establish
historical fetch failures. Keep private analytics and coverage tables in ignored
`tmp/`; never treat missing data as zero or trigger an email-based export.

For each owned download it records the referring pages, final URL, content type,
byte count, source and response SHA-256, comparison mode, and errors. A missing file, HTTP failure,
HTML error page, unexpected redirect, or changed content fails the audit.
Files require exact bytes, except SVGs can differ in XML serialization and outer
path-data whitespace. SVG comparison retains text whitespace, styles, attributes
and path commands; both raw hashes and `bytes_match` remain in the report. Cross-origin caption tracks also need `text/vtt` and a matching CORS
header. Repeated links are fetched once; binary data is not decoded as text.

Recognized file extensions are YAML/YML, D2, JSON, TXT, DIFF/PATCH, VTT, SVG, PNG, MP4, PDF,
and ZIP; the report lists them in `download_extensions`. Download coverage
includes explicit links under the documentation `assets/` and
`agent/schema/` paths, commit-pinned raw files from this repository's `docs/`, and
media hosted by this project's GitHub Pages from `playground/`. Video, audio,
source and track elements are included. Arbitrary third-party links, image-only
references, scripts and stylesheets are outside this check. Each response is
limited to 8 MiB; an oversized file fails explicitly and needs a separate review
before changing that bound. This is neither browser visual acceptance nor a
measurement of indexing, rankings, or AI recommendations.

## Focused loops

```sh
# Layout or connector work
go test ./internal/layout ./internal/routing ./tests/integration -run 'Test(Layout|Connector|IsoRoute|Plan)' -count=1

# A single golden scene, without changing its baseline
go test ./tests/integration -run '^TestGolden/topology/ai-platform$' -count=1

# Public client compatibility and CLI transport
go test ./tests/compat ./cmd/isotopo ./cmd/isotopo-mcp -count=1

# Geometry and source surgery
go test ./iso25d ./textmetrics ./yamledit -count=1
```

Always follow the focused loop with the appropriate standard gates. A regular
`go test ./...` includes tests implemented with Goja against Studio JavaScript,
but those do not substitute for the real-browser suite.

## Golden changes

`samples/node/<name>/` and `samples/topology/<name>/` contain inputs and
`expected.svg`. Golden comparisons are byte-for-byte. A structural refactor must
leave them unchanged. For an intentional visual change:

```sh
go test ./tests/integration -run '^TestGolden/topology/<name>$' -update
```

Inspect the SVG (and a raster image when needed), review the baseline diff, then
run the normal test without `-update`. On a failed comparison, `actual.svg` is an
ignored diagnostic artifact, not a new expected output.

## Raster and release checks

Some raster tests skip if resvg or Chrome is absent; inspect verbose test output
before claiming visual verification. Core SVG tests do not require those tools.
The release gate also fuzzes the edit engine:

```sh
FUZZTIME=60s scripts/release-regression.sh
```

It runs `FuzzEditSession` in `tests/integration`. Fuzzing complements the fixed edit
matrix and sequence regressions; it does not replace them.

## Public API compatibility

`tests/compat/api_surface_test.go` captures the 185 exports present before the
repository reorganization: 78 function signatures, 97 types, 9 constants, and
`RoleNames`. `fields_test.go` checks the exported struct fields and YAML/JSON tags against
the pre-refactor snapshot. The suite also checks `Document.Scene`, source round-tripping, and mutable
role configuration through the public package. Keep clients importing the root
package; do not bypass the compatibility surface with internal imports.

## Routing boundary regressions

`go test ./internal/routing -run TestIsoRouterObservationAndRequestIsolation`
checks straight, Bezier, orthogonal, searched, and authored 3D waypoint routes
without rendering SVG. It verifies observation parity, request isolation, and
unchanged authored connectors. Golden, provenance, attachment, route crowding,
and Studio tests still cover the complete submitted-output pipeline.

## Diagnostic and editing contracts

`go test ./internal/diagnostics -run 'Test(IssueClassification|RepairObservations)'`
checks distinct issue matching semantics and confirms that repair observations
do not bake layout, offsets, styles, or routes into authored data. Existing
repair rejection, source persistence, atomic batch-edit, and fuzz suites remain
the acceptance gates for candidate changes and rollback. No golden or public
API fixture should be updated for a responsibility-only refactor.

## Architecture contracts

`tests/architecture` enforces the direction of internal dependencies. Layout and
routing cannot import rendering, diagnostics cannot import editing, and no
domain can import the report coordinator. A new internal package must declare
its dependency boundary in this test and in the architecture map. The check
reads native and WASM source files, so build tags cannot hide an upward edge.

## Documentation diagram quality

Run `go run ./tools/gen-doc-images -review tmp/docs-images` after changing a
maintained example or rendering. Review the images, then run
`go run ./tools/gen-doc-images -check -review tmp/docs-images` to verify assets
against source, geometric connector coverage and actual rasterized visibility.
See [the maintainer guide](../docs/MAINTAINING.md#diagram-assets-and-visual-acceptance)
for thresholds, font pinning, historical evidence and full-site asset ownership.
`go test ./tools/gen-doc-images` exercises failure detection independently of
accepted images; it must reject hidden strokes and detached arrows.

## SVG background portability

Canvas grids are drawn over one ground-color rectangle. Ordinary grids and
hatching use continuous vectors across the final viewBox; dots are emitted once
per lattice vertex. This avoids fractional opaque pattern-tile boundaries, which
can appear as vertical seams in SVG previewers. The public `EmitBackgroundDefs`
paint-server API remains available and isolates inherited strokes explicitly.
Extremely dense canvases use bounded, transparent ink-only patterns over the same
single ground rectangle instead of allocating unbounded geometry.

Run the focused regressions with:

```sh
go test ./internal/render -run 'TestCanvasGrid|TestBackgroundPaint'
go test ./tests/integration -run 'TestCanvasGridRaster|TestVerticalSeam' -v
```

The first command checks diagonal-only grid geometry, final viewport coverage,
public viewport-helper resizing, stroke isolation, and bounded dense inputs.
The second requires resvg for pixel checks at 0.5x, 1x, 1.5x and 2x. It compares
against independently repeated legacy vector primitives and rejects continuous
vertical stripes. Do not use a rasterized pattern tile as the reference: some
rasterizers quantize its fractional pitch, accumulating phase drift across tiles.

After changing background serialization, regenerate the maintained gallery with
`go run ./tools/gen-doc-images -review tmp/docs-images`. Inspect SVGs in Chromium
at 320, 576 and 1600 pixels, including device scale factors 1 and 2. Check the
original SVG in the previewer that reported the issue too; browser or PNG success
alone is not evidence that a separate native previewer is fixed. The Codex app
window may be unavailable to automation, in which case record that limitation
and request a direct visual observation rather than claiming native acceptance.

### Agent and human project handoff

`go test ./cmd/isotopo-playground -run TestBrowserDesignHumanAgentRoundTrip`
checks a manual placement lock followed by a source revision, portable project
serialization, and exact SVG replay. `tools/playground_smoke.py` also covers
layout-only unsaved changes, cancelled resets, project exports and undo.
The service and cache downloads are generated from `playground/templates.js`
by `node tools/gen-playground-docs.mjs`; documentation images are maintained
through the image manifest and its 320/576/1600px review gate.

For deployed page, indexing and subtitle acceptance, see
[documentation delivery](documentation-delivery.md).

### Motion downloads and playback

Run these checks from the repository root in a fresh output directory. Browser tests need
Playwright and its Chromium, Firefox and WebKit builds. The download check also uses Pillow.
The MCP transport test uses the Python MCP SDK.

```sh
mkdir -p tmp/motion
go build -o tmp/motion/isotopo ./cmd/isotopo
go build -o tmp/motion/isotopo-mcp ./cmd/isotopo-mcp
python3 tools/motion/pack.py --check
python3 tools/motion/browsers.py tmp/motion/isotopo tmp/motion/frames
python3 tools/motion/acceptance.py tmp/motion/isotopo tmp/motion/downloads
python3 tools/motion/roundtrip.py tmp/motion/isotopo tmp/motion/isotopo-mcp tmp/motion/reopened
python3 tools/motion/mcp_client.py tmp/motion/isotopo-mcp
```

Inspect the clearance fixture at 650, 1380 and 2210 ms. The packet passes behind
the shield in the isometric view. The other tracks keep moving. At 2900 ms the short
acknowledgement uses a diamond. Check the original icon, corners and arrowheads at
320, 576 and 1600 px. The browser test measures motion against the submitted paths
at 30 samples per second. It also records static and reduced-motion behavior.

Use `python3 tools/motion/pack.py` to regenerate ZIPs. When the animated SVG or
the video changes, run `python3 tools/motion/pack.py --videos` with resvg and
FFmpeg installed. This generates the six captioned movies, verifies that each video
export emitted the same animated SVG as the corresponding ZIP, and writes
`tools/motion/video-sources.json`. Commit the matching assets and generated index.
CI checks the recorded hashes without encoding video. Inspect the actual movies
for caption timing, readability and motion before release.

For the inline tutorial, start the documentation preview and run
`python3 tools/motion/guide.py tmp/motion/guide --base http://localhost:3000`
with H.264-capable browsers. Check both held frames at 4.40 and 5.42 seconds.
The translated text sits in the movie's reserved caption gutter. The playback
controls stay below the drawing. The SQL cues in `docs/motion-guide.js` are
generated by the package builder. Translate any new line in `tools/motion/pack.py`
and regenerate before publishing.

In the offline player, zoom at 4.40 seconds. Check should stay visible as the
drawing expands. Advance one step to inspect Run SQL. Compare the two store
revisions at 3.50 seconds. The zoom target should be the actual destination
of the edited connection, even if a different device is highlighted in the artwork.
