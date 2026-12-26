# Send a diagram for review

Use a CLI built from this checkout with bridge protocol 1. In the repository root run

```sh
go build -o "$PWD/isotopo" ./cmd/isotopo
export ISOTOPO_BINARY="$PWD/isotopo"
node integrations/export/run.js docs/assets/office-network/office-network.isotopo.json \
  review docs/assets/office-network/before.isotopo.json
```

Open `review/index.html` locally. Compare the wiring plan with the isometric view.
Play the change or read `steps.txt` to see which cable moved. To export one
project, omit the final argument. Always choose a new destination directory.
Share the complete directory only with people allowed to read both source projects.

| Output | What can I change? |
| --- | --- |
| `project.isotopo.json` | The original, byte for byte. Keep this file for Studio. |
| `plan.drawio` | Basic rectangles, text and attached edges. Material, nesting, exact ports and 2.5D projection are lost. |
| `plan.excalidraw` | Shapes, bound text and connections. Shared parent IDs become groups. Check connector bends and font substitution on import. |
| `plan.svg` and `isometric.svg` | Insert into a design file as artwork. Keep `layers.json` for source IDs and hashes. |
| `diagram.motion.svg` and `player.html` | Revision playback when a baseline is supplied. Use `index.html` for static viewing. |

Native documents are one-way approximations. See `handoff.json` for losses and substitutions.
A design plugin can call `canReplace(frame, originalProject, originalSVG)` with the original bytes
to establish provenance. Also check the selected layer for local edits before replacing anything.
When either source is missing, insert a new copy.

## Present or print

In a Python 3.12 environment with Chromium, run the following on your own fresh export.

```sh
python -m pip install playwright==1.56.0 python-pptx==1.0.2
python -m playwright install chromium
python integrations/export/media.py review --video
```

`--video` requires a baseline and FFmpeg with libx264. Omit the switch for print only.
MP4 and GIF use the same timeline, captions and 20 frames per second. Captions are
also in WebVTT. A revision can last up to two minutes. No conversion service is used.

`review.pptx` contains editable headings, page numbers and speaker notes. The
diagram is a single PNG per slide. `media.json` lists each page and source.
PDFs use landscape A4 and Letter with 12 mm margins, proportional fit and Chromium
SVG printing. Filters or transparency can be rasterized. Install a font with the
needed Chinese glyphs on the export machine, inspect the result, then use the PNG
for consistent glyphs across viewers. Keep a solid background for printers that
cannot reproduce transparent layers.
