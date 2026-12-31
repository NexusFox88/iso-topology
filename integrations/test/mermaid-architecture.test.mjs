import test from 'node:test'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { parse, project, checkPorts } from '../mermaid/architecture.mjs'
import { render, stable } from '../plates/io.mjs'
const data = (path) => readFile(new URL('../mermaid/' + path, import.meta.url), 'utf8')
const map = JSON.parse(await data('icons.json'))
for (const [name, g, n, e] of [
  ['aws', 2, 4, 3],
  ['azure', 3, 5, 4],
  ['gcp', 2, 6, 5],
]) {
  test(name + ' preserves groups, direction, sides and layout on refresh', async () => {
    const raw = await data('examples/' + name + '.mmd')
    const model = parse(raw)
    assert.deepEqual([model.groups.length, model.services.length, model.edges.length], [g, n, e])
    const { project: p, warnings } = project(model, map)
    assert.deepEqual(warnings, [])
    assert.deepEqual(project(model, map, p).project, p)
    const scene = JSON.parse(p.source).nodes.scene
    for (const s of model.services) {
      const group = s.group ? scene.parts.find((t) => t.id === stable(s.group)) : scene
      assert.ok(group.parts.some((x) => x.id === stable(s.id)))
    }
    const moved = structuredClone(p)
    scene.parts[0].offset.wx += 4
    moved.source = JSON.stringify({ nodes: { scene } })
    const again = project(model, map, moved)
    assert.deepEqual(JSON.parse(again.project.source).nodes.scene, scene)
    if (process.env.ISOTOPO_BINARY) {
      process.env.ISOTOPO = process.env.ISOTOPO_BINARY
      const files = new Map()
      await render(files, name, p)
      for (const view of ['top', 'iso']) {
        const svg = files.get(name + '-' + view + '.svg')
        checkPorts(svg, view, model)
        assert.doesNotMatch(svg, /(?:href|src)="https?:/i)
        const broken = structuredClone(model)
        broken.edges[0].start = broken.edges[0].start === 'B' ? 'T' : 'L'
        assert.throws(() => checkPorts(svg, view, broken), /requested side/)
      }
    }
  })
}
test('unknown syntax or service IDs fail on the source line. Unknown icons retain labels.', () => {
  const raw = 'architecture-beta\nservice A(pack:missing)[Service]\njunction J\nA:R <-- L:J'
  const m = parse(raw)
  assert.equal(m.edges[0].from, 'J')
  assert.equal(project(m, map).warnings.length, 1)
  assert.match(project(m, map).project.source, /Service/)
  assert.throws(() => project(m, { 'pack:missing': 'https://example.com/' }), /Line 2/)
  assert.throws(() => parse(raw + '\nA:R --> L:unknown'), /Line 5/)
  assert.throws(() => parse(raw + '\nclick A'), /Line 5/)
  assert.throws(() => parse(raw + '\nservice A'), /Line 5/)
})
