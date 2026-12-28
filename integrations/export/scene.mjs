import { readFile, writeFile } from 'node:fs/promises'
import { parse } from 'yaml'
import { createNativeEngine } from '../sdk/node.js'
import { gltf } from './scene.js'

const [path, output] = process.argv.slice(2)
if (!path || !output) throw Error('Supply an office project and an unused .gltf path.')
const source = await readFile(path, 'utf8')
const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
try {
  const view = await engine.render(engine.open(source))
  const parts = parse(JSON.parse(source).source).nodes?.scene?.parts
  if (!Array.isArray(parts)) throw Error('Expected one office composite.')
  const model = gltf(view, parts)
  await writeFile(output, JSON.stringify(model, null, 2), { flag: 'wx' })
  console.log(model.extras)
} finally {
  engine.dispose()
}
