import { apply } from './canvas.js'
figma.showUI(__html__, { width: 360, height: 492, themeColors: true })
let busy = false
function selection() {
  const selected = figma.currentPage.selection
  const item = selected.length === 1 ? selected[0] : null
  let record
  try { record = JSON.parse(item.getPluginData('isoTopology')) } catch {}
  figma.ui.postMessage({ type: 'selection', target: item?.id, reference: record?.reference,
    layer: record?.layerId, editor: figma.editorType })
}
figma.on('selectionchange', selection)
figma.ui.onmessage = async request => {
  if (request.type === 'ready') return selection()
  if (request.type !== 'apply' || busy) return
  busy = true
  try {
    const text = await apply(figma, request)
    figma.ui.postMessage({ type: 'result', text })
  } catch (error) {
    figma.ui.postMessage({ type: 'result', error: true, text: error.message || 'Could not import the SVG.' })
  } finally {
    busy = false
    selection()
  }
}
