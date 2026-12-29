#!/usr/bin/env bash
set -euo pipefail
[[ $BASE =~ ^[0-9a-f]{40}$ && $HEAD_SHA =~ ^[0-9a-f]{40}$ && $DIAGRAM == *.drawio ]]
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
read_blob() {
  local ref="$1:$DIAGRAM"
  [[ $(git cat-file -t "$ref") == blob && $(git cat-file -s "$ref") -le 8388608 ]]
  git cat-file blob "$ref" > "$2"
}
read_blob "$BASE" "$tmp/base.drawio"
read_blob "$HEAD_SHA" "$tmp/head.drawio"
# Build only from the pinned action, outside the proposed workspace.
GOWORK=off go -C "$GITHUB_ACTION_PATH/../.." build -mod=readonly -buildvcs=false -o "$tmp/isotopo" ./cmd/isotopo
"$tmp/isotopo" review "$tmp/base.drawio" "$tmp/head.drawio" --insert "$SOURCE_ID" "$NEW_ID" "$TARGET_ID" --json
