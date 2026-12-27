import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { mkdir, readFile, writeFile, copyFile, stat, readdir } from 'node:fs/promises'
import { resolve, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = fileURLToPath(new URL('../../', import.meta.url))
const sdk = join(root, 'integrations/sdk')
const worker = resolve(process.argv[2] ?? 'dist/sdk')
const output = resolve(process.argv[3] ?? 'dist/kit')
const relative = [
  'LICENSES/LICENSE',
  'LICENSES/DEPENDENCIES.txt',
  'LICENSES/Geist-OFL.txt',
  'LICENSES/forma-NOTICE.md',
  'LICENSES/forma.txt',
  'LICENSES/lobehub-icons.txt',
  'LICENSES/open-diagram.txt',
  'go-LICENSE.txt',
  'goldmark-LICENSE.txt',
  'wasm_exec.js',
  'lite.wasm.gz',
  'engine.wasm.gz',
  'lite.wasm',
  'engine.wasm',
]
for (const file of relative)
  if (!(await stat(join(worker, file))).size) throw Error('Empty worker component ' + file)
if (!(await readFile(join(sdk, 'LICENSE'))).equals(await readFile(join(root, 'LICENSE'))))
  throw Error('License mismatch')
await mkdir(output)
const [tar] = JSON.parse(
  execFileSync(
    'npm',
    ['pack', '--offline', '--json', '--ignore-scripts', '--pack-destination', output],
    { cwd: sdk, encoding: 'utf8' },
  ),
)
if (tar.name !== '@nexusfox88/iso-topology-sdk' || !tar.files.some((f) => f.path === 'LICENSE'))
  throw Error('Unexpected package identity')
for (const f of tar.files) {
  if (
    !/^(?:[a-z-]+\.(?:js|d\.ts)|LICENSE|package\.json|protocol\.schema\.json|README\.md)$/.test(
      f.path,
    )
  )
    throw Error('Unexpected package file ' + f.path)
}
const copy = async (file, name) => {
  const dest = join(output, name)
  await mkdir(resolve(dest, '..'), { recursive: true })
  await copyFile(file, dest)
}
for (const file of relative) await copy(join(worker, file), 'public/renderer/' + file)
for (const name of [
  'index',
  'project',
  'diff',
  'changes',
  'editor',
  'session',
  'targets',
  'viewer',
  'worker',
  'worker-runtime',
]) {
  await copy(join(sdk, name + '.js'), 'public/renderer/' + name + '.js')
}
for (const name of ['office-network.svg', 'office-network.isotopo.json', 'before.isotopo.json'])
  await copy(join(root, 'docs/assets/office-network', name), 'public/' + name)
for (const name of ['public/index.html', 'demo.mjs', 'diagram.jsx', 'README.md'])
  await copy(join(root, 'integrations/distribution', name), name)
await writeFile(
  join(output, 'package.json'),
  JSON.stringify(
    {
      name: 'office-preview',
      private: true,
      type: 'module',
      dependencies: { [tar.name]: 'file:./' + tar.filename },
    },
    null,
    2,
  ) + '\n',
)
const hash = async (file) =>
  createHash('sha256')
    .update(await readFile(join(output, file)))
    .digest('hex')
const files = {}
for (const path of (await readdir(output, { recursive: true })).sort()) {
  if ((await stat(join(output, path))).isFile())
    files[path.replaceAll('\\', '/')] = await hash(path)
}
await writeFile(
  join(output, 'checksums.json'),
  JSON.stringify(
    { name: tar.name, version: tar.version, protocol: 1, integrity: tar.integrity, files },
    null,
    2,
  ) + '\n',
)
console.log(tar.filename, tar.integrity, Object.keys(files).length, 'files')
