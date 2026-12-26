// Serve the browser test a reference from the same installed native engine.
import { readFile } from 'node:fs/promises'
import { createHash } from 'node:crypto'
import { createNativeEngine } from '../sdk/node.js'
import { evaluate } from '../action/check.js'
import assert from 'node:assert/strict'
const file = (n) =>
  readFile(
    new URL('../../docs/assets/office-network/' + n + '.isotopo.json', import.meta.url),
    'utf8',
  )
const policy = JSON.parse(await readFile(new URL('c17.policy.json', import.meta.url), 'utf8'))
const original = await file('before')
const approved = await file('office-network')
const moved = JSON.parse(approved)
moved.layout_state.positions.build.x += 40
const cases = {
  original,
  approved,
  nas: await file('wrong'),
  label: approved.replace('C17 · B08', 'C17 · B07'),
  moved: JSON.stringify(moved),
}
const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
const hash = (data) => createHash('sha256').update(data).digest('hex')
try {
  const base = engine.open(original)
  const operations = (await engine.capabilities()).operations
  for (const key of ['review', 'verify', 'animateChanges', 'edit', 'render'])
    assert.ok(operations.includes(key))
  const output = []
  for (const [name, source] of Object.entries(cases)) {
    const doc = engine.open(source)
    const rename = {
      kind: 'set-field',
      target: 'node',
      id: 'build',
      fields: { label: 'Runner 02' },
    }
    const candidate = await engine.edit(doc, [rename])
    await assert.rejects(engine.edit(doc, [rename, { ...rename, id: 'unknown' }]))
    assert.equal(doc.source, source)
    const check = await engine.verify(base, doc, policy.expect)
    const review = await engine.review(base, doc)
    assert.deepEqual(review.connections, check.report.connections)
    const verdict = evaluate(base, doc, check, policy)
    assert.equal(check.status, ['approved', 'label'].includes(name) ? 'pass' : 'violation')
    assert.equal(verdict.endpointStatus, ['original', 'nas'].includes(name) ? 'violation' : 'pass')
    assert.equal(verdict.status, name === 'approved' ? 'pass' : 'violation')
    const views = []
    for (const projection of ['top', 'iso'])
      views.push(hash((await engine.render(doc, { projection })).svg))
    if (name === 'approved')
      assert.ok((await engine.animateChanges(base, doc)).files['diagram.motion.svg'])
    output.push({
      name,
      source,
      rename,
      expected: { views, edited: hash(candidate.source) },
      endpoint: verdict.endpointStatus,
      verification: check.status,
      policy: verdict.status,
    })
  }
  console.log(JSON.stringify(output))
} finally {
  engine.dispose()
}
