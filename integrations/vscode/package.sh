#!/usr/bin/env bash
# Bundle the CLI for the current desktop or the Linux builder's Apple Silicon target.
set -euo pipefail
cd "$(dirname "$0")/../.."
root="$PWD"
target=$(node -p "process.platform+'-'+process.arch")
if [[ "$(go env GOOS)/$(go env GOARCH)" == darwin/arm64 ]]; then
  target=darwin-arm64
fi
out="${OUT_DIR:-$root/dist/vscode}"
mkdir -p "$out"
out="$(cd "$out" && pwd)"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
export PATH="$root/integrations/node_modules/.bin:$PATH"
cp integrations/vscode/{package.json,syntax.json,file.svg,README.md} LICENSE "$stage/"
cp docs/assets/icon-192.png docs/assets/office-network/office-network.{isotopo.json,png} "$stage/"
python3 integrations/notices.py "$stage/LICENSES"
for dep in yaml; do
  cp "integrations/node_modules/$dep/"LICENSE* "$stage/LICENSES/$dep.txt"
done
mkdir -p "$stage/bin"
binary="isotopo$(go env GOEXE)"
go build -trimpath -ldflags="-s -w -X main.buildVersion=0.29.1+bridge.1" -o "$stage/bin/$binary" ./cmd/isotopo
esbuild integrations/vscode/extension.mjs --bundle --platform=node --main-fields=module,main --target=node20 --external:vscode --outfile="$stage/extension.cjs"
esbuild integrations/vscode/panel.js --bundle --platform=browser --target=chrome120 --outfile="$stage/media/visual.js"
cd "$stage"
vsce package --no-dependencies --target "$target" --pre-release --out "$out/iso-topology-$target.vsix"
python3 "$root/integrations/vscode/check_package.py" "$out/iso-topology-$target.vsix" "$target"
