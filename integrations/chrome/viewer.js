import { defineIsoDiagram } from './renderer/viewer.js'
defineIsoDiagram()
const picker = document.querySelector('#picker')
const host = document.querySelector('main')
const status = document.querySelector('output')
const clear = document.querySelector('#close')
let revision = 0
function reset() {
  revision++
  host.replaceChildren()
  picker.value = ''
  status.textContent = ''
  clear.hidden = true
}
document.querySelector('#choose').onclick = () => picker.click()
clear.onclick = reset
window.addEventListener('pagehide', reset)
picker.onchange = async () => {
  const file = picker.files[0]
  if (!file) return
  reset()
  const id = revision
  clear.hidden = false
  status.textContent = file.name
  try {
    if (!/\.(ya?ml|json)$/i.test(file.name) || !file.size || file.size > 2097152)
      throw Error('Open a non-empty YAML or JSON file up to 2 MiB.')
    const source = new TextDecoder('utf-8', { fatal: true }).decode(await file.arrayBuffer())
    if (id !== revision) return
    const view = document.createElement('iso-diagram')
    view.setAttribute('assets', './renderer/')
    view.setAttribute(
      'format',
      /\.isotopo\.json$/i.test(file.name)
        ? 'project'
        : /\.json$/i.test(file.name)
          ? 'json'
          : 'yaml',
    )
    view.source = source
    host.append(view)
  } catch (error) {
    if (id === revision) status.textContent = error.message
  }
}
