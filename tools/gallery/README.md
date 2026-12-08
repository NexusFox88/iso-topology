# Curated gallery

`catalog.json` owns the fifteen selected cases, their questions, image sources,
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
