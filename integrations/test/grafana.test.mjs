import test from 'node:test'
import assert from 'node:assert/strict'
import { observe } from '../grafana/status.js'
function frame(...rows) {
  return {
    fields: ['node', 'time', 'status'].map((name, i) => ({ name, values: rows.map((r) => r[i]) })),
  }
}
test('Status follows node IDs and expires without writes or inbound refreshes', () => {
  const data = [frame(['b', 80001, 1], ['a', 83000, 0], ['b', 78000, 0], ['typo', 90000, 0])]
  const copy = structuredClone(data)
  const read = (now) => observe(['a', 'b', 'c'], data, now).map((r) => r.state)
  assert.deepEqual(read(100000), ['ok', 'alarm', 'unknown'])
  assert.deepEqual(read(140001), ['ok', 'unknown', 'unknown'])
  assert.deepEqual(read(143000), ['unknown', 'unknown', 'unknown'])
  assert.deepEqual(copy, data)
})
test('Bad values, ambiguous samples, future clocks and duplicate fields never imply health', () => {
  const bad = frame(['d', 1, 0])
  bad.fields.push(bad.fields[2])
  const data = [
    frame(['a', 1, '0'], ['b', 1, 0], ['c', 10, 0], ['e', -1, 0], ['f', 2, null]),
    frame(['b', 1, 1]),
    bad,
  ]
  for (const item of observe(['a', 'b', 'c', 'd', 'e', 'f'], data, 4))
    assert.equal(item.state, 'unknown')
})
