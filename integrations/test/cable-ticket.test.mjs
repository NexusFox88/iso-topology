import test from 'node:test'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { inventory, changes } from '../netbox/inventory.js'
import { cableDrawing, verifyMove } from '../netbox/handoff.js'
const sample = async (k) =>
  JSON.parse(await readFile(new URL('../netbox/example/' + k + '.json', import.meta.url)))
const input = await sample('office'),
  ticket = await sample('c17')
input.interfaces.find((i) => i.id === 28).name = 'A08'
input.interfaces.find((i) => i.id === 38).name = 'B08'
input.interfaces.push({ id: 37, name: 'B07', device: { id: 3 } })
const before = inventory(input)
const move = (id) => {
  const d = structuredClone(input)
  d.cables.find((e) => e.id === 17).a_terminations[0].object_id = id
  return inventory(d)
}
test('one physical change must agree with the cable ticket including its opposite port', () => {
  const wrong = move(37),
    after = move(38)
  assert.throws(() => verifyMove(before, wrong, changes(before, wrong), ticket), /endpoint/)
  assert.equal(verifyMove(before, after, changes(before, after), ticket).onSite, 'unverified')
  const drawing = cableDrawing(after)
  assert.match(drawing, /B08 \(#38\)/)
  assert.match(drawing, /source="c17-d3-i38" target="c17-d4-i41"/)
  after.logical.pop()
  assert.throws(() => verifyMove(before, after, changes(before, after), ticket), /VLAN/)
})
test('XML keeps IDs of repeated names, encodes labels and omits broken cable pairs', () => {
  const d = structuredClone(input)
  d.devices[2].name = d.devices[1].name = 'dup <&"'
  d.cables[0].a_terminations = []
  d.cables[1].a_terminations.push(d.cables[1].a_terminations[0])
  const xml = cableDrawing(inventory(d))
  assert.match(xml, /dup &lt;&amp;&quot;/)
  assert.doesNotMatch(xml, /cable-[12]"/)
  assert.match(xml, /c17-d2-i28/)
  assert.match(xml, /c18-d3-i39/)
})
