import { build } from 'esbuild'
import { mkdir, copyFile, writeFile, readFile } from 'node:fs/promises'
import { resolve, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { brand } from '../../design/brands.js'
import { createHash } from 'node:crypto'
const src = fileURLToPath(new URL('.', import.meta.url))
const out = resolve(process.argv[2] ?? 'dist/industries')
await mkdir(out)
await build({
  entryPoints: [join(src, 'run.js')],
  bundle: true,
  format: 'esm',
  platform: 'node',
  target: 'node20',
  outfile: join(out, 'run.mjs'),
})
for (const file of ['README.md', 'demo.svg', '../../../LICENSE'])
  await copyFile(join(src, file), join(out, file.split('/').at(-1)))
await writeFile(
  join(out, 'package.json'),
  JSON.stringify({
    name: 'iso-topology-exercises',
    version: '0.1.0-alpha.1',
    private: true,
    license: 'Apache-2.0',
  }),
)
const records = {}
for (const [key, path, id, from, to] of [
  ['campus', 'office-network/office-network', 'build', 'Build 02', 'CI 02'],
  ['cloud', null, 'web_a', 'Web A', 'Edge A'],
  ['pipeline', 'plates/data-pipeline', 'events', 'Order events', 'Cart events'],
]) {
  const project = path
    ? await readFile(join(src, '../../../docs/assets/' + path + '.isotopo.json'), 'utf8')
    : (await brand('aws', out)).project
  if (/data:image|cloud:\/\//.test(project)) throw Error('Use built-in assets for ' + key)
  await writeFile(join(out, key + '.isotopo.json'), project)
  records[key] = { id, from, to, sha256: createHash('sha256').update(project).digest('hex') }
}
await writeFile(join(out, 'tickets.json'), JSON.stringify(records, null, 2))
