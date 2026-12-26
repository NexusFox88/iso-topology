import test from 'node:test'
import assert from 'node:assert/strict'
import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { tmpdir } from 'node:os'
import { createNativeEngine } from '../sdk/node.js'
import { brand, brands } from '../design/brands.js'
import { materials, paint } from '../design/materials.js'
import { digest } from '../extensions/catalog.js'

const office = await readFile(
  new URL('../../docs/assets/office-network/office-network.isotopo.json', import.meta.url),
  'utf8',
)
const open = async (t) => {
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  t.after(() => engine.dispose())
  return engine
}
test('Provider projects contain no bundled vendor art and retain their own graph', async (t) => {
  const engine = await open(t)
  for (const name of Object.keys(brands)) {
    const { project, record } = await brand(name, '.')
    assert.equal(digest(project), record.projectSha256)
    assert.doesNotMatch(project, /serviceAssets|data:image|cloud:\/\/|iso:\/\/si\//)
    assert.ok(record.icons.length > 0 && record.icons.every((x) => x.mode === 'substitute'))
    const initial = await readFile(
      new URL('../../docs/assets/plates/' + record.example + '.isotopo.json', import.meta.url),
      'utf8',
    )
    const baseline = await engine.render(engine.open(initial))
    const iso = await engine.render(engine.open(project))
    const plan = await engine.render(engine.open(project), { projection: 'top' })
    for (const candidate of [iso, plan]) {
      assert.deepEqual(candidate.connections, baseline.connections)
      assert.deepEqual(candidate.labels, baseline.labels)
      assert.deepEqual(candidate.issues ?? [], [])
    }
  }
})
test('A logo needs an explicit local grant and a matching hash, face projection is separate', async (t) => {
  const engine = await open(t)
  const root = await mkdtemp(join(tmpdir(), 'local-brand-'))
  t.after(() => rm(root, { force: true, recursive: true }))
  const svg =
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><path fill="#f60" d="M16 2L30 29H2Z"/></svg>'
  await writeFile(join(root, 'hub.svg'), svg)
  const icon = {
    path: 'hub.svg',
    sha256: digest(svg),
    source: 'sample',
    license: 'local use',
    use: 'local',
  }
  const render = (attrs) =>
    brand('aws', root, { icons: { hub: { ...icon, ...attrs } }, aliases: { alb: 'hub' } })
  for (const patch of [{ license: '' }, { source: '' }, { sha256: '' }, { use: 'unknown' }]) {
    assert.ok(!(await render(patch)).project.includes('data:image'))
  }
  await assert.rejects(render({ sha256: '1'.repeat(64) }), { code: 'conflict' })
  for (const project of [false, true]) {
    const pack = await render({ project })
    const { svg: output } = await engine.render(engine.open(pack.project))
    assert.ok(output.includes(Buffer.from(svg).toString('base64')))
    if (project)
      assert.match(output, /<g data-face="top-content" transform="matrix\([^)]+\)"><image href=/)
    else assert.match(output, /<image data-service-icon="upright"/)
    const flat = await engine.render(engine.open(pack.project), { projection: 'top' })
    assert.match(flat.svg, /<image data-service-icon="plan"/)
    assert.doesNotMatch(flat.svg, /data-face="top-content"/)
  }
})
test('Each drawing material keeps all nine cables and the authored positions in both views', async (t) => {
  const engine = await open(t)
  const baseline = await engine.render(engine.open(office))
  const unique = new Set()
  for (const name of materials) {
    const project = await paint(office, name)
    assert.deepEqual(JSON.parse(project).layout_state, JSON.parse(office).layout_state)
    for (const projection of ['top', 'iso']) {
      const view = await engine.render(engine.open(project), { projection })
      assert.deepEqual(view.connections, baseline.connections)
      assert.deepEqual(view.labels, baseline.labels)
      assert.deepEqual(view.issues ?? [], [])
      unique.add(digest(view.svg))
    }
  }
  assert.equal(unique.size, 10)
})
