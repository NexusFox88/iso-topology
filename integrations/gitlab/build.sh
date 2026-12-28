#!/usr/bin/env bash
# Build on the maintainer's machine, outside merge request pipelines.
set -euo pipefail
cd "$(dirname "$0")/../.."
image="${1:?Supply a local image tag}"
arch="${2:-$(go env GOHOSTARCH)}"
case "$arch" in
  amd64|arm64) ;;
  *) echo "Expected amd64 or arm64" >&2; exit 2 ;;
esac
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
tools="$stage/tools"
mkdir -p "$tools"/integrations/{action,gitlab,sdk}
# Only the runtime and its notices enter the Docker build context.
cp integrations/gitlab/Dockerfile "$stage/"
cp integrations/gitlab/check.mjs "$tools/integrations/gitlab/"
cp integrations/action/{check.js,run.js,report.js} "$tools/integrations/action/"
cp integrations/sdk/{index.js,node.js,project.js,targets.js} "$tools/integrations/sdk/"
printf '{"type":"module","private":true}\n' > "$tools/package.json"
export CGO_ENABLED=0 GOOS=linux GOARCH="$arch"
python3 integrations/notices.py "$tools/LICENSES"
go build -trimpath -buildvcs=false -ldflags="-s -w -X main.buildVersion=0.29.1+bridge.1" \
  -o "$tools/isotopo" ./cmd/isotopo
docker build --platform "linux/$arch" --tag "$image" "$stage"
