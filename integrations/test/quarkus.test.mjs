import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'
import {
  graph,
  arrange,
  project,
  upstream,
} from '../quarkus/deployment/src/main/resources/dev-ui/graph.js'
import { open } from '../sdk/index.js'

const shop = JSON.parse(await readFile(new URL('../quarkus/example/shop.json', import.meta.url)))
const snap = {
  nodes: ['ParcelApi', 'Dispatch', 'Postage', 'Tracking', 'ParcelStore', 'H2'].map((name) => ({
    name,
    id: 'dev.' + name,
    kind: name === 'H2' ? 'database' : 'bean',
    details: ['sensitive-value'],
  })),
  edges: [
    ['ParcelApi', 'Dispatch'],
    ['Dispatch', 'Postage'],
    ['Dispatch', 'Tracking'],
    ['Dispatch', 'ParcelStore'],
    ['ParcelStore', 'H2'],
  ].map(([a, b]) => ({
    source: 'dev.' + a,
    target: 'dev.' + b,
    kind: 'injects',
  })),
}
const lookup = (model, name) => model.nodes.find((n) => n.name === name).id
test('Quarkus traces only incoming dependencies and never exports configuration', async () => {
  const a = await graph(snap)
  const ids = upstream(a, lookup(a, 'H2'))
  assert.deepEqual(
    [...ids.nodes],
    ['H2', 'ParcelStore', 'Dispatch', 'ParcelApi'].map((name) => lookup(a, name)),
  )
  assert.equal(ids.links.size, 3)
  const file = project(a, arrange(a))
  assert.doesNotMatch(file, /sensitive-value|dev\./)
  assert.equal(open(file).format, 'project')
  const b = await graph({ nodes: [...snap.nodes].reverse(), edges: [...snap.edges].reverse() })
  assert.equal(file, project(b, arrange(b)))
})
test('Quarkus retains every existing coordinate and identifier across a new injection', async () => {
  const before = await graph(snap),
    pos = arrange(before)
  const after = await graph({
    nodes: [...snap.nodes, { id: 'check', name: 'CheckDigit', kind: 'bean' }],
    edges: [...snap.edges, { source: 'dev.Tracking', target: 'check', kind: 'injects' }],
  })
  const next = arrange(after, pos)
  for (const node of before.nodes) assert.deepEqual(next[node.id], pos[node.id])
  assert.equal(new Set(Object.values(next).map(String)).size, after.nodes.length)
  for (const edge of before.edges) assert.ok(after.edges.some((e) => edge.id === e.id))
})
test('Quarkus keeps opposite and repeated topics distinct, including in cyclic traces', async () => {
  const model = await graph({ ...shop, edges: [...shop.edges, shop.edges[0]] })
  const { nodes, links } = upstream(model, lookup(model, 'Shop'))
  assert.equal(nodes.size, 2)
  assert.equal(links.size, 3)
  const scene = JSON.parse(JSON.parse(project(model, arrange(model))).source).nodes.scene
  assert.equal(
    new Set(scene.connectors.map((c) => c.from.split('.port-').pop().split('-').pop())).size,
    3,
  )
})
test('Quarkus rejects ambiguous snapshots before rendering', async () => {
  await assert.rejects(graph({ ...snap, nodes: [...snap.nodes, snap.nodes[0]] }), /Duplicate/)
  await assert.rejects(graph({ ...snap, nodes: snap.nodes.slice(1) }), /missing/)
  await assert.rejects(graph({ ...snap, nodes: Array(41).fill(snap.nodes[0]) }), /40/)
  await assert.rejects(
    graph({ nodes: snap.nodes, edges: [{ source: 'dev.H2', target: 'dev.H2' }] }),
    /self/,
  )
})
