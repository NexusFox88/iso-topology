import test from 'node:test'
import assert from 'node:assert/strict'
import {
  cpSync,
  lstatSync,
  mkdtempSync,
  readlinkSync,
  unlinkSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from 'node:fs'
import { join } from 'node:path'
import { tmpdir } from 'node:os'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { WebsiteMap } from '../sdk/website-react.js'
import { compileWebsite, renderWebsite } from '../sdk/website.js'
import { resolveBrand, brandStyle } from '../sdk/website-brand.js'
import {
  graphFromOutline,
  tracePath,
  capabilityGraph,
  hubPorts,
} from '../sdk/website-topology.js'
import { layoutTopology, project } from '../sdk/website-layout.js'
import { renderTopology } from '../sdk/website-projection.js'
import { buildSite, verifySite } from '../sdk/website-build.js'

const outline = {
  version: 1,
  model_sha256: 'source',
  nodes: [
    { id: 'in', name: 'Consumers' },
    { id: 'web', parent: 'in', name: 'Web' },
    { id: 'api', name: 'API' },
    { id: 'out', name: 'Features' },
    { id: 'get', parent: 'out', name: '<Read> & review' },
    { id: 'end', name: 'Data' },
    { id: 'disk', parent: 'end', name: 'Table' },
  ],
  edges: [
    { index: 0, from: 'in', to: 'api' },
    { index: 1, from: 'api', to: 'out' },
    { index: 2, from: 'out', to: 'end' },
  ],
}
const spec = {
  version: 1,
  hub: { id: 'api', endpoint: '/api' },
  items: [{ id: 'get', href: '/docs?q=a#x', operation: 'read' }],
  clients: [{ id: 'web' }],
}
const stages = ['in', 'api', 'out', 'end'].map((id, i) => ({
  id,
  slot: [
    [0, 1],
    [0, 0],
    [1, 0],
    [1, 1],
  ][i],
}))
const map = compileWebsite(outline, spec),
  graph = graphFromOutline(outline, map, stages)
const brand = resolveBrand({ version: 1 }, 'dark')
test('explicitly mapped host tokens resolve across nested aliases and local overrides', () => {
  const p = {
    version: 1,
    base: { accent: '#123456', focus: '$accent' },
    modes: { dark: { accent: '#223344' } },
    host: { accent: '--host' },
  }
  const v = { variables: { '--host': '#abcdef' } }
  assert.equal(resolveBrand(p, 'dark', v).tokens.focus, '#abcdef')
  const b = resolveBrand(p, 'dark', {
    ...v,
    scene: { size: 18 },
    node: { accent: '#111111' },
  })
  assert.deepEqual(
    [b.sources.accent, b.sources.size, b.tokens.focus],
    ['node', 'scene', '#111111'],
  )
  assert.equal(brandStyle(b)['--iso-size'], '18px')
  assert.equal(resolveBrand(p, 'dark').tokens.accent, '#223344')
  for (const base of [
    { ink: '$ink' },
    { ink: '$quiet', quiet: '$ink' },
    { unknown: 'no' },
    { font: 'url(https://example.test)' },
    { gap: -1 },
  ])
    assert.throws(() => resolveBrand({ version: 1, base }, 'dark'))
})
test('links remain native and path selection does not imply the current page', () => {
  const plain = renderWebsite(map)
  assert(!plain.includes('data-path='))
  const html = renderToStaticMarkup(
    createElement(WebsiteMap, { map, paths: true, selectedPath: 'get' }),
  )
  assert.match(html, /aria-pressed="true"/)
  assert(!html.includes('aria-current'))
  assert.match(html, /href="\/docs\?q=a#x"/)
  assert.match(html, /<\/a><button/)
  assert.equal((html.match(/data-port=/g) || []).length, 2)
})
test('every navigation rail has a reversible edge and a collapsed mapping', () => {
  const g = capabilityGraph(map)
  g.edges.push({ kind: 'call', from: 'api', to: 'web', id: 'callback' })
  const p = hubPorts(g)
  assert.deepEqual(p.collapsed[1].edges, ['web', 'callback'])
  assert.deepEqual(p.routes[2].points[0], [0, 50])
  assert.notEqual(p.routes[1].points[0][1], p.routes[2].points.at(-1)[1])
  assert.deepEqual(p, hubPorts(g))
  g.edges.push(g.edges[0])
  assert.throws(() => hubPorts(g), /Invalid hub/)
})
test('projections expose the same exact IDs and stop at the evidence boundary', () => {
  const proof = {
    edge: '2',
    model: 'source',
    from: 'get',
    to: 'disk',
    source: 'test',
  }
  const old = JSON.stringify(graph)
  for (const mode of ['iso', 'plan']) {
    const r = renderTopology(graph, {
      mode,
      brand,
      selection: 'get',
      title: '<Title>',
    })
    assert.deepEqual(r.trace.edges, ['0', '1'])
    assert(!r.trace.nodes.includes('disk'))
    assert.deepEqual(r.layout.issues, [])
    assert.match(r.svg, /&lt;Read&gt; &amp; review/)
    assert(!r.svg.includes('<Title>'))
    assert.equal([...r.svg.matchAll(/data-object=/g)].length, 7)
    assert.deepEqual(
      renderTopology(graph, { mode, brand, proof, selection: 'get' }).trace
        .edges,
      ['0', '1', '2'],
    )
  }
  for (const bad of [
    { model: 'old' },
    { source: ' ' },
    { to: 'web' },
    { from: 'web' },
    { edge: '1' },
  ])
    assert(
      !tracePath(graph, 'get', { ...proof, ...bad }).nodes.includes('disk'),
    )
  assert.equal(old, JSON.stringify(graph))
  assert.throws(
    () => graphFromOutline(outline, { ...map, source: 'other' }, stages),
    /Stale/,
  )
  assert.throws(
    () => graphFromOutline(outline, map, stages.slice(0, 3)),
    /Unmapped/,
  )
  assert.throws(
    () => renderTopology(graph, { brand, mode: 'plan', prefix: 'bad"' }),
    /prefix/,
  )
  assert.throws(
    () =>
      renderTopology(graph, {
        brand,
        mode: 'iso',
        icons: { api: { data: '//example.test' } },
      }),
    /Local image/,
  )
})
test('orthogonal detours avoid a middle group without changing port coordinates', () => {
  const g = {
    ...graph,
    groups: graph.groups.slice(0, 3).map((s, i) => ({ ...s, slot: [i, 0] })),
    edges: [{ id: 'over', kind: 'call', from: 'in', to: 'out' }],
  }
  for (const mode of ['iso', 'plan']) {
    const layout = layoutTopology(g, mode)
    assert.deepEqual(layout.issues, [])
    const { points, start, end } = layout.edges[0]
    assert.equal(points.length, 6)
    assert.deepEqual(points[0], start.at)
    assert.deepEqual(points.at(-1), end.at)
    assert.deepEqual(
      start.at,
      mode === 'iso' ? project(...start.world) : start.world,
    )
    for (const p of points)
      for (const i of [0, 1])
        assert(
          p[i] > layout.viewBox[i] &&
            p[i] < layout.viewBox[i] + layout.viewBox[i + 2],
        )
  }
})
test('parallel edges keep separate ports, call arrows and independent selection', () => {
  const g = structuredClone(graph)
  g.edges.push({ ...g.edges[1], id: 'second', kind: 'physical' })
  for (const mode of ['iso', 'plan']) {
    const v = renderTopology(g, { brand, mode, edge: 'second' })
    assert.deepEqual(v.trace.edges, ['second'])
    assert.notDeepEqual(v.layout.edges[1].points, v.layout.edges[3].points)
    assert.deepEqual(v.layout.issues, [])
    assert.match(v.svg, /stroke-dasharray="6 4"/)
    assert.throws(
      () => renderTopology(g, { brand, mode, edge: 'absent' }),
      /Unknown edge/,
    )
  }
  g.edges.push(g.edges[0])
  assert.throws(() => layoutTopology(g), /duplicate/)
})
test('offline snapshots reuse exact scenes, reject unsafe input, and survive interrupted writes', (t) => {
  const root = mkdtempSync(join(tmpdir(), 'website-'))
  t.after(() => rmSync(root, { recursive: true, force: true }))
  const put = (name, data) =>
    writeFileSync(
      join(root, name),
      typeof data === 'string' ? data : JSON.stringify(data),
    )
  put('outline', outline)
  put('bindings', spec)
  put('project', { version: 1, source: 'sample' })
  put('brand', { version: 1 })
  put('svg', '<svg/>')
  put(
    'reading',
    outline.nodes.map((n) => '<li data-node="' + n.id + '"></li>').join(''),
  )
  const s = {
    id: 'demo',
    brand: 'one',
    outline: 'outline',
    bindings: 'bindings',
    project: 'project',
    original: 'svg',
    reading: 'reading',
    stages,
  }
  const cfg = {
    version: 1,
    brands: { one: 'brand' },
    assets: { get: { file: 'missing.svg' } },
    scenes: [s],
  }
  const dest = join(root, 'output'),
    current = join(dest, 'current')
  const build = (options) => {
    put('config', cfg)
    return buildSite(join(root, 'config'), dest, options)
  }
  const initial = build()
  assert.deepEqual(initial.rebuilt, ['demo'])
  assert.deepEqual(initial.scenes.demo.warnings, ['Using text for get'])
  const pointer = lstatSync(current, { bigint: true })
  const repeated = build()
  assert.deepEqual(repeated.rebuilt, [])
  assert.equal(repeated.version, initial.version)
  assert.equal(lstatSync(current, { bigint: true }).ino, pointer.ino)
  s.title = 'changed'
  assert.throws(
    () =>
      build({
        onStage() {
          throw Error('interrupted')
        },
      }),
    /interrupted/,
  )
  cfg.assets.get.file = '../file'
  assert.throws(() => build(), /resource path/)
  cfg.assets.get.file = 'remote'
  put('remote', '<svg><image href="https://example.test/icon.svg"/></svg>')
  assert.throws(() => build(), /self-contained/)
  cfg.scenes.push({ ...s, id: 'Demo' })
  assert.throws(() => build(), /duplicate/)
  const active = () =>
    process.platform === 'win32'
      ? readFileSync(current, 'utf8')
      : readlinkSync(current)
  assert.equal(active(), initial.version)
  assert.deepEqual(verifySite(current).scenes, initial.scenes)
  cfg.scenes.pop()
  cfg.assets.get.file = 'missing.svg'
  const updated = build({ only: 'demo' })
  assert.notEqual(updated.version, initial.version)
  assert.equal(updated.previous, initial.version)
  assert.equal(active(), updated.version)
  assert.deepEqual(verifySite(current).scenes, updated.scenes)
  // Exercise portable file pointers even on hosts with symlink support.
  const portablePointer = join(dest, 'portable-pointer')
  writeFileSync(portablePointer, initial.version)
  assert.deepEqual(verifySite(portablePointer).scenes, initial.scenes)
  writeFileSync(portablePointer, '../' + initial.version)
  assert.throws(() => verifySite(portablePointer), /Invalid current/)
  unlinkSync(current)
  writeFileSync(current, initial.version)
  assert.equal(build().version, updated.version)
  assert.equal(readFileSync(current, 'utf8'), updated.version)
  assert.deepEqual(build().rebuilt, [])
  const copy = join(root, 'portable')
  cpSync(join(dest, initial.version), copy, { recursive: true })
  verifySite(copy)
  put('portable/demo/dark.html', '')
  assert.throws(() => verifySite(copy), /modified/)
})
