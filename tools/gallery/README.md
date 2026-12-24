# Curated gallery

`catalog.json` owns the selected cases, their questions, image sources,
article links and first Agent edits. The gallery is a collection of distinct
systems, not theme variants of one diagram.

Run from the repository root:

```sh
python3 tools/gallery/build.py
go test ./tools/gallery
scripts/check.sh docs
```

The generator writes `docs/gallery.mdx`, the Agent starting guide and downloadable
YAML templates plus prompts under `docs/assets/gallery/`. Edit the catalog and
generator, not these outputs. JSON sources are converted through a YAML syntax
tree; the D2 case is compiled to an authored document. Existing YAML is copied.
The export test requires identical rendered SVG before any edit, then changes a
label through the public editing API and verifies save/reopen behavior. YAML
exports let Studio's source editor and property controls use the same template.

Keep source/image provenance in the image manifest. New diagrams must pass its
visibility checks and visual inspection at 320, 576 and 1600 px. Cards should
explain different questions; alternative projections and recovery states belong
inside the case. Task prompts must link installation, source and context, ask for
a concrete change, and request source plus layout-state project persistence.

## Homepage carousel

`docs/home-carousel.js` progressively enhances the existing homepage hero, reading
slide images and destinations from the static collection in each language. Keep
those sources useful without JavaScript. Set both localized image dimensions
from the rendered SVG and keep the canvas color inside the artwork. The surrounding page
keeps the same light or dark theme across all nine selections.

The gallery lists the portable projects from `tools/gallery/plates.json`.
The files under `docs/assets/plates/` use the native `.isotopo.json` extension.
Mintlify serves JSON directly but returns 404 for these files with an added `.txt` suffix. Render from the project's
embedded source via `go run ./tools/gen-doc-images`, then run
`python3 tools/gallery/build.py`. Exercise the filters and all project fetches
with `tools/gallery/check_gallery.js` in the rendered gallery.

### Reviewing a named product

Open the product page beside the diagram before choosing a palette. Check the
canvas, type contrast, stroke weight and where the strongest color leads the eye.
These are editorial interpretations of the linked pages. Keep the topology,
labels and copyable request meaningful when the artwork is viewed on its own.

| Example | Visual reference | Meaning of the accent |
| --- | --- | --- |
| LangChain | [LangGraph](https://www.langchain.com/langgraph) | Teal separates the execution loop from the review step. |
| DuckDB | [DuckDB](https://duckdb.org/) | Yellow marks the in-process query engine and SQL. |
| PostHog | [PostHog](https://posthog.com/) | Ink outlines separate capture, processing and storage. |
| E2B | [E2B](https://e2b.dev/) | Orange encloses the sandbox. |
| Daytona | [Daytona](https://www.daytona.io/) | Blue marks the live workspace. |
| DeepSeek | [API docs](https://api-docs.deepseek.com/) | Cobalt distinguishes the model API from external tools. |

Compare the 320, 576 and 1600 px reviews with the previous output. Inspect
arrowheads on transparent faces and zoom out to check labels. Update the
case page, catalog request and `test_page_art.py` together when a visual
direction changes. Keep historical screenshots intact.

### Browser checks

Run `mint dev` from `docs/`. Evaluate `tools/gallery/check_autoplay.js`
on fresh desktop and phone pages, with and without reduced motion. Keep the
page visible and the cursor outside the stage for this timed check.

Reload the page and evaluate
`tools/gallery/check_home_carousel.js` in the rendered homepage. Run it for English
and Chinese at desktop and phone widths. It checks each artwork and project link,
constant artwork bounds, keyboard wraparound and isolation from Mintlify's stale
React link handlers. Also download a project after switching slides and compare
its bytes to the original. Inspect both themes, exercise a real touch swipe, and
check automatic rotation every 2.5 seconds. Inspect the 420 ms crossfade with
light and dark backgrounds. Manual selection stops rotation
until Play is selected. Reduced motion starts paused. Verify that hovering,
focusing controls, leaving the page and requesting reduced motion pause playback.

The player must fit the initial viewport, including the site's navigation,
headline and all player controls. Run the browser check at 1440×900, 1366×768,
1280×720, 1024×768, 768×1024, 390×844, 375×667, 320×568 and 844×390 in both
languages. Start at scroll position zero; do not use tall screenshots or scroll
the player into view to pass. Check image bounds after font loading and resize.
The centered logo identifies the drawing. Open the SVG to inspect
small labels. The desktop preview disclosure shows the entire installation
request without changing what gets copied.

The homepage's installation/drawing request is independent of the carousel.
`docs/home-agent.js` reads the localized static prompt from `index.mdx` or
`zh/index.mdx`; the same request remains usable without JavaScript. It asks the
agent to install, learn what the user wants to diagram, and save the SVG and
editable project. Case-specific requests belong in the template guide.

Keep the install prompt with the introduction on both desktop and mobile.
Switching diagrams must preserve the request, copy feedback and clipboard fallback.
Check the download and full-size SVG for all nine projects. The logo strip switches examples directly.
Check that the current logo stays centered on narrow screens and arrow keys
move focus along with selection. Swipe the logos in either direction and
verify that the last example wraps to the first without moving the page.
Evaluate `tools/home-workflow/check_film.js` on a fresh homepage to test the
34-second recording. Seek to Studio and offline export
using the chapter links. Check the saved revision replay separately on
`/articles/edit-architecture-diagrams-with-ai` using `tools/home-workflow/check_browser.js`.

Homepage content shares the navigation width and gutters, including tablet and
wide desktop layouts. Actions use square corners. Browser acceptance compares
both content edges with the live navigation and checks action corner radii.

## Isometric field notes

Use the editable diagrams from draw.io as visual references. The field notes
rebuild the scenarios in YAML. They do not import draw.io XML or distribute
vendor artwork. These settings belong to the examples, not the default themes.

- [AWS reference](https://github.com/jgraph/drawio-diagrams/blob/844e04e13de45dec8e5c57b503b66ef859517bca/examples/aws-simple-architecture.drawio)
  uses green public subnets (#E9F3E6 with #248814), blue private subnets
  (#E6F2F8 with #147EBA) and an orange scaling outline (#D86613).
  The reference has no connectors. Our request paths use #232F3E at 2.4 units.
- [Azure reference](https://github.com/jgraph/drawio-diagrams/blob/844e04e13de45dec8e5c57b503b66ef859517bca/blog/azure-architecture-example.drawio)
  groups services on borderless #E6E6E6 plates. Keep the solid #6C8EBF
  paths distinct from the dark dashed links (#222222 here). Both use 2.4 units.
- [Google Cloud reference](https://github.com/jgraph/drawio-diagrams/blob/844e04e13de45dec8e5c57b503b66ef859517bca/templates/gcp/internet_of_things_sensor_stream_ingest_and_processing.xml)
  uses pale green, purple and blue group fills. Keep the 2 to 1 stroke ratio
  between #4284F3 links and #DDDDDD card outlines (5 and 2.5 units here).

The examples scale line weights and type for a 960-wide render and shade the
side faces. The projected symbols are iso-topology glyphs. A cloud service ref
identifies the service, not the origin of its artwork. Check the source and
license in internal/provider/packs before describing an icon. In particular,
[Microsoft's Azure icon guidance](https://learn.microsoft.com/en-us/azure/architecture/icons/)
rules out rotating or distorting their originals.

Edit docs/assets/field-notes/*.yaml first. Rebuild the gallery and projects
with `python3 tools/gallery/build.py`, then run
`go run ./tools/gen-doc-images -review tmp/docs-images`. Inspect all three
review sizes and the arrowheads. Check additions against the routing benchmark
without resetting existing entries. Run
`python3 -m unittest discover -s tools/gallery -p 'test_field_notes.py'`
to compare reopened projects to the 960-wide source renders, check links in
both projections and exercise the isolated Azure copy.

### Local review with original vendor assets

Use a current source build. Run `isotopo cloud official` and download the
listed archives from their vendors. Check the usage terms and the listed
SHA-256 for each ZIP, then use `isotopo cloud install <file.zip>` for each.
Set `ISOTOPO_PACKS` to a private directory to isolate this review. The archive
catalog tracks selected members and digests only. A new vendor release needs
new checksums and a distinct version.

```sh
python3 tools/gallery/official.py tmp/official-review --cli ./isotopo
ISOTOPO_OFFICIAL_REVIEW="$PWD/tmp/official-review" go test ./tools/gen-doc-images -run TestOfficialFieldNotes -count=1
```

The local variant maps specific part IDs to verified services. Proxies and
Confluence run on EC2 in this example. The blob is a block blob. The home lab
has no public cloud dependencies. Each saved project is reopened with an
empty pack directory, and the checks compare source bytes, projection axes,
connection endpoints and arrow visibility. Use the review PNGs for the
repository fonts. These files are separate from tracked gallery assets.
Face projection changes the displayed shapes. Check each vendor's rules and
use upright presentation when the original proportions must be preserved.

Run `ISOTOPO_VENDOR_CLI=./isotopo python3 tools/gallery/test_official.py`
after installing the five archives to exercise every pinned service, including
those outside the field notes.

## Gallery layout

Evaluate `tools/gallery/check_gallery.js` on the local `/gallery` page at
1440 × 900 and 390 × 844. Check that the first three images align on desktop
and the first work appears above 280 px on a phone. Follow a cloud example,
then use Back to return to the cloud section. The gallery and the manual
use different Mintlify page modes.

## Solutions

The English and Chinese solutions indexes link to the same project files.
Author new scenes in `docs/assets/solutions/*.yaml` and run
`python3 tools/gallery/build.py` to create the portable projects. To reuse an
existing project, point the image manifest at that project directly. Put the
plan SVG and PNG under the same manifest entry's `plan` key. Run
`go run ./tools/gen-doc-images -review tmp/docs-images` and inspect both views
at 320, 576 and 1600 pixels. Record the measured turns for each new source in
the routing benchmarks. Add the walkthrough's edit to
`TestSolutionWalkthroughs` and verify its output with `isotopo review`.

Run `go run ./tools/gen-discovery` after editing the pages. Evaluate
`tools/gallery/check_solutions.js` in a browser on `/solutions`, `/zh/solutions`
and every returned path, on a desktop and a phone. Check the SVG dialog and
both view controls. With JavaScript disabled both exports should remain visible.
