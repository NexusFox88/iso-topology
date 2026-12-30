import { workbench } from './workbench.js'
import { reviewSummary } from './review.mjs'
import { bindExportMenu, pngData } from './export-menu.mjs'
import { open } from '../sdk/index.js'
import { defineIsoEditor } from '../sdk/editor.js'
import { defineIsoDiff } from '../sdk/diff.js'

const host = acquireVsCodeApi()
const editor = document.querySelector('iso-editor')
const diff = document.querySelector('iso-diff')
const compare = document.querySelector('#compare')
const status = document.querySelector('body > pre[role=status]')
const reload = document.querySelector('#reload')
defineIsoEditor()
defineIsoDiff()
const options = document.querySelector('#options')
const menu = bindExportMenu()
const pending = new Map()
let serial = 0,
  version,
  latest,
  baseline,
  guarded = false
function call(action, payload = {}) {
  return new Promise((resolve, reject) => {
    const id = ++serial
    pending.set(id, { resolve, reject })
    host.postMessage({ ...payload, id, version, action })
  })
}

const ui = workbench(
  editor,
  diff,
  call,
  () => latest,
  (message) => {
    status.textContent = message
  },
)
const summary = document.querySelector('#summary')
const engine = {
  async render(doc, { projection }) {
    return call(doc === baseline ? 'baseline' : 'render', { projection })
  },
}
function updateExport() {
  options.hidden = !diff.hidden
  options.disabled = guarded || !reload.hidden || editor.hidden || !editor.result
  if (options.disabled) menu.close()
}
async function exportView(kind) {
  if (options.disabled || editor.busy || editor.rendered !== editor.snapshot()?.revision) return
  const result = editor.result
  const projection = editor.view
  const rev = version
  try {
    let image
    if (kind === 'png') {
      const img = new Image()
      const url = URL.createObjectURL(new Blob([result.svg], { type: 'image/svg+xml' }))
      try {
        img.src = url
        image = await pngData(img)
      } catch {
        if (rev === version && !options.disabled && editor.result === result) menu.recover()
        return
      } finally {
        URL.revokeObjectURL(url)
      }
    }
    if (rev !== version || options.disabled || editor.busy || editor.result !== result) return
    status.textContent = ''
    await call('export', { kind, projection, image })
  } catch (error) {
    if (rev === version && !options.disabled) status.textContent = error.message
  }
}
document.querySelector('#save').onclick = () => exportView('svg')
document.querySelector('#png').onclick = () => exportView('png')

diff.addEventListener('exportrequest', async (event) => {
  event.preventDefault()
  if (diff.hidden || guarded || !reload.hidden) return
  const rev = version
  try {
    const { projection, animated } = event.detail
    await call('exportComparison', { projection, animated })
  } catch (error) {
    if (rev === version && !diff.hidden) status.textContent = error.message
  }
})

function resetComparison() {
  summary.hidden = true
  diff.close()
  diff.hidden = true
  editor.hidden = false
  updateExport()
  compare.textContent = latest?.example && !latest.blank ? 'Compare with example' : 'Review changes'
  compare.title = latest?.example
    ? 'Compare with the original example'
    : 'Compare with Git or choose an original if this file has no history'
  status.textContent = ''
  ui.refresh()
}
editor.addEventListener('draftguard', (event) => {
  guarded = event.detail
  ui.refresh()
  updateExport()
  compare.disabled = guarded || !reload.hidden
})
// VS Code owns document history. One Apply or drop is one native edit.
async function applyToBuffer(operations, projection) {
  const next = await call('edit', { operations, projection })
  version = next.version
  latest = { ...next, example: latest?.example }
  return { document: open(next.source), version: String(next.version) }
}
async function load(data) {
  ui.stop()
  resetComparison()
  version = data.version
  reload.hidden = true
  compare.disabled = true
  editor.hidden = true
  updateExport()
  status.textContent = 'Opening project…'
  try {
    await editor.load({
      engine,
      applyToBuffer,
      document: open(data.source),
      documentId: 'Project',
      version: String(version),
      discard: true,
      projection: data.initialView ?? editor.view,
    })
    if (data.version !== version) return
    editor.hidden = false
    updateExport()
    ui.refresh()
    status.textContent = ''
    compare.disabled = guarded
  } catch (error) {
    if (data.version !== version) return
    status.textContent = error.message
    compare.disabled = true
  }
}
reload.onclick = () => {
  ui.endRename()
  load(latest)
}
compare.onclick = async () => {
  if (!diff.hidden) return resetComparison()
  const rev = version
  compare.disabled = true
  status.textContent = latest?.example
    ? 'Comparing with the example…'
    : 'Comparing with the last Git commit…'
  try {
    const result = await call('compare')
    if (rev !== version || guarded) return
    if (!result) {
      status.textContent = 'No original selected. Your project is unchanged.'
      return
    }
    ui.stop()
    document.querySelector('#prompt').hidden = true
    status.textContent = result.title
    baseline = open(result.source)
    editor.hidden = true
    diff.hidden = false
    updateExport()
    compare.textContent = 'Return to editor'
    compare.title = ''
    await diff.load({
      before: baseline,
      after: editor.snapshot().document,
      engine,
      projection: editor.view,
    })
    if (rev !== version || diff.hidden) return
    if (diff.results) {
      const { headline, wiring } = reviewSummary(...diff.results, diff.changes)
      const title = document.createElement('b')
      title.textContent = headline
      const detail = document.createElement('span')
      detail.textContent = wiring
      summary.replaceChildren(title, detail)
      summary.hidden = false
    }
    ui.refresh()
  } catch (error) {
    if (rev === version) status.textContent = error.message
  } finally {
    compare.disabled = guarded || !reload.hidden
  }
}
window.addEventListener('message', (event) => {
  const data = event.data
  if (data.id) {
    const request = pending.get(data.id)
    if (!request) return
    pending.delete(data.id)
    if (data.error) request.reject(Error(data.error))
    else request.resolve(data.result)
    return
  }
  if (data.error) {
    status.textContent = data.error
    return
  }
  if (data.saved) {
    if (latest && latest.version === data.version) {
      latest.dirty = data.dirty
      ui.refresh()
    }
    return
  }
  latest = data
  if (guarded || ui.editing()) {
    status.textContent = 'Text changed in another editor. Copy your fields before reloading.'
    reload.hidden = false
    updateExport()
    compare.disabled = true
    return
  }
  load(data)
})
host.postMessage({ action: 'ready' })
