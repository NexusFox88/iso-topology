import test from 'node:test'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { parse } from 'yaml'
import { readRackula, crossCheck, equipment } from '../rackula/rack.mjs'
import { annotate } from '../rackula/sheet.mjs'
import { render } from '../plates/io.mjs'
const sample = await readFile(
  new URL('../rackula/examples/campus.rackula.yaml', import.meta.url),
  'utf8',
)
const data = readRackula(sample)
const [a, b] = data.racks
test('six units per U. Numbering changes the printed range without moving equipment', () => {
  assert.equal(a.devices.find((d) => d.name === 'Preview').range, 'U2–3')
  assert.equal(b.devices.find((d) => d.name === 'Render farm').range, 'U15–14')
  const edit = parse(sample)
  edit.racks[0].devices[3].position = 18
  const moved = readRackula(JSON.stringify(edit))
  assert.deepEqual(moved.racks[1], b)
  assert.equal(moved.racks[0].devices.filter((d, i) => d.u !== a.devices[i].u).length, 1)
  assert.deepEqual(moved.links, data.links)
})
test('opposite half-depth mounting allowed. Collisions, unknown ports and rotations are explicit', () => {
  for (const change of [{ face: 'rear' }, { face: 'side' }, { rotation: 90 }, { position: 5 }]) {
    const d = parse(sample)
    Object.assign(d.racks[0].devices[0], change)
    assert.throws(() => readRackula(JSON.stringify(d)))
  }
  assert.throws(() => readRackula(sample.replace('b_port_id: jobsIn', 'b_port_id: missing')), /port/)
  assert.equal(crossCheck(data, { devices: {}, ports: {} }, { physical: [] })[0].status, 'unmapped')
})
test('shelf order and near faces follow the selected view', async () => {
  for (const view of ['front', 'rear']) {
    const p = equipment(a, view)
    const ids = JSON.parse(p.source).nodes.scene.parts.map((p) => p.id)
    assert.equal(ids.at(-1), a.devices.find((d) => d.face === view).part)
    if (process.env.ISOTOPO_BINARY) {
      process.env.ISOTOPO = process.env.ISOTOPO_BINARY
      const files = new Map()
      await render(files, 'test', p, ['iso'])
      const svg = annotate(files.get('test-iso.svg'), a, view)
      assert.match(svg, view === 'front' ? /Stage patch/ : /Stage feed/)
      assert.doesNotMatch(svg, view === 'rear' ? /Stage patch/ : /Stage feed/)
      assert.equal([...svg.matchAll(/data-item=/g)].length, 3)
    }
  }
})
