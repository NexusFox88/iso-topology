# Curated gallery

`catalog.json` owns the 21 selected cases, their questions, image sources,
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
those sources useful without JavaScript. The frame uses shared light/dark tokens;
exported artwork keeps its authored colors.

For browser acceptance, run `mint dev` from `docs/`, then evaluate
`tools/gallery/check_home_carousel.js` in the rendered homepage. Run it for English
and Chinese at desktop and phone widths. It checks every slide and its four links,
constant artwork bounds, keyboard wraparound and isolation from Mintlify's stale
React link handlers. Also click an Agent entry after switching slides and confirm
the actual destination. Inspect both themes, exercise a real touch swipe, and
verify autoplay pauses on hover, user interaction, hidden pages and reduced motion.

The player must fit the initial viewport, including the site's navigation,
headline and all player controls. Run the browser check at 1440×900, 1366×768,
1280×720, 1024×768, 768×1024, 390×844, 375×667, 320×568 and 844×390 in both
languages. Start at scroll position zero; do not use tall screenshots or scroll
the player into view to pass. Check image bounds after font loading and resize.
Short viewports use named slide selectors without thumbnail images to preserve
space for the artwork; full-size SVG remains available for reading small labels.

The intro's code block follows the selected artwork. `home-prompts.js` is
generated from the catalog's first task sentence and `request_summary_zh`.
Both languages show the installation instruction, the case's setup/template
guide URL, the requested edit and save/export requirements. Copy exactly the
visible code text. Keep the block below the player on phones and short screens.
Browser acceptance checks all 13 localized requests, code-block semantics,
installation visibility, clipboard parity, denied access and placement.

The lead artwork is the LangChain example; ClickHouse remains in the collection.
Keep the original wide artwork stage. On desktop, copying the visible setup/edit
request is the primary action; native start links remain available without scripts
or when prompt data is unavailable. On mobile, Get started scrolls to the nearby
request. Manual setup and the real queue-edit proof are secondary links, and that
proof appears before the full gallery. Copy success is announced visibly as well
as to assistive technology.

Homepage content shares the navigation width and gutters, including tablet and
wide desktop layouts. Actions use square corners. Browser acceptance compares
both content edges with the live navigation and checks action corner radii.
