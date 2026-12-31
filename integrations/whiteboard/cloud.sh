#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
out=${1:?Supply a new absolute output directory.}
[[ $out == /* ]] || { echo "Use an absolute directory path." >&2;exit 1; }
mkdir "$out"
for name in aws azure gcp;do
  node ../mermaid/cli.mjs "../mermaid/examples/$name.mmd" "$out/$name"
  cp "$out/$name/diagram.isotopo.json" "$out/$name.isotopo.json"
  for view in iso top;do
    cp "$out/$name/diagram-$view.svg" "$out/$name-$view.svg"
    python3 png.py "$out/$name-$view.svg" "$out/$name-$view.png"
  done
done
