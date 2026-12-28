import test from 'node:test'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { resolve } from 'node:path'
import { open } from '../sdk/index.js'
import { createSession } from '../sdk/session.js'
import { createNativeEngine } from '../sdk/node.js'

const sample = open(
  await readFile(
    new URL('../../docs/assets/office-network/office-network.isotopo.json', import.meta.url),
    'utf8',
  ),
)
const rename = (label) => [{ kind: 'set-field', target: 'node', id: 'build', fields: { label } }]

test('only one editor can commit the same revision, losing draft survives', async (t) => {
  const engine = await createNativeEngine({
    binary: resolve(process.env.ISOTOPO_BINARY ?? './isotopo'),
  })
  const events = [],
    writes = []
  let doc = sample.source,
    rev = 1
  const config = {
    engine,
    documentId: 'office',
    document: sample,
    version: '1',
    async commit({ expectedVersion, expectedSource, source }) {
      if (expectedVersion !== String(rev) || expectedSource !== doc) return null
      writes.push((doc = source))
      return String(++rev)
    },
  }
  const first = createSession(config)
  const second = createSession({ ...config, notify: (event) => events.push(event) })
  t.after(() => {
    first.dispose()
    second.dispose()
    engine.dispose()
  })
  await Promise.all([first.edit(rename('Runner')), second.edit(rename('Build farm'))])
  second.select('build')
  second.select('build')
  await first.save()
  assert.equal((await first.save()).dirty, false)
  assert.equal(writes.length, 1)
  await assert.rejects(second.save(), { code: 'conflict' })
  assert.match(second.snapshot().document.source, /Build farm/)
  assert.match(doc, /Runner/)
  assert.throws(() => second.reload(open(doc), '2'), { code: 'conflict' })
  assert.equal(second.undo().document.source, sample.source)
  assert.equal(second.undo().revision, 2)
  const next = second.redo()
  assert.equal(next.dirty, true)
  assert.equal(next.revision, 3)
  assert.deepEqual(
    events.map((e) => e.type),
    ['ready', 'change', 'selectionChange', 'saveRequest', 'conflict', 'change', 'change'],
  )
  assert.equal(events[3].requestId, events[4].requestId)
  second.reload(open(doc), '2', { discard: true })
  assert.equal(second.snapshot().dirty, false)
  assert.equal(second.undo().document.source, doc)
  assert.equal(second.snapshot().selected, '')
  assert.equal(writes.length, 1)
})

test('ten requests finish in reverse, a failed host save never replays automatically', async () => {
  const jobs = [],
    events = []
  let calls = 0
  const engine = {
    edit: (_doc, ops) =>
      new Promise((resolve) =>
        jobs.push(() => resolve(open(sample.source.replace('Build 02', ops[0])))),
      ),
  }
  const session = createSession({
    engine,
    documentId: 'office',
    version: '1',
    document: sample,
    notify: (e) => events.push(e.type),
    commit: async () => {
      calls++
      throw Error('Disk full')
    },
  })
  const pending = Array.from({ length: 10 }, (_, i) =>
    session.edit(['Job ' + i]).catch((e) => e.code),
  )
  await assert.rejects(session.save(), { code: 'conflict' })
  for (const resolve of jobs.reverse()) resolve()
  const results = await Promise.all(pending)
  assert.deepEqual(results.slice(0, 9), Array(9).fill('cancelled'))
  assert.equal(results[9].revision, 1)
  await assert.rejects(session.edit(['discard'], { expectedRevision: 0 }), { code: 'conflict' })
  await assert.rejects(session.save(), /Disk full/)
  assert.match(session.snapshot().document.source, /Job 9/)
  assert.equal(session.snapshot().dirty, true)
  assert.equal(session.snapshot().saving, false)
  assert.equal(calls, 1)
  session.dispose()
  session.dispose()
  assert.deepEqual(events, ['ready', 'change', 'saveRequest', 'diagnostics', 'dispose'])
})
