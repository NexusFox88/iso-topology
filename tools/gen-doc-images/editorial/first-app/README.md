# Your app, explained: editable article figures

The beginner article is `docs/articles/architecture-diagram-from-text.md`.
`scenes/hero.json` and `scenes/expanded.json` describe the styled overview and
background-job architecture. `scenes/first-app.d2` is the exact copyable example
shown beside its output; `first-app-updated.d2` applies the article's small edit.
Headings and captions are composed around native renderer output by `build.py`.

## Rebuild and review

From the repository root, with Python 3, Go, and resvg 0.47.0 installed:

```sh
go build -o tmp/editorial-isotopo ./cmd/isotopo
ISOTOPO_BIN="$PWD/tmp/editorial-isotopo" python3 tools/gen-doc-images/editorial/first-app/build.py --output-dir tmp/first-app-review
```

The script uses Python's standard library. It emits the four final SVG/PNG pairs
and 320/576/1600px review images. The reviewed typography uses Arial and Menlo;
font substitution may change PNG output on another system. The PNG exports
preserve the reviewed appearance. This is not a cross-platform byte-equality claim.

Inspect readable labels, arrow direction, endpoint attachment, and the distinction
between the styled YAML-compatible JSON scenes and the simpler D2 example.
The expanded scene deliberately moves the database write to the worker.
D2 recomputes layout; neither example promises stability for arbitrary edits.

Published images live in `docs/assets/articles/first-app/`. After an intentional
change, rebuild and inspect first, copy the approved four SVG/PNG pairs there,
and update `manifest.json` with source and artifact SHA-256 values. `check.py`
runs in both docs gates. It checks inventory, hashes, SVG references and
viewports, PNG dimensions, and the copyable article example against its source.
Do not update the hashes to accept an unreviewed output.
