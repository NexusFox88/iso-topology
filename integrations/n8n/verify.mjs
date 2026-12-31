import { snapshot } from './check.mjs'
import { json } from '../plates/io.mjs'
import assert from 'node:assert/strict'
const [main, sub, p2, p3] = await Promise.all(process.argv.slice(2).map(json))
if (!p3) throw Error('Pass parent, child and both placeholder JSON files.')
const summarize = (...items) =>
  snapshot(
    'local',
    items.map((item, i) => ({ item, ref: String(i) })),
  )
const x = summarize(main, sub)
assert.equal(x.calls.length, 1)
assert.equal(x.workflows.length, 2)
assert.equal(x.calls[0].state, 'present')
assert.equal(x.calls[0].to, x.workflows[1].id)
const uncertain = summarize(p2, p3)
assert.equal(uncertain.calls.length, 0)
assert.equal(uncertain.unknown.filter((e) => e.reason.includes('Placeholder')).length, 2)
console.log('Two workflows and one literal call. Two unresolved placeholders.')
