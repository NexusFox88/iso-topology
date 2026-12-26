import test from 'node:test'
import assert from 'node:assert/strict'
import { envelope, nodeLocations } from '../vscode/source.mjs'

test('the project shell survives edits, including exact floating point spellings', () => {
  const sample =
    '{\r\n  "version":1,"source":"# note\\r\\nnodes: {}", "x":1.5000, "custom":{"source":"keep"}\r\n}'
  const edit = envelope(sample)
  assert.equal(edit.replace(edit.source), sample)
  assert.equal(edit.replace(edit.source.replace('note', '备注')), sample.replace('note', '备注'))
  assert.throws(() => envelope('{"version":1,"source":"a","source":"b"}'))
  assert.throws(() => envelope('{"version":2,"source":"test"}'))
})
test('look up by ID in the original UTF-16 document, not by duplicate label', () => {
  const src =
    'nodes:\r\n  scene:\r\n    parts:\r\n      - {label: 服务, id: first}\r\n      - {label: 服务, id: second}\r\n'
  const ids = nodeLocations(src)
  assert.deepEqual(
    ids.map((x) => x.id),
    ['first', 'second'],
  )
  for (const part of ids) assert.equal(src.slice(part.start, part.end), part.id)
})
