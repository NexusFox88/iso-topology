#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p dist/playground
cp playground/* dist/playground/
python3 tools/export_downloads.py
# Keep the browser exercises and downloadable projects on the same sources.
cp docs/assets/aws-agent/before.yaml dist/playground/aws.yaml
cp docs/assets/read-routing/primary.yaml dist/playground/replica.yaml
cp docs/assets/aws-agent/before.png dist/playground/aws.png
cp docs/assets/read-routing/primary.png dist/playground/replica.png
copy_exercise() {
  cp "docs/assets/$2.isotopo.json" "dist/playground/$1.isotopo.json"
  cp "docs/assets/$2.png" "dist/playground/$1.png"
  cp "tools/diagram_review/rules/$1.json" "dist/playground/$1.rule.json"
}
copy_exercise store solutions/store-current
copy_exercise sql field-notes/langchain-sql-agent
copy_exercise team field-notes/langchain-multi-agent
node --input-type=module -e 'import {templates} from "./playground/templates.js"; console.log(JSON.stringify(templates))' |
  go run ./cmd/isotopo-playground --previews
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/playground/
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o dist/playground/engine.wasm ./cmd/isotopo-playground
gzip -n -9 -c dist/playground/engine.wasm > dist/playground/engine.wasm.gz
GOOS=js GOARCH=wasm go build -tags playgroundlite -trimpath -ldflags='-s -w' -o dist/playground/lite.wasm ./cmd/isotopo-playground
gzip -n -9 -c dist/playground/lite.wasm > dist/playground/lite.wasm.gz
fingerprint=$(cat dist/playground/{lite,engine}.wasm.gz | shasum -a 256 | cut -c1-20)
sed "s/const build = 'development'/const build = '$fingerprint'/" playground/worker.js > dist/playground/worker.js
printf '{"commit":"%s"}\n' "$(git rev-parse HEAD)" > dist/playground/version.json
printf 'Playground built: dist/playground\n'
