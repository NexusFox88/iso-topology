import { readFile, writeFile, mkdir } from 'node:fs/promises'
import { createHash } from 'node:crypto'
import { join } from 'node:path'
import assert from 'node:assert/strict'
import { createAssetResolver } from '../../sdk/assets.js'
import { createNativeEngine } from '../../sdk/node.js'

const [command, name, out, logo, sha256] = process.argv.slice(2)
const read = (path) => readFile(new URL(path, import.meta.url), 'utf8')
const tickets = JSON.parse(await read('tickets.json'))
if (
  !['make', 'check'].includes(command) ||
  !Object.hasOwn(tickets, name) ||
  !out ||
  !logo ||
  !/^([a-f0-9]{64})$/.test(sha256)
)
  throw Error(
    'Use make or check, a template (campus, cloud, pipeline), output folder, relative logo path and approved SHA-256.',
  )
const ticket = tickets[name]
const baseline = await read(name + '.isotopo.json')
assert.equal(createHash('sha256').update(baseline).digest('hex'), ticket.sha256)
const resolver = await createAssetResolver('.', { icons: { local: { path: logo, sha256 } } })
const { uri } = await resolver.icon('local')
const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
try {
  const initial = engine.open(baseline)
  const next = await engine.edit(initial, [
    { kind: 'set-field', target: 'node', id: ticket.id, fields: { label: ticket.to, icon: uri } },
  ])
  const files = { 'baseline.isotopo.json': baseline, 'edited.isotopo.json': next.source }
  for (const projection of ['top', 'iso']) {
    const before = await engine.render(initial, { projection })
    const after = await engine.render(next, { projection })
    assert.deepEqual(after.connections, before.connections)
    assert.equal(after.issues?.length ?? 0, 0)
    assert.ok(
      before.svg.includes(ticket.from) && after.svg.includes(ticket.to) && after.svg.includes(uri),
      'Check the new node label and embedded icon.',
    )
    files[projection + '.svg'] = after.svg
  }
  if (command === 'make') await mkdir(out)
  for (const [path, text] of Object.entries(files)) {
    if (command === 'make') await writeFile(join(out, path), text, { flag: 'wx' })
    else if ((await readFile(join(out, path), 'utf8')) !== text)
      throw Error('Unexpected change in ' + path)
  }
  console.log(name, ticket.id, ticket.from, '→', ticket.to, sha256, command, 'OK')
} finally {
  engine.dispose()
}
