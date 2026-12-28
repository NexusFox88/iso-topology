import { defineIsoDiagram } from '../sdk/viewer.js'
import { createEmbeddedEngine } from '../sdk/worker.js'
import workerSource from 'embedded:worker'
import lite from 'embedded:lite'

const host = acquireVsCodeApi()
const status = document.querySelector('p')
const viewer = document.querySelector('iso-diagram')
defineIsoDiagram()
const url = URL.createObjectURL(new Blob([workerSource], { type: 'text/javascript' }))
let engine,
  revision = 0,
  latest,
  projection = 'iso',
  abort
function pending() {
  ++revision
  abort?.abort()
  viewer.hidden = true
  viewer.release()
  status.textContent = 'Updating preview…'
}
async function show() {
  pending()
  const id = revision
  abort = new AbortController()
  try {
    if (
      typeof Worker !== 'function' ||
      typeof WebAssembly !== 'object' ||
      typeof DecompressionStream !== 'function'
    )
      throw Error('This browser cannot run the local worker. Open the project in the desktop app.')
    engine ??= createEmbeddedEngine({ spawn: () => new Worker(url), lite, timeout: 20000 })
    const result = await engine.render(engine.open(latest.source), {
      projection,
      signal: abort.signal,
    })
    if (id !== revision) return
    viewer.hidden = false
    viewer.show(result, projection)
    status.textContent = 'Read-only · Version ' + latest.version
  } catch (error) {
    if (id === revision)
      status.textContent = 'Preview unavailable. ' + error.message + ' Your project is unchanged.'
  }
}
window.addEventListener('message', ({ data }) => {
  pending()
  latest = null
  if (data?.pending) return
  if (typeof data?.source !== 'string') {
    status.textContent = data?.error || 'Choose a project.'
    return
  }
  latest = data
  void show()
})
viewer.addEventListener('projectionrequest', (e) => {
  e.preventDefault()
  projection = e.detail.view
  if (latest) void show()
})
window.addEventListener('pagehide', () => {
  pending()
  engine?.dispose()
  URL.revokeObjectURL(url)
})
host.postMessage('ready')
