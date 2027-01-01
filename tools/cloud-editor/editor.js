const el = (id) => document.getElementById(id)
const slug = document.body.dataset.template
const guide = el('walkthrough')
if (guide && new URLSearchParams(location.search).get('lang') === 'zh') {
  const url = new URL(guide.href)
  url.pathname = '/zh' + url.pathname
  guide.href = url.href
  guide.lang = 'zh'
  el('task').lang = 'zh'
  el('task').replaceChildren('用 Rename 给节点改名，点 Compare 对照两张图，再用 Save project 保存副本。', guide)
  guide.textContent = '查看原始案例 ↗'
}
const modes = [...document.querySelectorAll('[data-view]')]
const worker = new Worker(new URL('./worker.js', import.meta.url))
const history = [],
  future = []
let file,
  original,
  render,
  pending,
  revision = 0,
  mode = 'iso',
  selected = document.body.dataset.node
let edge = 0,
  drag,
  saved,
  loading = true,
  unavailable = false

function status(text, error = false) {
  el('state').textContent = text
  el('state').classList.toggle('error', error)
}
function controls() {
  const busy = Boolean(unavailable || pending || loading || !render)
  for (const id of ['controls', 'save', 'svg', 'png']) el(id).disabled = busy
  el('open').disabled = busy
  el('undo').disabled = busy || !history.length
  el('redo').disabled = busy || !future.length
  el('reset').disabled = busy || file === original
  modes.forEach((b) => (b.disabled = busy))
  el('board').classList.toggle('busy', busy)
}
function submit(project, op, action = 'edit') {
  if (pending || drag || unavailable) return
  pending = { id: ++revision, action, project }
  controls()
  status('Rendering both views…')
  worker.postMessage({
    id: revision,
    request: { paired: true, source: project.source, previous: project.layout_state, op },
  })
}
function fail(message) {
  pending = null
  loading = false
  controls()
  status(message, true)
}
worker.onerror = () => {
  unavailable = true
  fail('Engine unavailable. Reload to retry.')
}
worker.onmessage = ({ data }) => {
  if (data.fatal) return worker.onerror()
  if (!pending || data.id !== pending.id) return
  const r = data.result
  if (r.error || !r.plan || !r.svg || !r.nodes?.length || !r.edges?.length)
    return fail(r.error || 'Choose a connected project.')
  const { action, project } = pending
  if (action === 'undo') {
    future.push(file)
    history.pop()
  }
  if (action === 'redo') {
    history.push(file)
    future.pop()
  }
  if (action === 'edit' || action === 'reset') {
    history.push(file)
    if (history.length > 50) history.shift()
    future.length = 0
  }
  if (action === 'start' || action === 'open') {
    history.length = future.length = 0
    edge = 0
    if (action === 'open') {
      document.querySelector('h1').textContent = 'Local project'
      el('task').lang = 'en'
      el('task').textContent = 'Edit this copy locally. Save a new project to keep your changes.'
    }
  }
  file = action === 'edit' ? { ...project, source: r.source, layout_state: r.layout_state } : project
  if (action === 'start' || action === 'open') saved = original = file
  pending = null
  loading = false
  render = r
  pane('iso', r.svg)
  pane('top', r.plan)
  if (!r.nodes.some((n) => n.id === selected)) selected = r.nodes[0].id
  el('node').replaceChildren(...r.nodes.map((n) => new Option(n.label || n.id, n.id)))
  if (action === 'start' || action === 'open') {
    const first = r.edges.findIndex((e) => e.from.split('.')[0] === selected)
    edge =
      first >= 0
        ? first
        : Math.max(
            0,
            r.edges.findIndex((e) => e.to.split('.')[0] === selected),
          )
  }
  selectNode(selected)
  const label = (endpoint) => {
    const id = endpoint.split('.')[0]
    return r.nodes.find((n) => n.id === id)?.label || id
  }
  el('edge').replaceChildren(
    ...r.edges.map((e, i) => new Option(`${label(e.from)} → ${label(e.to)}`, i)),
  )
  selectEdge(edge)
  controls()
  const warnings = (r.issues || []).filter((i) => i.severity === 'warning')
  status(
    `${r.nodes.length} components · ${r.edges.length} connections` +
      (warnings.length ? ` · ${warnings.length} warnings` : ' · Local only'),
  )
  el('state').title = warnings.map((i) => i.message).join('\n')
}

// Keep the renderer's SVG isolated in an image. Only the engine's numeric
// hit polygons enter the page, in the same user space as its viewBox.
function pane(id, svg) {
  const img = el(id).querySelector('img'),
    hit = el(id).querySelector('svg')
  const root = new DOMParser().parseFromString(svg, 'image/svg+xml').documentElement
  const tx = Number(root.dataset.sceneTx),
    ty = Number(root.dataset.sceneTy)
  hit.setAttribute('viewBox', root.getAttribute('viewBox'))
  hit.replaceChildren()
  const ns = 'http://www.w3.org/2000/svg'
  for (const m of [...render.model].sort((a, b) => Number(b.container) - Number(a.container))) {
    if (!render.nodes.some((n) => n.id === m.id)) continue
    const g = document.createElementNS(ns, 'g')
    g.dataset.id = m.id
    const { x, y, w, d } = m
    const regions =
      id === 'top'
        ? [
            [
              [x, y],
              [x + w, y],
              [x + w, y + d],
              [x, y + d],
            ],
          ]
        : m.selectionRegions
    for (const pts of regions || []) {
      const shape = document.createElementNS(ns, 'polygon')
      shape.setAttribute('points', pts.map(([a, b]) => [a + tx, b + ty].join(',')).join(' '))
      g.append(shape)
    }
    hit.append(g)
  }
  if (img.src.startsWith('blob:')) URL.revokeObjectURL(img.src)
  img.src = URL.createObjectURL(new Blob([svg], { type: 'image/svg+xml' }))
}
function selectNode(id) {
  selected = el('node').value = id
  el('label').value = render.nodes.find((n) => n.id === id).label
  document
    .querySelectorAll('g[data-id]')
    .forEach((g) => g.classList.toggle('chosen', g.dataset.id === id))
}
function selectEdge(index) {
  edge = index
  el('edge').value = index
  for (const end of ['from', 'to']) {
    const endpoint = render.edges[index][end]
    const [id] = endpoint.split('.')
    el(end).replaceChildren(...render.nodes.map((n) => new Option(n.label || n.id, n.id)))
    el(end).value = id
  }
}
function inspect(id) {
  selectNode(id)
  const i = render.edges.findIndex((e) => e.from.split('.')[0] === id)
  if (i >= 0) selectEdge(i)
}
el('node').onchange = (e) => inspect(e.target.value)
el('edge').onchange = (e) => selectEdge(Number(e.target.value))
el('rename').onsubmit = (e) => {
  e.preventDefault()
  const n = render.nodes.find((n) => n.id === selected)
  const label = el('label').value.trim()
  if (label && label !== n.label)
    submit(file, {
      kind: 'set-field',
      target: 'node',
      id: selected,
      fields: { [n.label_field || 'label']: label },
    })
}
el('rewire').onsubmit = (e) => {
  e.preventDefault()
  if (el('from').value === el('to').value) return status('Choose two different components.', true)
  const fields = {}
  for (const end of ['from', 'to']) {
    const endpoint = render.edges[edge][end],
      id = el(end).value
    const suffix = endpoint.indexOf('.')
    if (id !== endpoint.split('.')[0]) fields[end] = id + (suffix < 0 ? '' : endpoint.slice(suffix))
  }
  if (Object.keys(fields).length) submit(file, { kind: 'set-field', target: 'edge', ci: edge, fields })
}

for (const svg of document.querySelectorAll('.pane svg')) {
  svg.onpointerdown = (e) => {
    const g = e.target.closest('g[data-id]')
    if (!g || pending || drag || e.button !== 0) return
    inspect(g.dataset.id)
    const inverse = svg.getScreenCTM().inverse()
    drag = {
      g,
      inverse,
      start: new DOMPoint(e.clientX, e.clientY).matrixTransform(inverse),
      pointer: e.pointerId,
    }
    g.setPointerCapture(e.pointerId)
  }
  svg.onpointermove = (e) => {
    if (drag?.pointer !== e.pointerId) return
    const { g, inverse, start } = drag
    const p = new DOMPoint(e.clientX, e.clientY).matrixTransform(inverse)
    const dx = p.x - start.x,
      dy = p.y - start.y
    if (Math.hypot(dx, dy) < 3 && !drag.delta) return
    drag.delta =
      svg.parentElement.id === 'top' ? [dx, dy] : [dy + dx / Math.sqrt(3), dy - dx / Math.sqrt(3)]
    g.setAttribute('transform', `translate(${dx} ${dy})`)
    g.classList.add('moving')
  }
  svg.onpointerup =
    svg.onpointercancel =
    svg.onlostpointercapture =
      (e) => {
        if (drag?.pointer !== e.pointerId) return
        const { g, delta } = drag
        drag = null
        g.removeAttribute('transform')
        g.classList.remove('moving')
        if (!delta || e.type !== 'pointerup') return
        const [dwx, dwy] = delta.map(Math.round)
        submit(file, { kind: 'move', target: 'node', id: g.dataset.id, dwx, dwy })
      }
  svg.ondblclick = (e) => {
    if (e.target.closest('g[data-id]')) el('label').select()
  }
}
modes.forEach(
  (button) =>
    (button.onclick = () => {
      mode = button.dataset.view
      el('iso').hidden = mode === 'top'
      el('top').hidden = mode === 'iso'
      modes.forEach((b) => b.setAttribute('aria-pressed', String(b === button)))
      for (const id of ['svg', 'png'])
        el(id).textContent = (mode === 'both' ? 'Pair ' : '') + id.toUpperCase() + ' ↓'
    }),
)
el('undo').onclick = () => submit(history.at(-1), null, 'undo')
el('redo').onclick = () => submit(future.at(-1), null, 'redo')
el('reset').onclick = () => submit(original, null, 'reset')
window.onbeforeunload = (e) => {
  if (file !== saved || pending?.action === 'edit') {
    e.preventDefault()
    e.returnValue = ''
  }
}
el('open').onclick = () => el('file').click()
el('file').onchange = async (e) => {
  const f = e.target.files[0]
  e.target.value = ''
  if (!f || (file !== saved && !confirm('Replace the unsaved diagram?'))) return
  loading = true
  controls()
  try {
    if (f.size > 6 * 1024 * 1024) throw Error()
    const p = JSON.parse(await f.text())
    if (p.version !== 1 || p.format !== 'yaml' || typeof p.source !== 'string' || !p.layout_state)
      throw Error()
    submit(p, null, 'open')
  } catch {
    fail('Open a saved .isotopo.json project up to 6 MiB.')
  }
}
function download(blob, name) {
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = name
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 30000)
}
el('save').onclick = () => {
  download(
    new Blob([JSON.stringify(file, null, 2) + '\n'], { type: 'application/json' }),
    slug + '.isotopo.json',
  )
  saved = file
}
function drawing() {
  if (mode !== 'both') return mode === 'top' ? render.plan : render.svg
  const [a, b] = [render.svg, render.plan].map(
    (s) => new DOMParser().parseFromString(s, 'image/svg+xml').documentElement,
  )
  const height = Math.max(a.viewBox.baseVal.height, b.viewBox.baseVal.height)
  const widths = [a, b].map((v) =>
    Math.round((v.viewBox.baseVal.width * height) / v.viewBox.baseVal.height),
  )
  const frames = [render.svg, render.plan].map(
    (svg, i) =>
      `<image x="${i ? widths[0] : 0}" width="${widths[i]}" height="${height}" href="data:image/svg+xml;base64,${btoa(unescape(encodeURIComponent(svg)))}"/>`,
  )
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${widths[0] + widths[1]}" height="${height}">${frames.join('')}</svg>`
}
el('svg').onclick = () =>
  download(new Blob([drawing()], { type: 'image/svg+xml' }), slug + '-' + mode + '.svg')
el('png').onclick = async () => {
  const name = slug + '-' + mode + '.png'
  const img = new Image()
  img.src = URL.createObjectURL(new Blob([drawing()], { type: 'image/svg+xml' }))
  try {
    await img.decode()
    const c = document.createElement('canvas')
    const scale = Math.min(2, 5000 / Math.max(img.width, img.height))
    c.width = img.width * scale
    c.height = img.height * scale
    c.getContext('2d').drawImage(img, 0, 0, c.width, c.height)
    c.toBlob((b) => (b ? download(b, name) : status('Could not encode PNG.', true)))
  } catch {
    status('Could not export PNG. Try SVG.', true)
  } finally {
    URL.revokeObjectURL(img.src)
  }
}
controls()
fetch('start.isotopo.json')
  .then((r) => r.json())
  .then((p) => submit(p, null, 'start'))
  .catch(() => fail('Could not load project. Reload to retry.'))
