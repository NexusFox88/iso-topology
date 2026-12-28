#!/usr/bin/env bash
# Build isolated consumer projects from the SDK's public package contents.
set -euo pipefail
cd "$(dirname "$0")/../.."
out="${OUT_DIR:-$PWD/dist/field-guide}"
mkdir -p "$out"
out=$(cd "$out" && pwd)
export ISOTOPO_BINARY="$out/isotopo$(go env GOEXE)" NEXT_TELEMETRY_DISABLED=1
go build -trimpath -o "$ISOTOPO_BINARY" ./cmd/isotopo
OUT_DIR="$out/renderer" bash integrations/sdk/build-worker.sh
mkdir -p "$out/sdk"
(cd integrations/sdk && npm pack --offline --pack-destination "$out" --silent > "$out/archive")
tar -xzf "$out/$(cat "$out/archive")" -C "$out/sdk" --strip-components=1
for host in next vitepress; do
  site="$out/examples/$host"
  mkdir -p "$site/public"
  cp -R "integrations/examples/$host/." "$site/"
  cp docs/assets/office-network/office-network.{isotopo.json,svg} "$site/public/"
  cp docs/assets/office-network/before.isotopo.json "$site/public/"
  cp integrations/examples/office.js "$site/"
  mkdir -p "$site/public/renderer"
  cp -R "$out/renderer/." "$site/public/renderer/"
  (
    cd "$site"
    npm ci --prefix "$site" --install-links --ignore-scripts --no-fund --no-audit
    npm run build
  )
done

site="$out/examples/docusaurus"
mkdir -p "$site/network"
cp -R integrations/examples/docusaurus/. "$site/"
cp docs/assets/office-network/office-network.isotopo.json "$site/network/office.isotopo.json"
(
  cd "$site"
  npm ci --prefix "$site" --install-links --ignore-scripts --no-fund --no-audit
  DOCUSAURUS_TELEMETRY_DISABLED=1 node_modules/.bin/docusaurus build
)
