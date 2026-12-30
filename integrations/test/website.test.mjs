import test from 'node:test'
import assert from 'node:assert/strict'
import { createElement as h } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { compileWebsite, renderWebsite } from '../sdk/website.js'
import { WebsiteMap } from '../sdk/website-react.js'
import { inventory, checkFacts } from '../sdk/website-facts.js'
import { checkDisplay } from '../sdk/website-display.js'

const outline = {
  version: 1,
  model_sha256: 'example',
  nodes: [
    { id: 'service', name: 'Gateway' },
    { id: 'apps', name: 'Apps' },
    { id: 'web', name: 'Web', parent: 'apps' },
    { id: 'sessions', name: 'Sessions <input>' },
  ],
  edges: [
    { index: 1, from: 'apps', to: 'service' },
    { index: 2, from: 'apps', to: 'service' },
  ],
}
const spec = {
  version: 1,
  hub: { id: 'service', endpoint: '/mcp' },
  items: [{ id: 'sessions', operation: 'get_session', href: '/app#replay' }],
  clients: [{ id: 'web' }],
  requireEdges: [outline.edges[0]],
}
const map = compileWebsite(outline, spec)
const policy = { asOf: '2026-01-02T00:00Z', maxAgeMs: 3600000 }
const scope = { role: 'operator', deployment: 'dev', endpoint: '/mcp' }
const capture = {
  ...scope,
  at: '2026-01-01T23:59Z',
  complete: true,
  pages: [
    { tools: [{ name: 'get_session', access: 'read' }], nextCursor: 'b' },
    { cursor: 'b', tools: [{ name: 'list_logs', access: 'read' }] },
  ],
}
function fixture() {
  return structuredClone({
    snapshot: { version: 1, captures: [capture] },
    policy,
    map,
    rules: { ...scope, count: 2 },
    routes: { '/app': ['replay'] },
  })
}
test('server and static maps preserve links and labels, parallel edges and parent IDs', () => {
  assert.equal(map.relations.length, 2)
  assert.equal(map.membership[1].parent, 'apps')
  assert.deepEqual(map.outlineOnly, ['apps'])
  for (const markup of [
    renderWebsite(map),
    renderToStaticMarkup(h(WebsiteMap, { map, Link: (p) => h('a', p) })),
  ]) {
    assert.match(markup, /Sessions &lt;input&gt;/)
    assert.equal(markup.match(/href="\/app#replay"/g).length, 1)
    assert.doesNotMatch(markup, /<script|<input>/)
  }
  assert.equal(renderWebsite(map), renderWebsite(compileWebsite(outline, spec)))
})
test('binding failures reject duplicates, forged links and reversed relations', () => {
  for (const href of [
    '//bad',
    'javascript:bad',
    '/\\bad',
    '/\nbad',
    'https://bad',
    '/a/..//bad',
  ])
    assert.throws(() =>
      renderWebsite({ ...map, items: [{ ...map.items[0], href }] }),
    )
  assert.throws(
    () =>
      compileWebsite(
        { ...outline, edges: [{ index: 1, from: 'service', to: 'apps' }] },
        spec,
      ),
    /reversed/,
  )
  assert.throws(
    () => compileWebsite(outline, { ...spec, clients: [{ id: 'missing' }] }),
    /Unknown/,
  )
  assert.throws(
    () => renderWebsite({ ...map, clients: [map.hub] }),
    /duplicate/,
  )
  assert.throws(() => compileWebsite({ ...outline, version: 0 }, spec))
})
test('inventory validates complete pagination, access, scope, time and digest', () => {
  const a = inventory(fixture().snapshot, policy)
  const flip = fixture().snapshot
  flip.captures[0].pages.reverse()
  const b = inventory(flip, policy)
  assert.equal(a.exit, 0)
  assert.equal(a.semantic, b.semantic)
  assert.notEqual(a.source, b.source)
  for (const mutate of [
    (c) => c.pages.pop(),
    (c) => (c.pages[1].nextCursor = 'b'),
    (c) => (c.pages[0].tools[0].access = null),
    (c) => (c.pages[1].tools[0].name = 'get_session'),
    (c) => (c.at = '2000-01-01Z'),
    (c) => (c.complete = false),
    (c) => (c.sha256 = 'stale'),
  ]) {
    const f = fixture()
    mutate(f.snapshot.captures[0])
    assert.equal(checkFacts(f).exit, 2)
  }
})
test('selected tools, registered tools and authorized operations differ', () => {
  const f = fixture()
  const untouched = structuredClone(f)
  assert.equal(checkFacts(f).readCount, 2)
  assert.equal(checkFacts(f).featured, 1)
  assert.deepEqual(f, untouched)
  f.snapshot.captures.push({ ...capture, endpoint: '/mcp/write' })
  assert.equal(checkFacts(f).exit, 0)
  f.snapshot.captures[0].pages[0].tools[0].name = 'get_replay'
  assert.equal(checkFacts(f).issues[0].field, 'operation')
  f.rules.role = 'unobserved'
  assert.equal(checkFacts(f).exit, 2)
})
test('fragment, count and unverified claims are separate findings', () => {
  const f = fixture()
  f.routes['/app'] = []
  f.rules.count = 16
  assert.deepEqual(
    checkFacts(f).issues.map((i) => i.field),
    ['count', 'fragment'],
  )
  f.rules.claims = [{ from: 'sessions', to: 'database' }]
  assert.equal(checkFacts(f).exit, 2)
  f.rules.evidence = [{ ...scope, ...f.rules.claims[0], source: 'manifest' }]
  assert.equal(checkFacts(f).exit, 1)
  f.routes['/app'] = ['replay']
  f.rules.count = 2
  assert.equal(checkFacts(f).exit, 0)
})
test('display checker fails closed and respects configured type size', () => {
  const label = { size: 16, minimum: 15, rect: [0, 0, 26, 18], contrast: 5 }
  const d = {
    version: 1,
    width: 320,
    overflow: 0,
    nodes: [
      {
        id: 'service',
        labels: [label],
        width: 44,
        height: 44,
        focus: true,
        link: true,
      },
    ],
  }
  assert.equal(checkDisplay(d).exit, 0)
  assert.equal(checkDisplay(d, { primary: 17 }).exit, 1)
  assert.equal(checkDisplay({ ...d, required: ['x'] }).exit, 1)
  label.contrast = null
  assert.equal(checkDisplay(d).exit, 2)
})
test('required mappings, direction and identity must survive a build', () => {
  assert.throws(
    () => compileWebsite(outline, { ...spec, requireNodes: ['apps'] }),
    /apps/,
  )
  assert.throws(
    () =>
      compileWebsite(outline, {
        ...spec,
        requireEdges: [{ ...outline.edges[0], arrow: 'triangle' }],
      }),
    /edge/,
  )
  const f = fixture()
  f.rules.required = [
    { id: 'sessions', operation: 'get_session', href: '/app#replay' },
  ]
  f.map.items[0].operation = 'list_logs'
  f.map.items[0].href = '/app'
  assert.deepEqual(
    checkFacts(f).issues.map((i) => i.field),
    ['operation', 'href'],
  )
  f.map.items = []
  assert.equal(checkFacts(f).issues[0].field, 'required')
})
test('read count correction is scoped, guarded and never applied in place', () => {
  const f = fixture()
  f.rules.count = 1
  const before = structuredClone(f)
  assert.deepEqual(checkFacts(f).proposedPatch, [
    { op: 'test', path: '/rules/count', value: 1 },
    { op: 'replace', path: '/rules/count', value: 2 },
  ])
  assert.deepEqual(f, before)
  f.snapshot.captures[0].authorized = false
  assert.equal(checkFacts(f).exit, 2)
  assert.equal(checkFacts(f).proposedPatch, undefined)
})
test('unknown line backgrounds need review and faint connections must fail', () => {
  const d = {
    version: 1,
    width: 980,
    overflow: 0,
    nodes: [
      {
        id: 'a',
        width: 80,
        height: 50,
        port: 0,
        link: false,
        labels: [{ size: 16, minimum: 15, rect: [0, 0, 20, 20], contrast: 6 }],
      },
    ],
  }
  assert.equal(checkDisplay(d).exit, 2)
  d.nodes[0].strokeContrast = 2
  assert.equal(checkDisplay(d).issues[0].field, 'lineContrast')
  d.nodes[0].strokeContrast = 4
  assert.equal(checkDisplay(d).exit, 0)
})
