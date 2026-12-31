import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { analyze } from './formats.mjs'
const file = (x) => readFileSync(new URL('examples/' + x, import.meta.url), 'utf8')
const example = (x) => JSON.parse(file(x + '.json'))
test('unknown endpoints never imply delivery', () => {
  const flows = file('flows.jsonl')
    .trim()
    .split('\n')
    .map((line) => JSON.parse(line))
  const result = analyze('hubble', { namespace: 'shop', flows })
  assert.deepEqual(
    result.events.map((e) => e.ref),
    ['line 2', 'line 1', 'line 3', 'line 4'],
  )
  assert.equal(result.events[1].to, 'FROM_ENDPOINT')
  assert.deepEqual(
    result.events.slice(2).map((e) => e.from),
    [null, null],
  )
  assert.throws(() => analyze('hubble', { namespace: 'stock2', flows }))
})
test('observation identities are scoped to traces. No ordered-sibling edges', () => {
  const input = example('observations')
  input.observations[1].input = 'do not publish'
  const output = analyze('langfuse', input)
  assert.equal(output.events.length, 4)
  assert.equal(output.events.filter((e) => e.parent).length, 2)
  assert.equal(output.events[3].from, null)
  assert.doesNotMatch(JSON.stringify(output), /do not publish/)
  input.observations[0].parentObservationId = '2'
  assert.ok(analyze('langfuse', input).events.every((e) => !e.parent))
})
test('a join must refer to the successful attempt, never an adjacent task', () => {
  for (const name of ['normal', 'retry']) {
    const input = example(name),
      out = analyze('langgraph', input)
    assert.equal(out.events.length, name === 'normal' ? 8 : 9)
    assert.deepEqual(out.warnings, [])
    const join = input.tasks.find((e) => e.node === 'settle')
    assert.equal(join.parents.length, 2)
    assert.equal(out.definitions.length, 4)
    assert.ok(
      out.events.filter((e) => ['terms', 'stock'].includes(e.to)).every((e) => e.from === 'quote'),
    )
    if (name === 'retry') {
      join.parents[0].attempt = 1
      assert.equal(analyze('langgraph', input).events.find((e) => e.to === 'settle').from, null)
    }
    delete join.parents
    assert.equal(analyze('langgraph', input).events.find((e) => e.to === 'settle').from, null)
  }
})
test('two toolsets with search require source identity', () => {
  const data = example('tools'),
    out = analyze('adk', data)
  assert.deepEqual(
    out.events.map((e) => e.status),
    ['ok', 'failed', 'ok'],
  )
  assert.equal(out.inactive.length, 1)
  assert.notEqual(out.events[0].to, out.events[1].to)
  delete data.calls[0].server
  assert.equal(analyze('adk', data).events[0].problem, 'Ambiguous tool')
})
test('external batches need the same window, unit and a denominator', () => {
  const data = example('payment'),
    out = analyze('signoz', data)
  assert.equal(out.events.length, 4)
  assert.match(out.events[0].status, /1%$/)
  assert.equal(out.events.filter((e) => e.from).length, 2)
  data.batches[0].start = '2026-06-14T10:00:01Z'
  assert.ok(analyze('signoz', data).events.every((e) => e.status === 'Rate unavailable'))
  data.batches[0].alias = 'https://private.invalid'
  assert.throws(() => analyze('signoz', data))
})
