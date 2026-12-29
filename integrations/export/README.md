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

## Edit a copy in draw.io

Open `plan.drawio` in draw.io. Double-click **Build 02**, rename it **CI 02** and
save a copy as `edited.drawio`. Reopen that copy. The orange C17 cable should still
end at the renamed device. You can move the device and the cable stays attached.

The copy keeps its own labels, positions and connections. To change both the
plan and the isometric view, edit `project.isotopo.json` in Studio and export
to a new directory. Keep your draw.io copy for any formatting you want to reuse.

The root object's `isoSource` and `isoSha256` identify the original export.
Use `layers.json` to match the original node IDs. Fonts may differ, and draw.io
routes to the device boundary without the original port constraints.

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

## Check the office layout in 3D

With the integration dependencies installed and `ISOTOPO_BINARY` set as above, run

```sh
node integrations/export/scene.mjs docs/assets/office-network/office-network.isotopo.json office.gltf
```

Import `office.gltf` in a glTF 2.0 viewer. Select the **Isometric** camera and match the viewport in `extras.viewport` (2629 × 1508 for this drawing). Device names are stable IDs. Each device's label and base elevation are in its extras. One diagram unit maps to 1 cm in this illustrative scene. The vertical axis in glTF is Y. The office example has nine boxes and nine line strips.

The prototype handles one flat office composite of rectangular parts. It uses box dimensions and top colors, with no text meshes or rack detailing. Cable paths are centerlines, so some importers show them only in wireframe. Check `extras.warnings` before using the scene. Use the original project for edits. There is no import of scene changes back into the project.

## Make a two-slide briefing from a bundle

Install `resvg` on PATH and `python-pptx==1.0.2` in your Python environment.
Run these commands from the repository root using trusted local drawings.

```sh
isotopo bundle docs/assets/plates/aws-dual-az.isotopo.json aws
python3 integrations/export/briefing.py aws integrations/export/aws.json aws.pptx
isotopo network render network/testdata/office.yaml racks --failure device:access_a --move C17 access_a:A08 access_b:B08
python3 integrations/export/briefing.py racks integrations/export/rack.json change.pptx
```

Edit the titles, captions and notes directly in PowerPoint. The images are
static. To change a connection, edit the source project, rebuild into a new
directory and choose a new output filename. Update the text in the JSON
recipe if your conclusions change. The exporter never overwrites a deck.

## Make an editable copy of a small D2 graph

For ongoing D2 work, keep the original and use `isotopo render`. To try
moving a node in Studio on a separate YAML project, run this experiment
from the source checkout with Go installed.

```sh
go run ./tools/d2-copy tools/d2-copy/testdata/labels.d2 copy.isotopo.json
isotopo studio copy.isotopo.json
```

Drag **Gateway**, wait for the save indicator and reopen the copy. Follow
**enqueue** to **Processor**. The copy has a new layout and no link back
to the D2 file. The tool refuses to overwrite an existing file.

[Ten small inputs](../../tools/d2-copy/testdata) illustrate the scope.
Declare every node, including parents, with lowercase IDs. Use one declaration
or directed `->` connection per line. Dotted paths group nodes. Parallel edges
and plain Unicode labels are checked in source order. Style blocks, icons,
unsupported syntax and undeclared endpoints stop the copy. Inspect spacing
and parallel lines before sharing. This source-only experiment does not add
an import command to the installed CLI.
