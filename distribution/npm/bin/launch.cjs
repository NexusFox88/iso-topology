'use strict';
const fs = require('node:fs/promises');
const path = require('node:path');
const os = require('node:os');
const crypto = require('node:crypto');
const { spawn, spawnSync } = require('node:child_process');
const release = require('../release.json');
const digest = data => crypto.createHash('sha256').update(data).digest('hex');
async function valid(dir, entry) {
  try {
    for (const [name, sha] of Object.entries(entry.binaries)) {
      if (digest(await fs.readFile(path.join(dir, name))) !== sha) return false;
    }
    return true;
  } catch { return false; }
}
async function ensureBinary() {
  const system = {darwin:'darwin',linux:'linux',win32:'windows'}[process.platform];
  const arch = {x64:'amd64',arm64:'arm64'}[process.arch];
  const entry = release.platforms[`${system}-${arch}`];
  if (!entry) throw new Error(`Unsupported platform ${process.platform}/${process.arch}. Supported: macOS, Linux, Windows on x64/arm64.`);
  const root = process.env.ISOTOPO_CACHE_DIR || path.join(os.homedir(), '.cache', 'iso-topology');
  const target = path.join(root, release.version, `${system}-${arch}`);
  if (await valid(target, entry)) return target;
  await fs.mkdir(path.dirname(target), {recursive:true});
  const lock = target + '.lock';
  for (let i=0;;i++) {
    try { await fs.mkdir(lock); break; }
    catch (err) {
      if (err.code !== 'EEXIST') throw err;
      if (await valid(target,entry)) return target;
      if (i >= 620) throw new Error(`Another installation is unfinished. After checking no installer is running, remove ${lock} and retry.`);
      await new Promise(resolve=>setTimeout(resolve,1000));
    }
  }
  let temp;
  try {
    if (await valid(target,entry)) return target;
    temp = await fs.mkdtemp(path.join(path.dirname(target), '.download-'));
    console.error(`iso-topology: downloading v${release.version} for ${system}/${arch}`);
    const url = `https://github.com/NexusFox88/iso-topology/releases/download/v${release.version}/${entry.asset}`;
    const response = await fetch(url, {signal:AbortSignal.timeout(600000)});
    if (!response.ok) throw new Error(`Download failed: HTTP ${response.status}`);
    const archive = Buffer.from(await response.arrayBuffer());
    if (digest(archive) !== entry.sha256) throw new Error('Archive checksum mismatch; refusing to execute.');
    const file = path.join(temp, entry.asset);
    await fs.writeFile(file, archive);
    // Git Bash may put GNU tar first on PATH; it treats drive letters as remote
    // hosts and cannot unpack ZIP. Windows ships a ZIP-capable BSD tar.
    const tar = process.platform==='win32'
      ? path.join(process.env.SystemRoot || 'C:\\Windows', 'System32', 'tar.exe')
      : 'tar';
    const result = spawnSync(tar, ['-xf', entry.asset, ...Object.keys(entry.binaries)], {cwd:temp,encoding:'utf8'});
    if (result.error || result.status !== 0) throw new Error(`Cannot extract release (tar is required): ${result.error?.message || result.stderr}`);
    for (const name of Object.keys(entry.binaries)) await fs.chmod(path.join(temp,name),0o755);
    if (!await valid(temp, entry)) throw new Error('Executable checksum mismatch; refusing to execute.');
    await fs.unlink(file);
    // Concurrent first launches may finish together. Accept only an intact winner.
    if (await valid(target,entry)) return target;
    await fs.rm(target,{recursive:true,force:true});
    try { await fs.rename(temp,target); }
    catch (err) { if (!await valid(target,entry)) throw err; }
    return target;
  } finally { if (temp) await fs.rm(temp,{recursive:true,force:true}); await fs.rm(lock,{recursive:true,force:true}); }
}
async function launch(name) {
  const dir = await ensureBinary();
  const exe = path.join(dir, name + (process.platform==='win32'?'.exe':''));
  const child = spawn(exe, process.argv.slice(2), {stdio:'inherit',windowsHide:true});
  for (const signal of ['SIGINT','SIGTERM']) process.on(signal,()=>child.kill(signal));
  child.on('error',err=>{console.error(`iso-topology: ${err.message}`);process.exitCode=1;});
  child.on('exit',(code,signal)=>{process.exitCode=code ?? (signal==='SIGINT'?130:143);});
}
module.exports = {launch,ensureBinary,valid};
