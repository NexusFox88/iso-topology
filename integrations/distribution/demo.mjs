import { createNativeEngine } from '@nexusfox88/iso-topology-sdk/node'
import { readFile } from 'node:fs/promises'
import assert from 'node:assert/strict'

const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
try {
  const project = engine.open(await readFile('public/office-network.isotopo.json', 'utf8'))
  const { svg, nodes } = await engine.render(project)
  assert.equal(svg, await readFile('public/office-network.svg', 'utf8'))
  console.log(nodes.length + ' nodes. The SVG matches the reference.')
} finally {
  engine.dispose()
}
