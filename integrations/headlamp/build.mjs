import { createNativeEngine } from '../sdk/node.js'
import { build } from 'esbuild'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { readFile, mkdir, writeFile } from 'node:fs/promises'
const here = fileURLToPath(new URL('.', import.meta.url))
const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
const snapshots = []
try {
  for (const cluster of ['north', 'south']) {
    const objects = ['Deployment', 'Service'].map((kind, i) => ({
      kind,
      metadata: {
        name: 'checkout',
        namespace: 'shop',
        uid: cluster + '-' + (i ? 'service' : 'deployment'),
      },
    }))
    const [a, b] = objects.map((n) => n.metadata.uid)
    const source = JSON.stringify({
      nodes: {
        scene: {
          shape: 'composite',
          parts: [a, b].map((id, i) => ({
            id,
            label: objects[i].kind,
            shape: 'rectangle',
            offset: { wx: i * 355, wy: 0, wz: 0 },
            geom: { w: 200, d: 115, h: 38 },
            style: {
              palette: { top: i ? '#8CCAF8' : '#71E3C7', left: '#365B77', right: '#233E54' },
              text: { family: 'sans-serif', size: 24, weight: '600', color: '#0F2C42', orient: 'iso' },
            },
          })),
          connectors: [
            { from: b + '.port-left', to: a + '.port-right', label: 'selects', arrow: 'triangle' },
          ],
        },
      },
    })
    const doc = engine.open(source, { format: 'json' })
    const views = {}
    for (const projection of ['iso', 'top']) views[projection] = await engine.render(doc, { projection })
    snapshots.push({ allowed: true, objects, cluster, namespace: 'shop', views })
  }
} finally {
  engine.dispose()
}
const out = process.argv[2]
await mkdir(out)
const module = await build({
  entryPoints: [join(here, 'viewer.mjs')],
  bundle: true,
  format: 'esm',
  write: false,
})
await writeFile(join(out, 'viewer.mjs'), module.outputFiles[0].text)
await writeFile(join(out, 'demo.mjs'), 'export const snapshots=' + JSON.stringify(snapshots))
await writeFile(join(out, 'index.html'), await readFile(join(here, 'index.html')))
