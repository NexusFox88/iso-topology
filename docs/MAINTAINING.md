# Maintaining the official documentation

The official site is **https://iso-topology.mintlify.site/**. It uses this
repository's `docs/` directory directly. There is no
second copy of the reference documentation and no separate documentation repo.
`docs.json` defines navigation and branding; `index.mdx`, `quickstart.mdx`, and
`gallery.mdx` are the site's entry pages. Existing Markdown pages remain the
shared source for GitHub, agents, and the published site.

## Preview and verify

Use Node.js 22 or later and the CLI version pinned in the documentation workflow:

```bash
npm install --global mint@4.2.808
cd docs
mint validate --telemetry false
mint broken-links --check-anchors --check-redirects --telemetry false
mint dev --no-open --port 3000 --telemetry false
```

Open `http://localhost:3000`. Check the overview, quickstart, a reference page,
the icon table, and the gallery. Inspect both light and dark mode and a narrow
viewport. Local search can differ from the deployed search index.

These docs describe `main`. Quickstart uses the stable distribution selected
in `distribution/`; user-facing installation examples use `@latest`; unreleased development instructions may explicitly use `@main`. `@latest` selects the newest tagged release and may lag
behind these docs. The owner authorized a full module migration for v0.17.0:
Go imports and install paths now use `github.com/NexusFox88/iso-topology`.

## Generated content

Run from the repository root after changing the capability catalog or samples:

```bash
go run ./tools/gen-docs
```

This writes the capability reference, icon catalog and previews, sample index,
JSON Schema, and root `llms.txt`, and replaces the generated section of the
prompt template. Change the generator instead of editing its output. Keep the
prompt template's Markdown reference markers intact.

Mintlify parses `.md` as MDX too. Close image tags, include alt text, escape
literal pipes in tables (including inside inline code), and avoid splitting
inline code spans across lines. Generated prose must escape MDX expressions
and HTML-like placeholders. Keep relative `.md` links between shared pages so
they also work on GitHub. Links outside `docs/` must use full repository URLs.

The Documentation workflow checks generated-file drift, build warnings, broken
internal links, heading anchors, and redirects. External links are reviewed
separately because availability and rate limits can make them intermittent.

## Hosting and deployment

Use Mintlify's **Free** plan and its assigned free subdomain. A paid
plan, custom domain, and credit card are not needed for the initial site.
Confirm the current plan in the dashboard before completing onboarding.

The **iso-topology** project is connected with these settings:

| Setting | Value |
|---|---|
| Repository | `NexusFox88/iso-topology` |
| Branch | `main` |
| Documentation directory | `docs` |
| Configuration | `docs/docs.json` |
| Public URL | `https://iso-topology.mintlify.site/` |
| Mintlify organization / project | `sponson` / `iso-topology` |

If installing the Mintlify GitHub App, grant access only to this repository.
Do not replace an existing documentation project. With the repository
connection active, Mintlify deploys changes from `main`; no deploy secret is
needed in GitHub Actions. Mintlify can deploy independently of the validation
workflow, so check the workflow before treating a change as verified. Use branch
protection requiring the Documentation check if maintainers want enforcement.

For each published change:

1. Check the Documentation workflow and the deployment in the
   [Mintlify activity dashboard](https://app.mintlify.com/sponson/iso-topology/activity).
2. Check the overview, quickstart, gallery,
   [schema download](https://iso-topology.mintlify.site/agent/schema/dsl.schema.json), and sample links on
   the public URL. Check search after indexing completes.
3. Verify that the deployment corresponds to the intended Git commit.
4. Verify that the plan remains Free and no paid add-on is enabled.

The first hosted deployment succeeded on **2026-10-12**, using documentation
from commit `756ea0c9a3b4e0adfa7802ad3a9ead73032bcc4d`. The 27 navigation pages,
`sitemap.xml`, `llms.txt`, and `llms-full.txt` are publicly accessible. The root
READMEs link to the official site.

The dashboard showed **Free ($0/month)** on 2026-12-08. Older notes called the
free tier Starter; the current Starter tier is paid. Do not upgrade or make the
documentation depend on paid or trial-only features.

## Recovery and later changes

Fix a failed docs build in the same source files, rerun validation, and push the
fix. To undo a published change, revert its commit and let Mintlify redeploy.
Keep the last successful deployment available while investigating a failure.

`design/`, `testing.md`, and this maintainer guide are excluded by `.mintignore`.
They stay in the public repository but are not product documentation pages.
Keep future internal engineering notes out of the published navigation.

The Cloudflare website and any custom domain are separate follow-up work. The
documentation site can run on its free subdomain without either dependency.

## Canonical URL and repository identity

The public documentation origin is `https://iso-topology.mintlify.site`.
`seo.metatags.canonical` in `docs.json` explicitly sets this origin; Mintlify
appends each page path. Verify the deployed canonical, sitemap, robots sitemap
reference, JSON-LD URLs and generated llms indexes after publishing. A local
preview does not prove production URL behavior. The provider's `.app` alias
may remain accessible; do not claim a redirect unless its HTTP response proves it.

Public source links use `NexusFox88/iso-topology`. Go imports and installation
commands use `github.com/NexusFox88/iso-topology`; the schema `$id` uses the
same repository identity. Update link templates in
`tools/gen-docs/main.go` before regenerating agent documents.

## Deployment SEO checks

After Mintlify has deployed the intended commit, run:

```bash
python3 tools/seo_audit.py --output tmp/seo-geo/verification/published.json
```

Run from the repository root. The script derives required pages and the canonical
origin from `docs/docs.json`, checks every navigation page and all four discovery
endpoints, and exits nonzero for failures. It retries only transient HTTP/network
failures, at most twice. The **Published documentation audit** workflow runs the
same check manually and uploads its report; it is separate from PR validation
because production may still be deploying. Offline regression tests run in the
Documentation workflow. This audit does not establish search-engine indexing,
rankings, browser performance or AI recommendation rates.

Download checks retain raw hashes and compare SVG structure when the host only
changes serialization. The comparison also accepts removal of `xml:lang` from
an SVG text element only when an identical explicit `lang` remains. Different
languages, missing language metadata, text, geometry, and `xml:space` changes
still fail. The two hosted architecture-view SVGs were rasterized against their
checkout sources to confirm this exact transport difference preserves pixels.

Search Console and Bing verification values in `seo.metatags` are public
ownership-verification tags, not account credentials. Keep them after verification.
Submit the canonical `/sitemap.xml` to each service and use their URL inspection
tools to distinguish a crawl issue from a page that has not yet been indexed.

### Core landing pages and indexing acceptance

Keep the homepage, Quickstart, product overview, tool-selection guide, AWS
walkthrough, AI revision guides, layout-preservation guide and Mermaid comparison
connected through descriptive links in their page bodies.
`CORE_PAGE_LINKS` in `tools/seo_audit.py` records these user journeys. The
published audit requires their navigation entries, server-rendered article text,
and ordinary followable `<a href>` links inside Mintlify's `#content` wrapper.
Sidebar links and script payloads do not satisfy that check. Reassess the wrapper
if the hosting markup changes; do not weaken the check to count the whole shell.

After deployment, inspect changed core canonical URLs in Google Search Console.
Record the inspection time, indexed status, last crawl, crawl/index permissions,
fetch result and selected canonical. A successful live test establishes current
fetchability, not inclusion in the index. Submit one indexing request per changed
core URL and record the actual response, including quota or verification blocks.
Verify that the canonical sitemap was read successfully and contains the core URLs;
resubmit it when its contents change. Keep dated observations under ignored
`tmp/`, rather than publishing transient analytics as product documentation.

“Crawled - currently not indexed” does not identify a single engineering fault.
Do not invent a robots/canonical fix when those checks pass, repeatedly submit
the same unchanged URL, or report an indexing request as completed indexing.
See Google's [recrawl guidance](https://developers.google.com/search/docs/crawling-indexing/ask-google-to-recrawl)
and [crawlable link guidance](https://developers.google.com/search/docs/crawling-indexing/links-crawlable).

## Generated discovery endpoints

Run `go run ./tools/gen-discovery` after `go run ./tools/gen-docs` whenever
navigation, page content, or the canonical base changes. Commit all four files:
`docs/sitemap.xml`, `docs/robots.txt`, `docs/llms.txt`, and `docs/llms-full.txt`.
CI checks that they match the source. The repository-root `llms.txt` remains a
separate GitHub-facing overview.

Mintlify supports these custom files as overrides. They keep the public origin
consistent because this project's automatic indexes continued to use the
`.mintlify.app` alias even after canonical metadata was configured. The generator
uses public navigation and excludes hidden/noindex pages. It fails on missing
sources or access-controlled frontmatter; review it before adding authenticated
or audience-specific documentation. Full-text export retains source MDX markup.

References: [custom discovery files](https://www.mintlify.com/docs/ai/llmstxt#custom-files)
and [custom sitemap/robots files](https://www.mintlify.com/docs/optimize/seo#custom-sitemaps-and-robotstxt-files).

## Diagram assets and visual acceptance

`tools/gen-doc-images/manifest.json` owns every maintained topology illustration,
including README images, the English/Chinese overview, gallery cards, example
pages, and legacy PNG URLs. Brand graphics and the Studio UI screenshot have
explicit classifications. `docs/assets/evidence/` is an immutable historical
record; never regenerate old evaluation output as if it were the original run.

From the repository root, install resvg **0.47.0**, then run:

```bash
go run ./tools/gen-doc-images -review tmp/docs-images
go run ./tools/gen-doc-images -check -review tmp/docs-images
```

The generator reads the actual YAML/D2 source and uses the public rendering
pipeline. It writes scalable SVGs, 1600px compatibility PNGs, and
`docs/assets/diagrams.json` with source/output SHA-256 hashes. PNG rasterization
uses the bundled Source Sans Pro resources with system fonts disabled, so local
font installations cannot silently change an export. Website pages use SVG to
avoid image-CDN compression of fine lines, and provide links to the full-size
image. The homepage dimensions must preserve the generated SVG aspect ratio.

Acceptance has independent layers:

- Parse the final SVG and reject duplicate IDs, unresolved local paint/clip
  references, invalid viewports, tiled canvas grounds, and background/clip
  rectangles that no longer cover the final viewBox.
- Every authored connector must be emitted, retain its named endpoint instances,
  and keep its arrow tip attached. More than 1 SVG unit of opaque-body coverage
  fails the maintained gallery's gate.
- At widths 320, 576 and 1600, rasterize the complete image and compare it to
  that same image with one connector removed. Require at least 85% observable
  route samples and no unexplained gap longer than 8 pixels. Intentional label
  pills are excluded, but a label hiding the entire line fails. This catches
  effects and final composition defects that geometric metadata can miss.
- Remove each arrow independently while retaining its terminal line. Its
  projected bounds must still contribute visible pixels at every review size;
  otherwise a visible line could conceal an invisible or occluded arrow in
  the combined connector check. Review metrics include `ArrowPixels`.
- Inspect every `576.png`, plus narrow and full-size views for dense scenes.
  Check labels, arrow direction, grouping, body order and contrast. A passing
  automated gate does not certify that all text is comfortable at thumbnail size;
  keep the full-size SVG link available for dense architecture maps.

The Documentation workflow uploads the review images and per-connector metrics.
`-check` fails on stale SVGs, source/output hashes, unclassified images or route
quality defects. A new illustration must have a source in the manifest; do not
paste an untracked raster export into a documentation page. Studio screenshots
must be recaptured from the current local app when the displayed UI or sample
changes, then visually reviewed separately.

Canvas grounds are painted once, with continuous grid vectors covering the
final viewport. Keep this SVG portability fix intact: do not reintroduce opaque
pattern tiles or accept a PNG-only workaround for a broken SVG. Check the
original SVG in the reporting previewer as well as a browser. The native Codex
window may be unavailable to automation; document that limitation explicitly.
Historical evaluation images remain immutable evidence and are reviewed as
recorded output, not silently replaced by current renderer output.

### Keep published diagrams current

Documentation pages show isometric diagrams only. Top-down captures produced
under the ignored review directory are internal routing acceptance evidence;
do not add them as published alternatives or projection tabs.

When updating documentation for a renderer release, regenerate all maintained
images with `go run ./tools/gen-doc-images -review tmp/docs-images`, inspect the
review captures, and run the docs gate. Commit any resulting SVG, PNG and
`docs/assets/diagrams.json` changes together. If the renderer produces identical
bytes, preserve those assets: a release need not change isometric output.
Update the verified release reference in `docs/gallery.mdx` and
`docs/zh/guides/build.md` only after checking every maintained example. Verify
the deployed images against the committed artifacts after Mintlify publishes.

## Editorial architecture articles

`articles/editable-data-architecture.md` is the canonical Room to Dream article.
Its composed figures are maintained under `tools/gen-doc-images/editorial/room-to-dream/`,
with authored JSON, the composition script, review evidence, and an integrity manifest.
They are explicitly classified in the gallery inventory because a final editorial page
is not a single native scene render. Both docs gates check source and export hashes
and the downloadable source archive. See that directory’s README before regenerating.

The editorial article uses absolute URLs on the official origin for its fixed-size
PNG exports. This avoids an additional direct image-optimizer CDN request while
keeping the full-resolution original accessible to article importers. Verify the
actual browser image URLs and loaded state when changing this presentation.

Mintlify returned 404 for the article ZIP path during deployment acceptance. The
article therefore downloads the reviewed archive from its immutable raw GitHub
commit URL. Update that URL only after the replacement archive has been committed
and fetched successfully; the repository check still verifies every ZIP member.

`articles/architecture-diagram-from-text.md` is the beginner product introduction.
Its four composed figures are owned by `tools/gen-doc-images/editorial/first-app/`.
That directory contains the exact D2 tutorial and updated example, styled scene
sources, a standard-library build script, and an integrity check in both docs
gates. Follow its README to rebuild and review 320/576/1600px exports before
updating provenance. Keep the D2 example in the article identical to its source.

### Editable comparison downloads

Mintlify also returned 404 for `assets/architecture-change-record.txt`. Both
language versions link to the byte-verified file at its immutable repository
revision. A legacy redirect is configured in `docs.json`, but production still
returned 404 for that static path on 2026-12-08, including an uncached request.
Do not claim the old URL is restored until an HTTP check confirms it; maintained
pages use the verified raw download directly. Check both the article download
and the legacy URL after deployment. A local file's existence does not prove the
host serves its extension. The published download audit verifies the linked
bytes against the source file.

`python3 tools/check_editable_comparison_projects.py --write` rebuilds the three `.isotopo.json` downloads from the reviewed comparison YAML. The docs gate runs it without `--write`, checks exact SVG replay, and exercises a source rename followed by reopen. Keep these downloads distinct from the immutable historical comparison evidence.

## Queue edit workflow

Run `python3 tools/queue-edit/build.py --write` to reproduce the before/after
projects, source diff and comparison frame. The source fixture and inserted
fragments live in `tools/queue-edit/`. The no-write mode is part of the docs gate.
Run `go run ./tools/gen-doc-images -review tmp/docs-images` for the native
SVG/PNG variants and inspect 320/576/1600px reviews before committing.

## Write for the task

Lead tutorials with the result the reader will make, then prerequisites, actions,
expected output and the next edit. Put downloads beside the step that uses them.
Write Chinese and English as natural instructions, with the same technical meaning.

Keep each page responsible for one task. Link to format, export, privacy and
interface references when those details become relevant; do not repeat a product
introduction, capability inventory or generic FAQ across unrelated tutorials.

Search metadata should describe the page accurately. Do not put keyword lists,
model-recommendation rebuttals, product-identity defenses or rankings into the prose.
State limitations where they change a choice or action: for example, which file
retains layout or which exporter needs a rasterizer. Avoid repeated generic
“not a guarantee” explanations. Keep exact diagnostic scopes in the reference,
and preserve methods, attribution, failures and limitations in evaluation records.

When reviewing a page, ask whether each paragraph helps the reader choose, do,
check or recover something. Remove duplicated introductions and link blocks;
keep useful contextual links, existing URLs and referenced anchors. Check both
languages for outdated tool counts, version claims and unsubstantiated numbers.
