import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { parse, attach } from './actions.mjs'
import { tofu, plan } from './plan.mjs'
import { compare, mermaid } from './report.mjs'
test('DOT preserves escaped identifiers, direction and module identity', () => {
  const src = readFileSync(new URL('example.dot', import.meta.url), 'utf8')
  const g = tofu(src)
  assert.equal(g.edges.length, 25)
  const m = mermaid(g)
  assert.equal(m.match(/ -->/g).length, g.edges.length)
  assert.ok(g.nodes.some((n) => n.id.includes('"terraform.io/builtin/terraform"')))
  assert.equal(new Set(g.nodes.filter((n) => n.name.endsWith('gateway')).map((n) => n.module)).size, 2)
  assert.throws(() => tofu(src.replace('compound', 'unknown')), /line 2/)
  assert.equal(tofu('digraph {\n"a > b" -> "x [1]"\n}').edges[0].to, 'x [1]')
})
test('omit values, expose coverage gaps and instances', () => {
  const x = plan({
    resource_changes: Array.from({ length: 60 }, (_, i) => ({
      address: 'data.store[' + i + ']',
      change: { actions: ['update'], after: { secret: 'PASSWORD' }, after_sensitive: { secret: true } },
    })),
  })
  assert.equal(x.resources.length, 60)
  assert.ok(x.resources.every((v) => v.sensitive))
  assert.ok(x.warnings.length)
  assert.doesNotMatch(JSON.stringify(x), /PASSWORD/)
})
test('only explicit needs, descending three levels without executing jobs', async () => {
  const read = (k) => parse(fileURLToPath(new URL('examples/' + k, import.meta.url)), 'main.yml')
  const a = await read('base'),
    b = await read('next')
  assert.equal(compare(a, b).delta.length, 1)
  assert.deepEqual(
    b.edges.filter((e) => e.kind === 'needs' && e.from.endsWith('nx-lint-test')).map((e) => e.to),
    ['main.yml/nx-build'],
  )
  assert.equal(b.nodes.find((n) => n.name === 'nx-lint-test').axes[0].size, 2)
  const path = b.nodes.find((n) => n.name === 'execute').id
  assert.match(path, /inner.yml/)
  const jobs = [
    { id: 41, run_id: 8, run_attempt: 1, path, conclusion: 'failure' },
    { id: 42, run_id: 8, run_attempt: 2, path, conclusion: 'skipped' },
  ]
  attach(b, { run: 8, attempt: 2, jobs })
  assert.deepEqual(
    b.execution.states.map((x) => x.conclusion),
    ['skipped'],
  )
  attach(b, { run: 8, attempt: 1, jobs })
  assert.deepEqual(
    b.execution.states.map((x) => x.conclusion),
    ['failure'],
  )
})
