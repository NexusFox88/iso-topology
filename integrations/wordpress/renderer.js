import { rasterize } from '../export/canvas.js'
import workerSource from 'embedded:worker'
import lite from 'embedded:lite'
import { createEmbeddedEngine } from '../sdk/worker.js'

// Keep the project and the worker in this browser. Only decoded pixels leave it.
export async function picture(file, projection, signal) {
  if (file.size > 2097152) throw Error('Choose a project under 2 MiB.')
  const url = URL.createObjectURL(new Blob([workerSource], { type: 'text/javascript' }))
  const api = createEmbeddedEngine({ spawn: () => new Worker(url), lite, timeout: 20000 })
  try {
    const result = await api.render(api.open(await file.text()), { projection, signal })
    return await rasterize(result.svg)
  } finally {
    api.dispose()
    URL.revokeObjectURL(url)
  }
}
