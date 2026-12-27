import { cp, mkdir } from 'node:fs/promises'
import { join, resolve } from 'node:path'
const dir = resolve(process.argv[2] || 'dist/chrome')
const sdk = resolve(process.env.OUT_DIR || 'dist/sdk')
await mkdir(dir)
for (const file of ['README.md', 'manifest.json', 'open.html', 'viewer.html', 'viewer.js']) {
  await cp(new URL(file, import.meta.url), join(dir, file))
}
for (const asset of [
  'index.js',
  'viewer.js',
  'project.js',
  'targets.js',
  'worker.js',
  'worker-runtime.js',
  'lite.wasm.gz',
  'engine.wasm.gz',
  'wasm_exec.js',
  'LICENSES',
  'go-LICENSE.txt',
  'goldmark-LICENSE.txt',
]) {
  await cp(join(sdk, asset), join(dir, 'renderer', asset), { recursive: true })
}
await cp(new URL('../../LICENSE', import.meta.url), join(dir, 'LICENSE.txt'))
