import test from 'node:test'
import assert from 'node:assert/strict'
import { load, snapshot, compare, buildReport, namesFor, affected } from '../n8n/check.mjs'
import { stable } from '../plates/io.mjs'
import { join } from 'node:path'
const fixture = (side) => load(join(import.meta.dirname, '../n8n/examples', side), 'local')
const base = await fixture('before'),
  next = await fixture('after')
const id = (x) => stable('local', x)
const call = (value, i = 0) => ({
  id: 'exec' + i,
  type: 'n8n-nodes-base.executeWorkflow',
  parameters: { workflowId: value, auth: 'PRIVATE_TOKEN' },
})
const wf = (k, ...nodes) => ({
  item: { id: k, name: 'PRIVATE_TOKEN', nodes, credentials: 'PRIVATE_TOKEN' },
  ref: k,
})
const snaps = (...rows) => snapshot('local', rows)
test('sub-workflow removal retains direct and transitive impact without certifying deletion', () => {
  const result = compare(base, next, 'local', 'C')
  assert.deepEqual(result.before.direct, [id('B'), id('D')])
  assert.deepEqual(result.after.indirect, [id('A')])
  assert.equal(result.after.unknown.length, 2)
  assert.equal(result.after.target, 'absent from export')
  assert.throws(() => namesFor(result, 'local', { B: 'Book', A: 'book' }), /Ambiguous/)
  assert.throws(() => compare(base, next, 'other', 'C'), /instance/)
})
test('cycle detection distinguishes shared descendants and ignores disabled calls', () => {
  const x = snaps(
    wf('A', call('B'), call('C', 1)),
    wf('B', call('C')),
    wf('C', call('B')),
    wf('D', { ...call('C'), disabled: true }),
  )
  const graph = affected(x.calls, id('C'))
  assert.equal(graph.paths.filter((e) => e.cycle).length, 2)
  assert.deepEqual(graph.direct, [id('A'), id('B')])
  assert.equal(graph.indirect.length, 0)
})
test('dynamic values, placeholders, mixed revisions and partial exports are reported without data values', () => {
  const source = wf(
    'A',
    call('={{PRIVATE_TOKEN}}'),
    call({ value: 'PLACEHOLDER_CHILD_ID' }, 1),
    call({ value: 'B', versionId: 'one' }, 2),
  )
  const x = snaps({ ...source, incomplete: true }, wf('B'))
  const d = compare(x, x, 'local', 'B')
  assert.equal(x.calls.length, 1)
  assert.equal(x.unknown.length, 4)
  assert.doesNotMatch(
    JSON.stringify([d, buildReport(d)]),
    /PRIVATE_TOKEN|PLACEHOLDER_CHILD|safe to delete/,
  )
  assert.throws(() => snaps(source, source), /Duplicate/)
})
