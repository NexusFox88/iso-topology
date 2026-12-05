# Controlled architecture comparisons — isometric-axis routing

Created 2026-12-05. iso-topology source revision 3666b20; Mermaid 12.4.1.

## Deliverables

Three 2200×1240 comparisons and three 2000×1280 standalone diagrams, each in PNG and SVG.
The source of truth for each case is source.json. source.mmd is the matching Mermaid graph.
These are illustrative architectures, not claims about production deployments.

## Comparison controls

Both sides preserve component IDs, complete labels, directed connections, node face colors,
edge colors and width, font family and icon artwork. DuckDB has the same two groups in both
sources; the service and RAG diagrams are deliberately ungrouped in both. API has a textual
label and no icon on either side. The API label sits on its 3D face; other node captions are
horizontal. The same SVG units-to-pixels scale is applied to both diagrams within each pair.

Mermaid uses a custom theme and its automatic layout. iso-topology uses authored placement
and real native rendering. This is a presentation comparison, not an automatic-layout benchmark
or proof of one-prompt generation. Both formats remain editable.

All final native connectors use orthogonal routing along the isometric world axes. Fixed ports and authored channel corners are used where needed. Coaxial nodes connect directly. The service places the write path as a compact
API → Queue → Worker → Postgres loop, with API → Postgres and API → Redis branches.
RAG separates ingestion and query paths, with clear routes to Vector DB. DuckDB uses fan-in
and fan-out around the central engine. No exported node or connector geometry was retouched.
Only headings, panel placement and footers were composed around the renderer outputs.

## Reproduce

Using iso-topology built from revision 3666b20:

    isotopo render --report 01-service/source.json out/service
    isotopo render --report 02-rag/source.json out/rag
    isotopo render --report 03-duckdb/source.json out/duckdb

For Mermaid, install Mermaid 12.4.1 in this directory and serve it over HTTP:

    npm install --no-save mermaid@12.4.1
    python3 -m http.server 8768 --bind 127.0.0.1

Open http://127.0.0.1:8768/render.html?case=01-service (or the other case ID).
The page registers icons.json, loads source.mmd and mermaid-config.json and renders the actual
Mermaid SVG. window.rawSVG exposes the renderer output. The delivered Mermaid SVG additionally
embeds Source Sans Pro for portable font delivery. Native SVGs embed their own fonts. All exported diagram geometry is unmodified renderer output.

compose.py builds the comparison and standalone SVG plates from the supplied native exports.
PNG plates were captured in Chromium at their declared pixel dimensions. PNG delivery is a
preview convenience; the native SVG and authored input are included.

## Verification

Run python3 verify.py against the delivered files. verification.json records graph and label
parity, source group membership, browser-computed node/edge colors, fonts, edge stroke widths,
source/output SHA-256 hashes and native readability metrics. mermaid-styles.json contains
computed styles captured from the final browser renders.

Native reports record zero crossings, occlusions, tunnels and overlaps in all three
final examples. These metrics have bounded coverage: each report retains an
iso-route-clearance-unresolved warning for non-convex opaque body coverage. They are not
claimed to be exhaustive visual certification. The actual images were inspected separately
for visible arrow attachment, route continuity, caption association and label clipping.

The former long service return route, curved routes and all-straight prototypes are excluded from this bundle.
Every emitted route segment was checked against world X/Y alignment (0.002-unit tolerance for serialized coordinates). Each case has both bent routes and coaxial direct connections.
Mermaid baseline assets are unchanged from the previous controlled comparison; only the native isometric scene was rearranged.
The approved figures are published in docs/assets/articles/mermaid-isometric. Run check.py from the repository root to check file provenance, graph parity and exact YAML-to-SVG round trips against the current renderer. The documentation gate and CI run this check.

The browser-computed Mermaid style records and reviewed PNGs are captured evidence, not a fresh browser run in CI. To rebuild, render the sources above, run compose.py, capture the SVG plates in Chromium at their declared dimensions, visually review the results and deliberately update manifest.json SHA-256 entries. Never refresh the manifest merely to hide a changed output. Source Sans Pro is bundled for portable composition; its license is at FONT-LICENSE.md.
