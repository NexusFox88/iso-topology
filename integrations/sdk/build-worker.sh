#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
out="${OUT_DIR:-dist/sdk}"
mkdir -p "$out"
cp integrations/sdk/{worker-runtime,worker,index,project,targets,viewer,session,editor,diff,changes}.js "$out/"
python3 integrations/notices.py "$out/LICENSES" --worker
python3 scripts/build-browser-engines.py ./cmd/isotopo-worker "$out"
