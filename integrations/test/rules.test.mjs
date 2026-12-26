import test from 'node:test'
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { readFileSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { evaluate } from '../rules/check.js'

const before = {
  nodes: ['wan', 'proxy', 'db'],
  connections: [
    { from: 'wan', to: 'proxy' },
    { from: 'proxy', to: 'db' },
  ],
}
const direct = { ...before, connections: [...before.connections, { from: 'wan', to: 'db' }] }
const check = (rule, current = before, facts = {}, base) =>
  evaluate({ version: 1, rules: [rule], facts }, current, base).rules[0]
test('Database exposure requires explicit scope and checks for bypasses, even through cycles', () => {
  const rule = {
    id: 'no-public-database',
    databases: ['db'],
    publicSources: ['wan'],
    via: [{ from: 'proxy', to: 'db' }],
  }
  const facts = { db: { exposure: 'private' } }
  assert.equal(check(rule).status, 'unknown')
  assert.equal(check(rule, before, { db: { exposure: 'public' } }).status, 'violation')
  assert.equal(check(rule, before, facts).status, 'pass')
  assert.equal(check(rule, direct, facts).status, 'violation')
  const cycle = { ...before, connections: [...before.connections, { from: 'proxy', to: 'wan' }] }
  assert.equal(check({ ...rule, via: [] }, cycle, facts).status, 'violation')
})
test('Two cables to the same upstream count once. Unknown domains cannot satisfy redundancy.', () => {
  const rule = {
    id: 'require-redundant-uplink',
    devices: ['db'],
    distinct: 'device',
    direction: 'in',
  }
  const repeated = { ...before, connections: [...before.connections, before.connections[1]] }
  assert.equal(check(rule, repeated).status, 'violation')
  assert.equal(check(rule, direct).status, 'pass')
  const domains = { ...rule, distinct: 'domain' }
  assert.equal(check(domains, direct).status, 'unknown')
  assert.equal(
    check(domains, direct, { proxy: { domain: 'a' }, wan: { domain: 'a' } }).status,
    'violation',
  )
  assert.equal(
    check(domains, direct, { proxy: { domain: 'a' }, wan: { domain: 'b' } }).status,
    'pass',
  )
})
test('Only the declared direction is allowed. Expiring waivers are bound to evidence.', () => {
  const policy = {
    version: 1,
    facts: { wan: { zone: 'outside' }, proxy: { zone: 'dmz' }, db: { zone: 'private' } },
    rules: [
      {
        id: 'enforce-network-segmentation',
        allow: [
          { from: 'outside', to: 'dmz' },
          { from: 'dmz', to: 'private' },
        ],
      },
    ],
  }
  const [rule] = policy.rules
  assert.equal(check(rule, before).status, 'unknown')
  assert.equal(check(rule, before, policy.facts).status, 'pass')
  assert.equal(
    check({ ...rule, allow: [{ from: 'private', to: 'dmz' }] }, before, policy.facts).status,
    'violation',
  )
  assert.equal(evaluate(policy, direct).blocked, true)
  const waiver = {
    path: 'connections/2',
    values: ['wan', 'outside', 'db', 'private'],
    expires: '2026-11-02T00:00:00Z',
    reason: 'Temporary maintenance',
  }
  rule.waivers = [waiver]
  const now = Date.parse(waiver.expires)
  assert.equal(evaluate(policy, direct, null, { now: now - 1 }).blocked, false)
  assert.equal(evaluate(policy, direct, null, { now }).blocked, true)
  waiver.values = ['not-the-same-path']
  assert.equal(evaluate(policy, direct, null, { now: now - 1 }).blocked, true)
  waiver.expires = 'invalid'
  assert.equal(check(rule, before, policy.facts).status, 'error')
})
test('Missing evidence and policy errors fail closed. Duplicate edges consume approvals once.', () => {
  const rule = { id: 'no-unapproved-connection', allow: [{ from: 'one', to: 'two' }] }
  assert.equal(check(rule).status, 'unknown')
  assert.ok(check(rule).blocked)
  assert.equal(check({ ...rule, severity: 'warning' }).blocked, false)
  assert.equal(check({ id: 'not-a-rule', severity: 'warning' }).blocked, true)
  assert.equal(check({ id: 'not-a-rule' }).status, 'error')
  const edge = { fromRef: 'one', toRef: 'two' }
  assert.equal(
    check(rule, { nodes: [], connections: [edge, edge] }, {}, { nodes: [], connections: [] })
      .status,
    'violation',
  )
  const preserve = { id: 'preserve-existing-layout', tolerance: 5 }
  const pos = (x) => ({ nodes: ['api'], positions: { api: { x, y: 3 } } })
  assert.equal(check(preserve, pos(5), {}, pos(0)).status, 'pass')
  assert.equal(check(preserve, pos(6), {}, pos(0)).status, 'violation')
  assert.equal(check({ ...preserve, approved: ['api'] }, pos(6), {}, pos(0)).status, 'pass')
  assert.equal(check(preserve, before, {}, before).status, 'unknown')
})

test('CLI: actual C17 reroute passes, NAS or an extra move fails, absent baseline blocks', (t) => {
  const dest = mkdtempSync(join(tmpdir(), 'rack rules '))
  t.after(() => rmSync(dest, { force: true, recursive: true }))
  const local = (path) => fileURLToPath(new URL(path, import.meta.url))
  const fixture = (n) => local('../../docs/assets/office-network/' + n + '.isotopo.json')
  const approved = fixture('office-network')
  const moved = JSON.parse(readFileSync(approved, 'utf8'))
  moved.layout_state.positions.build.x += 40
  const extra = join(dest, 'extra.json')
  writeFileSync(extra, JSON.stringify(moved))
  for (const [candidate, states, base] of [
    [approved, ['pass', 'pass'], true],
    [fixture('wrong'), ['violation', 'pass'], true],
    [extra, ['pass', 'violation'], true],
    [approved, ['unknown', 'unknown'], false],
  ]) {
    const { status, stdout } = spawnSync(
      process.execPath,
      [
        local('../rules/run.js'),
        local('../rules/office.json'),
        candidate,
        ...(base ? [fixture('before')] : []),
      ],
      { encoding: 'utf8' },
    )
    assert.equal(status, states.every((k) => k === 'pass') ? 0 : 1, stdout)
    assert.deepEqual(
      JSON.parse(stdout).rules.map((r) => r.status),
      states,
    )
  }
})
