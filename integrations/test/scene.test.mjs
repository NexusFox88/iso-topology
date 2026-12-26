import test from 'node:test'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { parse } from 'yaml'
import { createNativeEngine } from '../sdk/node.js'
import { gltf } from '../export/scene.js'
test('Reproject the office scene through its glTF camera to the authored cable routes', async (t) => {
  const raw = await readFile(
    new URL('../../docs/assets/office-network/office-network.isotopo.json', import.meta.url),
    'utf8',
  )
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  t.after(() => engine.dispose())
  const view = await engine.render(engine.open(raw))
  const parts = parse(JSON.parse(raw).source).nodes.scene.parts
  const scene = gltf(view, parts)
  assert.equal(scene.nodes.filter((n) => n.extras?.device).length, 9)
  assert.equal(scene.nodes.filter((n) => n.extras?.from).length, 9)
  const cam = scene.nodes.find((n) => n.camera === 0).matrix
  const { xmag, ymag } = scene.cameras[0].orthographic
  const [left, top, width, height] = view.svg
    .match(/viewBox="([^"]+)"/)[1]
    .split(' ')
    .map(Number)
  const bytes = Buffer.from(scene.buffers[0].uri.split(',')[1], 'base64')
  for (const obj of scene.nodes.filter((n) => n.extras?.from)) {
    const coords = view.svg
      .match(new RegExp('data-connector="' + obj.extras.index + '"[^>]*data-route="([^"]+)"'))[1]
      .split(' ')
    const position = scene.meshes[obj.mesh].primitives[0].attributes.POSITION
    const a = scene.accessors[position],
      start = scene.bufferViews[a.bufferView].byteOffset
    assert.equal(a.count, coords.length)
    coords.forEach((sample, i) => {
      const [x, y] = sample.split(',').map(Number)
      const dot = (k) =>
        [0, 1, 2].reduce(
          (v, j) => v + cam[k + j] * (bytes.readFloatLE(start + i * 12 + j * 4) - cam[12 + j]),
          0,
        )
      assert.ok(Math.abs(left + (width * (1 + dot(0) / xmag)) / 2 - x) < 0.02)
      assert.ok(Math.abs(top + (height * (1 - dot(4) / ymag)) / 2 - y) < 0.02)
    })
  }
  assert.throws(() => gltf(view, []), /rectangular devices/)
})
