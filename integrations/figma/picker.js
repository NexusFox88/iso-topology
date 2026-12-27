import { readHandoff } from './handoff.js'

const el = id => document.getElementById(id)
const send = pluginMessage => parent.postMessage({ pluginMessage }, '*')
const views = ['plan.svg', 'isometric.svg']
const names = [...views, 'project.isotopo.json', 'layers.json', 'baseline.isotopo.json']
let files = {}, selection = {}, data, busy = false, revision = 0, previewUrl
function notify(text, error = false) {
  el('notice').setAttribute('role', error ? 'alert' : 'status')
  el('notice').textContent = text
}
function controls() {
  const linked = Boolean(data?.reference)
  el('insert').textContent = linked ? 'Insert linked' : 'Insert copy'
  el('insert').disabled = busy || !data
  el('update').hidden = !selection.reference
  el('update').disabled = busy || !linked || !data.previous || !selection.target ||
    selection.reference !== data.reference || selection.layer !== data.layerId
  el('relink').hidden = !selection.target || Boolean(selection.reference)
  el('relink').disabled = busy || !linked
  const primary = !el('update').disabled ? 'update' : 'insert'
  for (const action of ['update', 'insert']) {
    el(action).classList.toggle('primary', action === primary)
  }
  for (const field of ['ref', 'pick', 'view']) el(field).disabled = busy
}
function refresh() {
  data = null
  const file = el('view').value
  try {
    if (files[file]) {
      data = readHandoff(files, file, el('ref').value.trim())
      if (!data.reference) notify('Standalone copy. Include the project and layers.json to link it.')
      else if (selection.reference && !data.previous) notify('For an update, also include baseline.isotopo.json.')
      else if (selection.reference && selection.reference !== data.reference)
        notify('Select a frame linked to ' + data.reference + ' to update it.')
      else if (selection.reference && selection.layer !== data.layerId)
        notify('Choose ' + (selection.layer.endsWith('/plan.svg') ? 'Plan' : 'Isometric') + ' to update the selected drawing.')
      else if (selection.target && !selection.reference) notify('Restore only if this frame contains the same artwork.')
      else notify('Keep annotations beside the artwork in its frame. Only the artwork updates.')
    }
  } catch (error) { notify(error.message, true) }
  controls()
}
function showView() {
  if (previewUrl) URL.revokeObjectURL(previewUrl)
  const svg = files[el('view').value]
  el('preview').textContent = ''
  if (svg) {
    previewUrl = URL.createObjectURL(new Blob([svg], { type: 'image/svg+xml' }))
    const image = document.createElement('img')
    image.alt = el('view').selectedOptions[0].textContent
    image.src = previewUrl
    el('preview').append(image)
  }
  refresh()
}
function validateSvg(value) {
  const xml = new DOMParser().parseFromString(value, 'image/svg+xml')
  if (xml.documentElement.localName !== 'svg' || xml.querySelector('parsererror, script, foreignObject') ||
      /<!DOCTYPE|<!ENTITY|@import|url\(\s*["']?(?!#|data:)[a-z]+:/i.test(value)) throw Error('Choose a self-contained SVG.')
  for (const node of xml.querySelectorAll('*')) {
    for (const a of node.attributes) {
      if (/^on/i.test(a.name) || (a.localName === 'href' && !/^(#|data:image\/)/i.test(a.value)))
        throw Error('Use a static SVG with embedded images only.')
    }
  }
}
el('pick').onclick = () => el('files').click()
el('files').onchange = async event => {
  const chosen = [...event.target.files]
  event.target.value = ''
  if (!chosen.length) return
  const id = ++revision
  files = {}
  showView()
  try {
    if (chosen.reduce((total, item) => total + item.size, 0) > 24 * 1024 * 1024)
      throw Error('Select only the project, manifest and SVGs, up to 24 MiB.')
    const next = {}
    for (const item of chosen) {
      const name = chosen.length === 1 && item.name.endsWith('.svg') && !views.includes(item.name)
        ? views[0] : item.name
      if (!names.includes(name)) continue
      if (name in next) throw Error('Choose files from a single folder.')
      const value = await item.text()
      if (name.endsWith('.svg')) validateSvg(value)
      next[name] = value
    }
    if (id !== revision) return
    files = next
    const first = views.find(v => files[v])
    if (!first) throw Error('Include plan.svg or isometric.svg.')
    for (const option of el('view').options) option.disabled = !files[option.value]
    if (!files[el('view').value]) el('view').value = first
    showView()
  } catch (error) {
    if (id === revision) notify(error.message, true)
  }
}
el('view').onchange = showView
el('ref').oninput = refresh
for (const action of ['insert', 'update', 'relink']) {
  el(action).onclick = () => {
    if (!data || busy || el(action).disabled) return
    busy = true
    controls()
    notify('Checking the drawing…')
    send({ type: 'apply', action, target: selection.target, data })
  }
}
window.onmessage = event => {
  if (event.source !== parent) return
  const message = event.data?.pluginMessage
  if (message?.type === 'selection') {
    selection = message
    el('editor').textContent = message.editor === 'figjam' ? 'FigJam' : 'Figma'
    if (message.reference && !el('ref').value) el('ref').value = message.reference
    controls()
  }
  if (message?.type === 'result') {
    busy = false
    controls()
    notify(message.text, message.error)
  }
}
send({ type: 'ready' })
