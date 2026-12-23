# Azure and Google Cloud trace illustrations

The editable projects in `docs/assets/cloud-traces` own the geometry, service
icons and connectors. Each is a simulated architecture. The Microsoft and Google
icon sources and reference designs are linked in the corresponding articles.

Run from the repository root with Go, Python 3, resvg 0.47.0 and ffmpeg with
libx264. The renderer uses the D2 font files from the Go module cache.

```sh
go run ./tools/gen-doc-images
python3 tools/gen-doc-images/editorial/cloud-traces/film.py
go run ./tools/gen-doc-images -check -review tmp/docs-images
```

The film reads the actual SVG routes in authored order. A negative step
`-1-i` traverses connector i in reverse for a DNS response. If a connector
changes, check every step against the new endpoints. Figures add reading
numbers, a legend, larger arrowheads and a centered AlloyDB caption. Movies add
English explanations, chapter markers and a selectable Chinese subtitle track.

Inspect the 320, 576 and 1600 px reviews under `tmp/docs-images/cloud-traces`,
then play both videos. Check the Azure switch at 9 seconds and the Google Cloud
transition to offline evaluation at 17.9 seconds. After reviewing intentional
changes, record the new hashes and check the examples.

```sh
python3 - <<'PY'
import hashlib, json
from pathlib import Path
assets = Path("docs/assets/cloud-traces")
manifest = Path("tools/gen-doc-images/editorial/cloud-traces/hashes.json")
files = {name: hashlib.sha256((assets / name).read_bytes()).hexdigest()
         for name in json.loads(manifest.read_text())}
manifest.write_text(json.dumps(files, indent=2) + "\n")
PY
python3 tools/gen-doc-images/editorial/cloud-traces/check.py
```
