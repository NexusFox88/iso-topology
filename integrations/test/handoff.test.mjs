import test from 'node:test'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { createNativeEngine } from '../sdk/node.js'
import { bundle, canReplace, hash } from '../export/bundle.js'
import { extract, excalidraw, drawio } from '../export/shapes.js'

test('A handoff ties both projections and all editable edges to the same revision', async (t) => {
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  t.after(() => engine.dispose())
  const read = (name) =>
    readFile(
      new URL('../../docs/assets/office-network/' + name + '.isotopo.json', import.meta.url),
      'utf8',
    )
  const source = await read('office-network'),
    base = await read('before')
  const files = await bundle(engine, source, base)
  const report = JSON.parse(files['handoff.json'])
  assert.deepEqual(report.warnings, [])
  const wiring = files['plan.drawio']
  assert.ok(
    wiring.includes(`<object id="0" label="" isoSource="project.isotopo.json" isoSha256="${hash(source)}">`),
  )
  assert.match(wiring, /value="Firewall"[^>]+fontSize=45;fontStyle=1;/)
  assert.match(
    wiring,
    /value="C17 · B08"[^>]+fontSize=40;fontStyle=1;fontColor=#FFFFFF;labelBackgroundColor=#A7320C;/,
  )
  assert.equal(report.formats.drawio.reverseSync, false)
  assert.equal(report.formats.drawio.projection, 'plan only')
  assert.match(files['index.html'], /stay in separate copies/)

  assert.equal(report.objects.length, 18)
  assert.equal(report.sourceHash, hash(source))
  assert.equal(files['project.isotopo.json'], source)
  assert.equal(files['baseline.isotopo.json'], base)
  assert.ok(files['diagram.motion.svg'] && files['player.html'])
  for (const frame of JSON.parse(files['layers.json']).frames) {
    const svg = files[frame.file]
    assert.ok(canReplace(frame, source, svg))
    for (const bad of [null, base, source + ' ']) assert.ok(!canReplace(frame, bad, svg))
    assert.ok(!canReplace(frame, source, svg + ' '))
    assert.ok(!canReplace(null, source, svg))
  }
  const { elements } = JSON.parse(files['plan.excalidraw'])
  assert.equal(elements.find((el) => el.text === 'Firewall').fontSize, 45)
  const cable = elements.find((el) => el.text === 'C17 · B08')
  assert.equal(cable.fontSize, 40)
  assert.equal(cable.strokeColor, '#A7320C')
  const items = new Map(elements.map((el) => [el.id, el]))
  assert.equal(items.size, elements.length)
  assert.equal(elements.filter((el) => el.type === 'arrow').length, 9)
  for (const el of elements) {
    assert.ok(Number.isFinite(el.x + el.y + el.width + el.height))
    if (el.type === 'text')
      assert.ok(items.get(el.containerId).boundElements.some((b) => b.id === el.id))
    else assert.ok(files['plan.drawio'].includes('id="' + el.id + '"'))
    if (el.type === 'arrow')
      for (const binding of [el.startBinding, el.endBinding]) {
        assert.ok(items.get(binding.elementId).boundElements.some((b) => b.id === el.id))
      }
  }
  const fresh = await bundle(engine, source)
  assert.equal(fresh['plan.excalidraw'], files['plan.excalidraw'])
  assert.equal(fresh['plan.drawio'], files['plan.drawio'])
  assert.ok(!fresh['player.html'])
})
test('Nested groups and Chinese labels survive without interpreting markup', () => {
  const view = {
    svg: '<svg></svg>',
    labels: { a: '网关 "<&>"' },
    model: ['a', 'b'].map((id) => ({ id, parentId: 'rack', x: 1, y: 1, w: 180, d: 90 })),
  }
  const shapes = extract(view)
  assert.equal(shapes.warnings.length, 2)
  assert.ok(drawio(shapes, '').includes('网关 &quot;&lt;&amp;&gt;&quot;'))
  const { elements } = excalidraw(shapes, '')
  assert.equal(elements[1].text, view.labels.a)
  assert.equal(elements[1].groupIds.length, 1)
  assert.ok(elements.every((o) => o.groupIds[0] === elements[0].groupIds[0]))
})

test('Excalidraw arrow text stays readable when the original badge is removed', () => {
  const base = {
    labels: { a: '存储', b: '备份' },
    model: ['a', 'b'].map((id, i) => ({ id, x: i * 400, y: 0, w: 180, d: 90 })),
    connections: [{ index: 0, from: 'a', to: 'b', label: '副本' }],
  }
  for (const [ink, expected] of [['#042046', '#042046'], ['#eeeeee', '#152B42']]) {
    const svg = `<svg><path data-connector="0" d="M180 45 L400 45" stroke="#fafafa"/><g data-connector-label="0"><rect fill="#ffffff"/><text fill="${ink}" font-size="32">副本</text></g></svg>`
    const { elements } = excalidraw(extract({ ...base, svg }), '')
    const label = elements.find((e) => e.text === '副本')
    assert.equal(label.strokeColor, expected)
    assert.equal(label.fontSize, 32)
  }
})
