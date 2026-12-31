import { createWorkerEngine } from './sdk/worker.js'
import { graph, arrange, project, upstream } from './graph.js'

const markup = `
<style>
:host{display:block;color:var(--lumo-body-text-color,#172F4F);font:15px/1.5 system-ui,sans-serif;padding:20px;box-sizing:border-box;container-type:inline-size}
*{box-sizing:border-box}
header,nav,footer,section{display:flex;gap:10px;align-items:center;flex-wrap:wrap}
header{margin-bottom:16px}
h2{font-size:19px;line-height:1.35;margin:0 auto 0 0;font-weight:640}
button,select{font:inherit;color:inherit;background:transparent;cursor:pointer;padding:6px 12px;border-radius:4px;border:1px solid #8296ac80}
option{color:#122f53;background:white}
button:disabled{cursor:wait;opacity:.4}
button:hover:not(:disabled),button[aria-pressed=true]{background:#1564ad18;border-color:#498BC7}
button[aria-pressed=true]{color:white;background:#115ea7}
button[aria-pressed=true]:hover{color:white;background:#094783}
figure{margin:0;display:grid;place-items:center;min-height:320px;background:#F8FBFF;border:1px solid #859db44d}
svg{display:block;width:100%;height:clamp(360px,56vh,720px)}
[data-part-id],[data-connector],[data-connector-label],.hit{cursor:pointer}
[data-part-id]:hover{filter:brightness(.93)}
svg text{font-family:system-ui,sans-serif}
.dim{opacity:.35}
[data-connector-label].dim{opacity:1}
[data-connector-label].dim text{fill:#637F95}
.hit{stroke:transparent;stroke-width:15;fill:none;pointer-events:stroke}
section{margin:16px 0}
section span{font-size:14px}
footer{margin-top:12px;font-size:13px;opacity:.88}
output{margin-right:auto}
#list{display:flex;flex-wrap:wrap;gap:7px}
#list button{font-size:14px;text-align:left}
#clear{margin-left:auto}
#note{font-weight:550}
select{max-width:100%}
@container(max-width:700px){h2{width:100%}svg{height:360px}header,nav,section{gap:6px}button,select{padding:6px 9px;font-size:14px}}
</style>
<header><h2>Component map</h2>
<nav aria-label="Projection">
<button id="top" aria-pressed="true">Flat</button><button id="iso" aria-pressed="false">Isometric</button></nav>
<input type="file" id="file" accept=".json,application/json" hidden>
<button id="open">Open snapshot</button><button id="live" hidden>Back to app</button>
<button id="save" disabled>Save project ↓</button></header>
<div id="note" role="alert"></div>
<figure aria-label="Component dependencies"></figure>
<footer><output role="status"></output><span id="delta"></span></footer>
<section><label for="start">Trace back from</label><select id="start"></select>
<span id="summary" aria-live="polite"></span><button id="clear">Clear</button></section>
<div id="list" aria-label="Relationships"></div>`

function download(source) {
  const a = document.createElement('a')
  a.download = 'components.isotopo.json'
  a.href = URL.createObjectURL(new Blob([source], { type: 'application/json' }))
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 30000)
}

export class ComponentMap extends HTMLElement {
  constructor() {
    super()
    this.attachShadow({ mode: 'open' })
    this.$ = (sel) => this.shadowRoot.querySelector(sel)
    this.generation = 0
  }

  mount(raw) {
    this.shadowRoot.innerHTML = markup
    this.engine = createWorkerEngine({ assets: new URL('./sdk/', import.meta.url), timeout: 20000 })
    const $ = this.$
    $('#save').onclick = () => download(this.current.file)
    $('#open').onclick = () => $('#file').click()
    $('#live').onclick = () => this.draw(this.latest, false)
    $('#file').onchange = () => {
      const f = $('#file').files[0]
      $('#file').value = ''
      if (f)
        this.draw(async () => {
          if (f.size > 2097152) throw Error('Choose a file smaller than 2 MiB.')
          return JSON.parse(await f.text())
        }, true)
    }
    for (const p of ['top', 'iso'])
      $('#' + p).onclick = () => this.draw(this.current.raw, this.current.snapshot, p)
    $('#start').onchange = () => this.choose($('#start').value)
    $('#clear').onclick = () => this.choose('')
    this.shadowRoot.onkeydown = (e) => {
      if (e.key === 'Escape') this.choose('')
    }
    this.refresh(raw)
  }

  refresh(raw) {
    this.latest = raw
    if (!this.current?.snapshot) this.draw(raw, false)
  }

  disconnectedCallback() {
    ++this.generation
    this.engine?.dispose()
    this.current = undefined
  }

  notice(message) {
    this.$('#note').textContent = message
  }

  async draw(input, snapshot, projection = this.current?.projection || 'top') {
    const $ = this.$,
      request = ++this.generation
    this.notice('')
    for (const id of ['#top', '#iso', '#save']) $(id).disabled = true
    $('output').textContent = 'Reading components…'
    try {
      const raw = typeof input === 'function' ? await input() : input
      const model = await graph(raw)
      if (request !== this.generation) return
      const last = this.current
      const same = last && last.snapshot === snapshot && (!snapshot || raw === last.raw)
      const pos = arrange(model, same ? last.pos : null)
      const file = project(model, pos)
      const { svg } = await this.engine.render(this.engine.open(file), { projection })
      if (request !== this.generation) return
      const scene = new DOMParser().parseFromString(svg, 'image/svg+xml').documentElement
      if (scene.localName !== 'svg' || scene.querySelector('script,foreignObject'))
        throw Error('Invalid diagram.')
      const nodes = new Map(model.nodes.map((n) => [n.id, n]))
      const links = new Map(model.edges.map((e) => [e.id, e]))
      const objects = [...nodes.keys(), ...links.keys()]
      const added = same ? objects.filter((id) => !last.objects.includes(id)).length : 0
      const removed = same ? last.objects.filter((id) => !objects.includes(id)).length : 0
      this.current = { raw, snapshot, model, nodes, links, pos, file, projection, objects }
      this.install(scene)
      $('#start').replaceChildren(new Option('Choose a component', ''))
      for (const n of [...nodes.values()].sort((a, b) => a.name.localeCompare(b.name)))
        $('#start').add(new Option(n.name, n.id))
      this.choose(same ? last.selection : '')
      for (const p of ['top', 'iso']) $('#' + p).setAttribute('aria-pressed', String(p === projection))
      $('h2').textContent = snapshot ? 'Architecture snapshot' : 'CDI dependencies'
      $('#live').hidden = !snapshot
      const omitted =
        Number.isInteger(raw.omitted) && raw.omitted > 0
          ? ' · ' + raw.omitted + ' injections outside scope'
          : ''
      $('output').textContent =
        nodes.size +
        ' components · ' +
        links.size +
        ' relationships' +
        omitted +
        ' · No runtime traffic data'
      if (!same) $('#delta').textContent = ''
      else if (added || removed) $('#delta').textContent = added + ' added · ' + removed + ' removed'
    } catch (err) {
      if (request !== this.generation) return
      this.notice(
        (this.current ? 'Showing the previous map. ' : '') +
          (err instanceof SyntaxError ? 'Invalid JSON.' : err.message),
      )
      $('output').textContent = 'Could not load this map.'
    } finally {
      if (request === this.generation)
        for (const id of ['#top', '#iso', '#save']) $(id).disabled = !this.current
    }
  }

  install(scene) {
    const { model } = this.current
    this.groups = new Map()
    for (const el of scene.querySelectorAll('[data-part-id]')) {
      const id = el.dataset.partId
      this.groups.set(id, [el])
      el.onclick = () => this.choose(id)
    }
    const heads = scene.querySelectorAll('[data-layer="connector-overlay"] > polygon')
    for (const path of scene.querySelectorAll('path[data-connector]')) {
      const i = Number(path.dataset.connector)
      const id = model.edges[i].id
      const label = scene.querySelector('[data-connector-label="' + i + '"]')
      const hit = document.createElementNS(scene.namespaceURI, 'path')
      hit.setAttribute('class', 'hit')
      hit.setAttribute('d', path.getAttribute('d'))
      path.after(hit)
      const group = [path, hit, label, heads[i]].filter(Boolean)
      this.groups.set(id, group)
      for (const el of group) el.onclick = () => this.choose(id)
    }
    this.$('figure').replaceChildren(scene)
  }

  choose(id) {
    if (!this.current) return
    const { model, nodes, links } = this.current
    const link = links.get(id)
    const tracing = nodes.has(id)
    const active = tracing
      ? upstream(model, id)
      : link
        ? { nodes: new Set([link.from, link.to]), links: new Set([id]) }
        : null
    this.current.selection = active ? id : ''
    this.$('#start').value = tracing ? id : ''
    this.$('#summary').textContent = tracing
      ? active.nodes.size - 1 + ' upstream components'
      : link
        ? link.kind
        : 'Select an arrow to isolate a dependency.'
    for (const [key, elements] of this.groups)
      for (const el of elements)
        el.classList.toggle('dim', Boolean(active && !active.nodes.has(key) && !active.links.has(key)))
    const list = this.$('#list')
    list.replaceChildren()
    for (const e of model.edges) {
      if (tracing && !active.links.has(e.id)) continue
      const button = document.createElement('button')
      button.textContent =
        nodes.get(e.from).name +
        ' → ' +
        nodes.get(e.to).name +
        ' · ' +
        e.kind +
        (e.label ? ' ' + e.label : '')
      button.setAttribute('aria-pressed', String(e === link))
      button.onclick = () => this.choose(e === link ? '' : e.id)
      list.append(button)
    }
  }
}
