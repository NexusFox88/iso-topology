#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p dist/playground
cp playground/* dist/playground/
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/playground/
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o dist/playground/engine.wasm ./cmd/isotopo-playground
gzip -n -9 -c dist/playground/engine.wasm > dist/playground/engine.wasm.gz
printf '{"commit":"%s"}\n' "$(git rev-parse HEAD)" > dist/playground/version.json
printf 'Playground built: dist/playground\n'
