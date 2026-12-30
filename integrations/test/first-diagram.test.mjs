import test from 'node:test'
import assert from 'node:assert/strict'
import { createNativeEngine } from '../sdk/node.js'
import { Practice, templates, firstNode, applyTools, projectFilename } from '../vscode/projects.mjs'
import { brandStyle, darkPaper } from '../vscode/brand.mjs'
import { readFile } from 'node:fs/promises'
import { reviewSummary } from '../vscode/review.mjs'
import { compareViews } from '../sdk/changes.js'

test('the first node is data, and trial history can branch without mutating the sample', () => {
  assert.throws(() => firstNode('  '))
  const base = firstNode('API: "Orders"')
  const trial = new Practice(base, '/tmp')
  assert.equal(trial.step(-1), false)
  trial.update('draft')
  assert.ok(trial.isDirty)
  assert.ok(trial.step(-1))
  assert.equal(trial.isDirty, false)
  trial.update('other')
  assert.equal(trial.step(1), false)
  const recovered = new Practice(base, '/tmp', trial.getText())
  assert.equal(recovered.getText(), 'other')
  assert.ok(recovered.step(-1))
  assert.equal(recovered.getText(), base.raw)
})

test('every starter renders, accepts a new service and keeps existing connections', async (t) => {
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  t.after(() => engine.dispose())
  for (const sample of [firstNode('API: "Orders"'), ...templates]) {
    const project = engine.open(sample.raw)
    const r = await engine.render(project)
    if (sample.id === 'diagram') {
      assert.equal(r.labels.start, 'API: "Orders"')
      await assert.rejects(
        applyTools(engine, project, [{ kind: 'delete', target: 'node', id: 'start' }], {}),
        /Keep one/,
      )
    }
    for (const kind of ['add', 'duplicate']) {
      const op = { kind, target: 'node', id: r.nodes[0] }
      const next = await applyTools(engine, project, [op], {})
      const after = await engine.render(next)
      assert.deepEqual(after.connections, r.connections)
      assert.equal(after.nodes.length, r.nodes.length + 1)
      assert.ok(!after.issues?.some((x) => x.message.includes('overlaps sibling')), sample.title)
    }
    assert.equal(project.source, sample.raw)
  }
})

test('review distinguishes rename from rewiring and never pairs ambiguous parallel links', () => {
  const link = (label, to) => ({ label, from: 'a', to, fromRef: 'a', toRef: to })
  const before = {
    nodes: ['a'],
    model: [{ id: 'a' }],
    labels: { a: 'Old' },
    connections: [link('Line', 'b')],
  }
  const after = { ...before, labels: { a: 'New' } }
  assert.deepEqual(reviewSummary(before, after, compareViews(before, after)), {
    headline: 'Renamed Old → New',
    wiring: '1 connection unchanged',
  })
  const swapped = { ...before, connections: [link('Line', 'c')] }
  assert.match(reviewSummary(before, swapped, compareViews(before, swapped)).headline, /Line moved/)
  const office = { ...before, connections: [link('C17 · A08', 'one')] }
  const candidate = { ...before, connections: [link('C17 · B08', 'two')] }
  assert.equal(
    reviewSummary(office, candidate, compareViews(office, candidate)).headline,
    'C17 moved from one to two',
  )
  office.connections[0].fromRef = 'a.front'
  candidate.connections[0].fromRef = 'a.back'
  assert.deepEqual(reviewSummary(office, candidate, compareViews(office, candidate)), {
    headline: 'C17 moved from one to two',
    wiring: '1 connection changed · 0 unchanged',
  })
  candidate.connections[0].from = 'other'
  candidate.connections[0].fromRef = 'other.back'
  assert.equal(
    reviewSummary(office, candidate, compareViews(office, candidate)).headline,
    '2 changes to review',
  )
  before.connections.push(link('Line', 'c'))
  swapped.connections.push(link('Line', 'd'))
  assert.equal(
    reviewSummary(before, swapped, compareViews(before, swapped)).headline,
    '2 changes to review',
  )
})

test('Save as accepts a plain name or a native JSON filter suffix without doubling it', () => {
  for (const file of ['orders', 'orders.json', 'orders.isotopo', 'orders.isotopo.json'])
    assert.equal(projectFilename('/work/' + file), '/work/orders.isotopo.json')
  assert.equal(projectFilename('my.api'), 'my.api.isotopo.json')
})

test('desktop actions use the homepage colors and new nodes and wires follow the paper', async (t) => {
  const css = await readFile(new URL('../../docs/style.css', import.meta.url), 'utf8')
  for (const color of ['#006857', '#81e1ce']) {
    assert.ok(css.includes('--iso-brand:' + color))
    assert.ok(brandStyle.includes('--iso-brand:' + color))
  }
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  t.after(() => engine.dispose())
  for (const [template, dark] of [
    [firstNode('API'), false],
    [templates.find((t) => t.id === 'data-pipeline'), true],
  ]) {
    const project = engine.open(template.raw)
    const before = await engine.render(project)
    assert.equal(darkPaper(before.svg), dark)
    const from = before.nodes.at(-1)
    const next = await applyTools(engine, project, [{ kind: 'add', target: 'node', id: from }], {})
    const color = dark ? '#81E1CE' : '#006857'
    assert.ok(next.source.includes(color))
    const to = (await engine.render(next)).nodes.find((id) => !before.nodes.includes(id))
    const connected = await applyTools(
      engine,
      next,
      [{ kind: 'add-edge', fields: { from, to } }],
      {},
    )
    const output = await engine.render(connected)
    assert.deepEqual(output.connections.slice(0, -1), before.connections ?? [])
    assert.equal(output.connections.at(-1).to, to)
    assert.ok(connected.source.split(color).length > next.source.split(color).length)
  }
})

test('the VS Code and Cursor exercise downloads keep the documented topology in both views', async (t) => {
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  t.after(() => engine.dispose())
  const download = async (path) => engine.open(
    await readFile(new URL('../../docs/assets/' + path + '.isotopo.json', import.meta.url), 'utf8'),
  )
  const first = await download('editor/orders-cache')
  const original = await download('plates/data-pipeline')
  const proposal = await download('editor/alerts')
  const endpoints = (view) =>
    view.connections.map(({ fromRef, toRef }) => fromRef + ' -> ' + toRef).sort()
  for (const projection of ['top', 'iso']) {
    const api = await engine.render(first, { projection })
    assert.deepEqual(api.labels, { start: 'Orders API', node: 'Cache' })
    assert.deepEqual(endpoints(api), ['start -> node'])
    const before = await engine.render(original, { projection })
    const after = await engine.render(proposal, { projection })
    assert.equal(before.connections.length, 6)
    assert.equal(before.labels.features, 'Risk features')
    assert.deepEqual(after.labels, { ...before.labels, node: 'Alerts' })
    assert.deepEqual(endpoints(after), [...endpoints(before), 'features -> node'].sort())
  }
})
