import sha from 'js-sha256'

const key = 'isoTopology'
const preview = node => node.exportAsync({ format: 'PNG', constraint: { type: 'WIDTH', value: 960 } })
const fingerprint = async node => {
  const exported = await node.exportAsync({ format: 'JSON_REST_V1' })
  if (!exported?.document) throw Error('This editor cannot check for manual changes.')
  return sha.sha256(JSON.stringify(exported.document))
}

/** @param {PluginAPI} host */
function selected(host, id) {
  const items = host.currentPage.selection
  const node = items[0]
  if (items.length !== 1 || !node || node.id !== id || node.type !== 'FRAME' || node.removed || node.locked) {
    throw Error('Select one unlocked diagram and try again.')
  }
  return node
}

function record(data, child, digest) {
  const { reference, layerId, sourceSha256, svgSha256 } = data
  return JSON.stringify({ version: 1, reference, layerId, sourceSha256, svgSha256, childId: child.id, digest })
}

/** @param {PluginAPI} host */
export async function apply(host, { action, data, target }) {
  if (!['figma', 'figjam'].includes(host.editorType) || typeof host.createNodeFromSvg !== 'function') {
    throw Error('SVG import is unavailable here. Open the SVG from the export folder.')
  }
  if (!['insert', 'update', 'relink'].includes(action) || !data?.svg ||
      data.svgSha256 !== sha.sha256(data.svg)) throw Error('Choose a valid drawing.')
  const linked = Boolean(data.reference && data.sourceSha256)
  if (action !== 'insert' && !linked) throw Error('Include the project and layers.json to make changes.')
  const owner = action === 'insert' ? null : selected(host, target)
  const stored = owner?.getPluginData(key)
  let prior, old
  if (action === 'update') {
    if (!stored) throw Error('Select a linked diagram or restore its link first.')
    prior = JSON.parse(stored)
    if (prior.version !== 1 || prior.reference !== data.reference || prior.layerId !== data.layerId ||
        !data.previous || prior.sourceSha256 !== data.previous) {
      throw Error('Choose the same project and view, including the previous revision.')
    }
    old = owner.children?.find(child => child.id === prior.childId)
    if (owner.layoutMode && owner.layoutMode !== 'NONE') throw Error('Detach auto layout before updating.')
    if (!old || old.locked) throw Error('The original artwork is missing or locked.')
  }
  if (action === 'relink' && (stored || owner.type !== 'FRAME' || owner.children.length !== 1)) {
    throw Error('Select an unlinked frame containing just the original diagram.')
  }

  // Stage a new frame. On failure, remove only nodes made by this call.
  const art = host.createNodeFromSvg(data.svg)
  let wrapper, committed = false
  try {
    if (action === 'relink') {
      const child = owner.children[0]
      const [a, b] = await Promise.all([preview(child), preview(art)])
      if (!a.length || sha.sha256(a) !== sha.sha256(b)) throw Error('The drawing differs from the export.')
      const digest = await fingerprint(child)
      selected(host, target)
      if (owner.getPluginData(key) || owner.children.length !== 1 || owner.children[0].id !== child.id) {
        throw Error('The selected frame changed. Try again.')
      }
      owner.setPluginData(key, record(data, child, digest))
      return 'Link restored. The artwork was kept.'
    }
    art.name = data.layerId
    if (owner) {
      const index = owner.children.indexOf(old)
      const scale = Math.min(old.width / art.width, old.height / art.height)
      art.rescale(scale)
      owner.insertChild(index, art)
      art.x = old.x + (old.width - art.width) / 2
      art.y = old.y + (old.height - art.height) / 2
      const digest = await fingerprint(art)
      if (await fingerprint(old) !== prior.digest) {
        throw Error('The artwork was edited. Insert a separate copy to keep those edits.')
      }
      selected(host, target)
      if (old.removed || old.locked || old.parent?.id !== owner.id || art.parent?.id !== owner.id ||
          owner.getPluginData(key) !== stored) throw Error('The selected frame changed. Try again.')
      owner.setPluginData(key, record(data, art, digest))
      try { old.remove() } catch (error) {
        owner.setPluginData(key, stored)
        throw error
      }
      committed = true
      return 'Updated the selected drawing.'
    }
    wrapper = host.createFrame()
    wrapper.name = data.reference || 'Diagram copy'
    wrapper.fills = []
    wrapper.clipsContent = false
    wrapper.resize(art.width, art.height)
    wrapper.appendChild(art)
    art.x = art.y = 0
    wrapper.x = host.viewport.center.x - wrapper.width / 2
    wrapper.y = host.viewport.center.y - wrapper.height / 2
    if (linked) wrapper.setPluginData(key, record(data, art, await fingerprint(art)))
    host.currentPage.selection = [wrapper]
    host.viewport.scrollAndZoomIntoView([wrapper])
    committed = true
    return linked ? 'Inserted a linked drawing.' : 'Inserted a standalone copy.'
  } catch (error) {
    if (wrapper && !wrapper.removed) wrapper.remove()
    throw error
  } finally {
    if (!committed && !art.removed) art.remove()
  }
}
