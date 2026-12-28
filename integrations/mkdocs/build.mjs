import { build } from 'esbuild'
import { fileURLToPath } from 'node:url'
import { resolve, join } from 'node:path'
import { cp, readdir, writeFile, readFile, mkdir } from 'node:fs/promises'

const base = fileURLToPath(new URL('.', import.meta.url))
const out = resolve(process.env.OUT_DIR || join(base, '../../dist/mkdocs'))
await mkdir(out, { recursive: true })
for (const file of ['pyproject.toml', 'mkdocs_iso_topology/__init__.py', 'README.md'])
  await cp(join(base, file), join(out, file))
const pkg = join(out, 'mkdocs_iso_topology')
await cp(join(base, '../../LICENSE'), join(pkg, 'LICENSE'))
const result = await build({
  absWorkingDir: resolve(base, '..'),
  entryPoints: ['mkdocs/compiler.mjs'],
  outfile: join(pkg, 'compiler.cjs'),
  target: 'node20',
  platform: 'node',
  format: 'cjs',
  bundle: true,
  metafile: true,
})
const notices = []
const dirs = new Set()
for (const path of Object.keys(result.metafile.inputs)) {
  const dir = path.match(/^.*node_modules\/(?:@[^/]+\/)?[^/]+/)?.[0]
  if (!dir || dirs.has(dir)) continue
  dirs.add(dir)
  const folder = resolve(base, '..', dir)
  const { name, version } = JSON.parse(await readFile(join(folder, 'package.json'), 'utf8'))
  const licenses = (await readdir(folder)).filter((f) => /^license/i.test(f))
  if (!licenses.length) throw Error('Missing license for ' + name)
  notices.push(name + ' ' + version)
  for (const license of licenses) notices.push(await readFile(join(folder, license), 'utf8'))
}
if (!dirs.size) throw Error('No dependencies found')
await writeFile(join(pkg, 'NOTICE.txt'), notices.join('\n\n'))
