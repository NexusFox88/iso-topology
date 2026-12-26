#!/usr/bin/env bash
# Build two static guides and both talks from the C17 review.
set -euo pipefail
cd "$(dirname "$0")/../.."
review=$(cd "${1:?pass the directory with review.mp4}" && pwd)
mkdir -p dist
out=$(mktemp -d "$PWD/dist/publication.XXXXXX")
export ISOTOPO_BINARY="$out/isotopo$(go env GOEXE)" ASTRO_TELEMETRY_DISABLED=1
go build -trimpath -o "$ISOTOPO_BINARY" ./cmd/isotopo
mkdir -p "$out/sdk" "$out/examples" "$out/public"
(cd integrations/sdk && npm pack --offline --pack-destination "$out" --silent > "$out/archive")
tar -xzf "$out/$(cat "$out/archive")" -C "$out/sdk" --strip-components=1
cp -R integrations/examples/{astro,talk} "$out/examples/"
cp docs/assets/office-network/office-network.isotopo.json "$out/examples/astro/input/"
(
  cd "$out/examples/astro"
  npm ci --prefix "$PWD" --install-links --ignore-scripts --no-fund --no-audit
  node prepare.mjs
  node_modules/.bin/astro build
  cp -R dist "$out/public/handbook"
)
(
  cd "$out/examples/talk"
  npm ci --prefix "$PWD" --ignore-scripts --no-fund --no-audit
  node_modules/.bin/playwright install chromium
  node prepare.mjs "$review"
  node_modules/.bin/slidev build slides.md --base /talk/
  cp -R dist "$out/public/talk"
  cp marp.html "$out/public/"
)
printf 'Serve the public directory on localhost: %s/public\n' "$out"
