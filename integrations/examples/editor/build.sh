#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../../.."
out="${OUT_DIR:-dist/editor}"
mkdir -p "$out"
OUT_DIR="$out/renderer" bash integrations/sdk/build-worker.sh
cp integrations/examples/editor/{index.html,serve.py} docs/assets/office-network/before.isotopo.json LICENSE "$out/"
printf 'Run python3 "%s/serve.py" to start the local demo.\n' "$out"
