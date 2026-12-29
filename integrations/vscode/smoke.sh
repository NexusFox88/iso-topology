#!/usr/bin/env bash
# Exercise the exact Linux package on a disposable GitHub-hosted runner.
set -euo pipefail
package="${1:?VSIX directory}/iso-topology-linux-x64.vsix"
out=${2:?Evidence directory}
python3 -m pip install playwright==1.56.0 Pillow==12.2.0
(cd integrations && node --input-type=commonjs <<'NODE'
const { download } = require('@vscode/test-electron')
const cachePath = require('node:path').join(process.env.RUNNER_TEMP, 'code-test')
download({ version: '1.147.0', cachePath }).then(exe =>
  require('node:fs').writeFileSync(process.env.RUNNER_TEMP + '/code-path.txt', exe))
NODE
)
xvfb-run -a --server-args="-screen 0 1600x1050x24" python3 integrations/test/vscode_desktop.py \
  "$(cat "$RUNNER_TEMP/code-path.txt")" "$package" "$out"
