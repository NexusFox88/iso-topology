#!/usr/bin/env node
// MCPB hosts supply Node; the protocol implementation remains the native Go server.
'use strict';
const { spawn } = require('node:child_process');
const path = require('node:path');
const platforms = { darwin: 'darwin', linux: 'linux', win32: 'windows' };
const architectures = { x64: 'amd64', arm64: 'arm64' };
const os = platforms[process.platform];
const arch = architectures[process.arch];
if (!os || !arch) {
  console.error(`iso-topology does not bundle ${process.platform}/${process.arch}. Supported: macOS, Linux, Windows on x64 or arm64.`);
  process.exit(1);
}
const executable = path.join(__dirname, 'bin', `${os}-${arch}`, `isotopo-mcp${os === 'windows' ? '.exe' : ''}`);
const child = spawn(executable, process.argv.slice(2), { stdio: 'inherit', windowsHide: true });
let failed = false;
child.once('error', error => {
  failed = true;
  console.error(`Cannot start bundled iso-topology MCP server: ${error.message}`);
  process.exitCode = 1;
});
for (const signal of ['SIGINT', 'SIGTERM']) {
  process.on(signal, () => child.kill(signal));
}
child.once('exit', (code, signal) => {
  if (!failed) process.exitCode = code ?? (signal === 'SIGINT' ? 130 : 143);
});
