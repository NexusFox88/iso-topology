#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
base=iso-topology-quarkus
version=0.1.0
sdk="${SDK_DIR:-$PWD/dist/sdk}"
out="${OUT_DIR:-$PWD/dist}"
test -s "$sdk/lite.wasm.gz" || { echo "Run bash integrations/sdk/build-worker.sh first." >&2; exit 1; }
mkdir -p "$out"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
dir="$tmp/$base-$version"
mkdir -p "$dir/lib" "$dir/example"
(cd integrations/quarkus && mvn -B -ntp "-Disotopo.sdk=$sdk" "$@" package)
cp LICENSE integrations/quarkus/{install.sh,README.md} "$dir"
cp integrations/quarkus/pom.xml "$dir/lib/parent.pom"
for module in runtime deployment; do
  cp integrations/quarkus/$module/pom.xml "$dir/lib/$module.pom"
  cp integrations/quarkus/$module/target/$base*"-$version.jar" "$dir/lib/$module.jar"
done
unzip -p "$dir/lib/deployment.jar" dev-ui/sdk/lite.wasm.gz | gzip -t
cp -R integrations/quarkus/example/{src,pom.xml,check-digit.patch,shop.json} "$dir/example/"
COPYFILE_DISABLE=1 tar -czf "$out/$base-$version.tar.gz" -C "$tmp" "$base-$version"
