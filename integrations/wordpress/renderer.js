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
    const image = new Image()
    image.src = URL.createObjectURL(new Blob([result.svg], { type: 'image/svg+xml' }))
    try {
      await image.decode()
      const canvas = document.createElement('canvas')
      const scale = 1920 / Math.max(image.naturalWidth, image.naturalHeight)
      canvas.width = Math.max(1, Math.round(image.naturalWidth * scale))
      canvas.height = Math.max(1, Math.round(image.naturalHeight * scale))
      canvas.getContext('2d').drawImage(image, 0, 0, canvas.width, canvas.height)
      const blob = await new Promise((resolve) => canvas.toBlob(resolve, 'image/png'))
      if (!blob) throw Error('Cannot export this view. Try another project.')
      return blob
    } finally {
      URL.revokeObjectURL(image.src)
    }
  } finally {
    api.dispose()
    URL.revokeObjectURL(url)
  }
}
