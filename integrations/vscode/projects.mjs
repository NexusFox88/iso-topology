import { darkPaper } from './brand.mjs'
// Only bundled projects are available to the start page. No paths from the webview.
import office from '../../docs/assets/office-network/office-network.isotopo.json' with { type: 'json' }
import agent from '../../docs/assets/plates/langchain.isotopo.json' with { type: 'json' }
import data from '../../docs/assets/plates/data-pipeline.isotopo.json' with { type: 'json' }
import cloud from '../../docs/assets/plates/aws-ingress.isotopo.json' with { type: 'json' }
import { join } from 'node:path'

export const templates = [
  ['office-network', 'Office network', 'Rename the orange Build 02 device.', office],
  ['agent-loop', 'AI agent', 'Follow a tool call back to the model.', agent],
  ['data-pipeline', 'Data pipeline', 'Trace a record from source to storage.', data],
  ['cloud-ingress', 'AWS ingress', 'Inspect the path into the cluster.', cloud],
].map(([id, title, hint, project]) => ({
  id,
  title,
  hint,
  raw: JSON.stringify(project, null, 2) + '\n',
}))

// Desktop save dialogs may append .json when a user types a plain name.
export function projectFilename(file) {
  if (/\.isotopo\.json$/i.test(file)) return file
  return file.replace(/\.json$/i, '').replace(/\.isotopo$/i, '') + '.isotopo.json'
}

export function firstNode(label) {
  if (typeof label !== 'string' || !label.trim() || label.length > 60)
    throw Error('Give the first node a name of up to 60 characters.')
  const source = `canvas:
  background: '#F4F5F2'
  padding: 80
  aspectRatio: -1
theme:
  text:
    size: 24
nodes:
  scene:
    shape: composite
    parts:
    - id: start
      label: ${JSON.stringify(label.trim())}
      shape: rectangle
      offset: { wx: 0, wy: 0, wz: 0 }
      geom: { w: 180, d: 130, h: 54 }
      style:
        palette: { top: '#006857', left: '#10473D', right: '#085649' }
        text: { color: '#FFFFFF', size: 26, weight: '600', orient: iso }
`
  return {
    id: 'diagram',
    title: 'New diagram',
    raw:
      JSON.stringify(
        { version: 1, format: 'yaml', layout_state: { version: 1 }, source },
        null,
        2,
      ) + '\n',
  }
}

// Trial panels have no workspace file. Keep undo history local to that panel.
export class Practice {
  constructor(template, folder, recovery) {
    this.template = template
    this.fileName = join(folder, template.id + '.isotopo.json')
    this.history = [template.raw]
    this.index = 0
    this.version = 1
    if (recovery && recovery !== template.raw) this.update(recovery)
  }
  get isDirty() {
    return this.getText() !== this.template.raw
  }
  getText() {
    return this.history[this.index]
  }
  update(value) {
    this.history.splice(this.index + 1, Infinity, value)
    if (this.history.length > 40) this.history.shift()
    this.index = this.history.length - 1
    this.version++
  }
  step(direction) {
    const target = this.index + direction
    if (target < 0 || target >= this.history.length) return false
    this.index = target
    this.version++
    return true
  }
}

// Keep the renderer's stable IDs and text surgery, including project layout_state.
export async function applyTools(native, source, ops, options) {
  const [op] = ops
  if (ops.length === 1 && op?.kind === 'add-edge') {
    // Style only the new connector and commit it with its endpoints as one edit.
    const { svg, connections, model } = await native.render(source, options)
    const start = model.find((node) => node.id === op.fields.from)
    const weight = Math.min(8, Math.max(2, Math.round((start?.w ?? 150) / 48)))
    return native.edit(
      source,
      [
        op,
        {
          kind: 'set-field',
          target: 'edge',
          ci: connections?.length ?? 0,
          fields: {
            'stroke.color': darkPaper(svg) ? '#81E1CE' : '#006857',
            'stroke.width': String(weight),
          },
        },
      ],
      options,
    )
  }
  if (ops.length !== 1 || !['add', 'duplicate', 'delete'].includes(op?.kind))
    return native.edit(source, ops, options)
  const original = await native.render(source, options)
  if (op.kind === 'delete') {
    if (op.target === 'node' && original.nodes.length <= 1)
      throw Error('Keep one node on the canvas. Rename it or start a new diagram.')
    return native.edit(source, ops, options)
  }
  const draft = await native.edit(source, ops, options)
  const next = await native.render(draft, options)
  const added = next.model.find((n) => !original.model.some((old) => old.id === n.id))
  if (!added) throw Error('Could not place this node. Try selecting another node.')
  const target = { target: 'node', id: added.id }
  const anchor = original.model.find((n) => n.id === op.id) ?? original.model.at(-1)
  const edits = []
  let w = added.w,
    d = added.d
  if (op.kind === 'add') {
    const dark = darkPaper(original.svg)
    w = Math.max(150, anchor.w)
    d = Math.max(100, anchor.d)
    edits.push({
      ...target,
      kind: 'set-field',
      fields: {
        label: 'Service',
        'geom.w': String(w),
        'geom.d': String(d),
        'geom.h': String(Math.max(36, anchor.h ?? 0)),
        'style.text.size': String(Math.round(Math.min(40, w / 6))),
        'style.text.color': dark ? '#111214' : '#FFFFFF',
        'style.text.orient': 'iso',
        'style.palette.top': dark ? '#81E1CE' : '#006857',
        'style.palette.left': dark ? '#007A65' : '#10473D',
        'style.palette.right': dark ? '#00967A' : '#085649',
      },
    })
  }
  // Prefer an empty neighbour over a clone obscuring the original.
  const gap = Math.max(w, d) * 0.65
  let x = anchor.x + anchor.w + gap
  const y = anchor.y
  while (
    original.model.some(
      (n) =>
        !n.container &&
        x < n.x + n.w + gap &&
        x + w > n.x - gap &&
        y < n.y + n.d + gap &&
        y + d > n.y - gap,
    )
  )
    x += w + gap
  edits.push({
    ...target,
    kind: 'set-field',
    fields: { 'offset.wx': String(x), 'offset.wy': String(y) },
  })
  return native.edit(draft, edits, options)
}
