import { build } from 'esbuild'
import { cp, mkdir, copyFile, writeFile } from 'node:fs/promises'
import { resolve, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { descriptor } from './catalog.js'
const folder = fileURLToPath(new URL('.', import.meta.url))
const out = resolve(process.argv[2] ?? 'dist/extensions')
await mkdir(out)
await build({
  entryPoints: [join(folder, 'cli.js')],
  bundle: true,
  format: 'cjs',
  platform: 'node',
  target: 'node20',
  outfile: join(out, 'cli.js'),
})
await build({
  entryPoints: [join(folder, '../rules/run.js')],
  bundle: true,
  format: 'cjs',
  platform: 'node',
  target: 'node20',
  outfile: join(out, 'rules.cjs'),
})
await cp(join(folder, 'author'), join(out, 'author'), { recursive: true })
await writeFile(join(out, 'package.json'), JSON.stringify({ private: true, type: 'commonjs' }))
for (const file of ['README.md', 'manifest.schema.json', 'graph.schema.json'])
  await copyFile(join(folder, file), join(out, file))
await copyFile(join(folder, '../../LICENSE'), join(out, 'LICENSE'))
await copyFile(join(folder, '../node_modules/yaml/LICENSE'), join(out, 'yaml-LICENSE'))
await copyFile(join(folder, '../netbox/example/office.json'), join(out, 'office.json'))
for (const id of [
  'netbox',
  'compose',
  'kubernetes',
  'terraform',
  'dbt',
  'openapi',
  'otel',
  'langgraph',
])
  await writeFile(join(out, id + '.json'), descriptor(id))
