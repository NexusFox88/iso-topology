#!/usr/bin/env bash
# Build the desktop VSIX for the Go target. CI builds previews by default.
set -euo pipefail
cd "$(dirname "$0")/../.."
root="$PWD"
channel=${1:-preview}
os=$(go env GOOS)
arch=$(go env GOARCH)
case "$os" in
  windows) os=win32 ;;
  darwin|linux) ;;
  *) echo "Unsupported desktop OS: $os" >&2; exit 2 ;;
esac
case "$arch" in
  amd64) arch=x64 ;;
  arm64) ;;
  *) echo "Unsupported desktop architecture: $arch" >&2; exit 2 ;;
esac
target="$os-$arch"
version=$(node -p "require('./distribution/release.json').version")
flags=(--no-dependencies --target "$target")
case "$channel" in
  preview) flags+=(--pre-release); out="${OUT_DIR:-$root/dist/vscode}" ;;
  stable) out="${OUT_DIR:-$root/dist/vscode/stable}" ;;
  *) echo "Usage: $0 [preview|stable]" >&2; exit 2 ;;
esac
mkdir -p "$out"
out="$(cd "$out" && pwd)"
stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
export PATH="$root/integrations/node_modules/.bin:$PATH"
cp integrations/vscode/{package.json,syntax.json,file.svg,README.md,CHANGELOG.md} LICENSE "$stage/"
cp integrations/vscode/icon-192.png docs/assets/office-network/office-network.{isotopo.json,png} "$stage/"
python3 integrations/notices.py "$stage/LICENSES"
for dep in yaml; do
  cp "integrations/node_modules/$dep/"LICENSE* "$stage/LICENSES/$dep.txt"
done
mkdir -p "$stage/bin"
binary="isotopo$(go env GOEXE)"
go build -trimpath -ldflags="-s -w -X main.buildVersion=$version" -o "$stage/bin/$binary" ./cmd/isotopo
esbuild integrations/vscode/extension.mjs --bundle --loader:.svg=base64 --loader:.png=base64 --platform=node --main-fields=module,main --target=node20 --external:vscode --outfile="$stage/extension.cjs"
esbuild integrations/vscode/panel.js --bundle --platform=browser --target=chrome120 --outfile="$stage/media/visual.js"
cd "$stage"
vsce package "${flags[@]}" --out "$out/iso-topology-$target.vsix"
python3 "$root/integrations/vscode/check_package.py" "$out/iso-topology-$target.vsix" "$target" "$channel"
