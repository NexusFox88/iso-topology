#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
: "${IDE_HOME:?Set IDE_HOME to the PyCharm 2025.1.2 Contents directory}"
if [[ "$(go env GOOS)/$(go env GOARCH)" != darwin/arm64 ]]; then
  echo "This preview packages the macOS Apple Silicon renderer." >&2
  exit 1
fi
out="${OUT_DIR:-$PWD/dist/jetbrains}"
mkdir -p "$out"
out="$(cd "$out" && pwd)"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
plugin="$stage/iso-topology"
mkdir -p "$stage/classes" "$plugin/lib" "$plugin/bin"
jdk="${JAVA_HOME:-$IDE_HOME/jbr/Contents/Home}"
"$jdk/bin/javac" --release 21 -encoding UTF-8 -proc:none \
  -cp "$IDE_HOME/lib/*:$IDE_HOME/lib/modules/*" \
  -d "$stage/classes" integrations/jetbrains/src/io/github/nexusfox88/isotopology/*.java
cp -R integrations/jetbrains/resources/. "$stage/classes/"
(cd "$stage/classes" && zip -q -r "$plugin/lib/iso-topology.jar" META-INF io cube.svg)
go build -trimpath -ldflags="-s -w -X main.buildVersion=0.29.1+bridge.1" -o "$plugin/bin/isotopo" ./cmd/isotopo
python3 integrations/notices.py "$plugin/LICENSES"
cp LICENSE integrations/jetbrains/README.md "$plugin/"
(cd "$stage" && zip -q -r plugin.zip iso-topology)
mv "$stage/plugin.zip" "$out/iso-topology-pycharm-mac-arm64.zip"
