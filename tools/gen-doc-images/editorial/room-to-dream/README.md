# Room to Dream editorial figures

These five article illustrations and their social cover are editorial compositions,
not the native gallery's single-render exports. The canonical authored topology
inputs are in `scenes/`; `build.py` reads those files without modifying them.
It renders geometry with `isotopo --no-repair`, positions the external captions,
and composes the titles, page furniture, and comparison panels into SVG.

Published assets live in `docs/assets/articles/room-to-dream/`. The article is
`docs/articles/editable-data-architecture.md`. Each vendor deliberately uses its
own layout, palette, typography, and material treatment.

## Rebuild and inspect

From the repository root, with Python 3, Go, and resvg 0.47.0 installed:

```sh
go build -o tmp/editorial-isotopo ./cmd/isotopo
ISOTOPO_BIN="$PWD/tmp/editorial-isotopo" python3 tools/gen-doc-images/editorial/room-to-dream/build.py --output-dir tmp/room-to-dream-review
```

The reviewed exports use macOS Avenir Next, Baskerville, and Menlo. These fonts
are not redistributed. Font substitution on another machine can change the
SVG typography and PNG output. The PNGs preserve the approved appearance;
the SVGs remain editable. This is not a cross-platform byte-equality promise.

The script writes review PNGs and a contact sheet into the temporary output
folder. Review each final SVG at 320, 576, and 1600px with resvg, including labels,
connector ends, the before/after layout, and the small-screen article presentation.
Do not promote a new render merely because it matches an older one.

`current-verification.json` records the latest 12-file same-environment rebuild
check on renderer revision `174ad5a19f987afa7e9e0accdf60fd5530d3c365`.

`verification.json` preserves the initial same-environment repeat-build evidence:
five SVGs and five PNGs matched their preceding build. It is historical evidence,
not a claim that the check script exercises an editing transaction.

## Maintain provenance

`manifest.json` records the reviewed source and artifact hashes. `check.py`, run
by both the local docs gate and Documentation CI, detects source/artifact drift,
unclassified assets, invalid SVG references or dimensions, and stale source ZIP
members. It does not replace visual inspection or rerender proprietary fonts in CI.

After an intentional edit, rebuild and review first. Copy the approved final
SVGs and PNGs into the asset directory, recreate `sources.zip` with fixed ZIP
member timestamps and the members listed in the manifest, then update the hashes.
Keep this script, the scene inputs, and download together; changing the scene
alone does not reproduce the final article page furniture.
