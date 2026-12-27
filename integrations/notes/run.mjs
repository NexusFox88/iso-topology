import { createNativeEngine } from '../sdk/node.js'
import { publish, verifyGraph } from './publish.mjs'
const [file, output] = process.argv.slice(2)
if (!output)
  throw Error('Usage: node run.mjs NOTE.md NEW_DIRECTORY or node run.mjs --check DIRECTORY')
if (file !== '--check') {
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  try {
    await publish(file, output, engine)
  } finally {
    engine.dispose()
  }
}
for (const { id, page } of await verifyGraph(output)) console.log(id, page)
