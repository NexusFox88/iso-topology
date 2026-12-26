import { createWorkerEngine } from './worker.js'

const namespace = 'http://www.w3.org/2000/svg'
const controls = `<style>
:host{display:block;color:var(--iso-text,#253346);background:var(--iso-surface,#fff);font:14px/1.5 system-ui,sans-serif;contain:content}
*{box-sizing:border-box}
[hidden]{display:none!important}
header,footer{display:flex;flex-wrap:wrap;gap:6px;align-items:center;padding:9px 12px}
header{border-bottom:1px solid #8493a344}
:host([compact]) header{display:none}
button,select{border:0;color:inherit;background:transparent;font:inherit;padding:6px 9px;border-radius:2px;cursor:pointer}
select{max-width:140px;min-width:0;border:1px solid #8493a366}option{color:CanvasText;background:Canvas}
button:hover{background:#819ab428}button[aria-pressed=true]{background:var(--iso-selected,#253346);color:var(--iso-surface,#fff)}
:focus-visible{outline:2px solid #397ee5;outline-offset:2px}
.zoom{display:flex;gap:3px;align-items:center;margin-left:auto}.zoom button{min-width:32px}
main{height:var(--iso-height,clamp(310px,52vw,610px));overflow:hidden;touch-action:none;position:relative;background:var(--iso-paper,#f4f5f2);cursor:grab}
main:active{cursor:grabbing}section,svg,img{position:absolute;inset:0;width:100%;height:100%;object-fit:contain}
polygon{fill:transparent;pointer-events:all;cursor:pointer}
svg rect{fill:none;stroke:var(--iso-focus,#075dab);vector-effect:non-scaling-stroke;stroke-width:1.5;pointer-events:none}
footer{border-top:1px solid #8493a344;justify-content:space-between;overflow-wrap:anywhere;font-size:13px}
::slotted(img){max-width:100%;height:auto}
@media(prefers-color-scheme:dark){:host{color:var(--iso-text,#dce3eb);background:var(--iso-surface,#191c21)}button[aria-pressed=true]{color:#142132;background:var(--iso-selected,#c2d3ea)}}
</style><header>
<button data-view="iso">Isometric</button><button data-view="top">Plan</button>
<select aria-label="Inspect node"><option value="">Inspect node</option></select>
<div class="zoom"><button data-z="-1" aria-label="Zoom out">−</button><button data-z="0">Fit</button><button data-z="1" aria-label="Zoom in">+</button></div>
</header><slot></slot>
<main tabindex="0" aria-label="Diagram. Use arrow keys to pan, plus or minus to zoom, zero to fit." hidden>
<section><img alt=""><svg xmlns="http://www.w3.org/2000/svg" aria-hidden="true"></svg></section>
</main><footer><span role="status"></span><button hidden>Retry</button></footer>`

// Define explicitly so an SSR application can import this module without a DOM.
export function defineIsoDiagram(tag = 'iso-diagram') {
  if (customElements.get(tag)) return customElements.get(tag)
  class IsoViewer extends HTMLElement {
    static observedAttributes = ['src', 'assets', 'projection', 'format', 'defer']
    constructor() {
      super()
      const shadow = this.attachShadow({ mode: 'open' })
      shadow.innerHTML = controls
      this.el = (name) => shadow.querySelector(name)
      this.scale = 1
      this.x = this.y = 0
      this.selected = ''
      this.el('select').onchange = (e) => this.select(e.target.value, true)
      for (const btn of shadow.querySelectorAll('[data-view]'))
        btn.onclick = () => {
          const view = btn.dataset.view
          const event = new CustomEvent('projectionrequest', { detail: { view }, cancelable: true })
          if (this.dispatchEvent(event)) this.setAttribute('projection', view)
        }
      for (const btn of shadow.querySelectorAll('[data-z]'))
        btn.onclick = () => this.zoom(+btn.dataset.z)
      this.el('footer button').onclick = () => {
        if (this.busy) {
          this.abort?.abort()
          this.engine?.dispose()
          this.engine = null
          this.idle('Loading cancelled.')
        } else {
          this.started = true
          this.update(true)
        }
      }
      const area = this.el('main')
      area.onkeydown = (e) => {
        const key = e.key
        if (['+', '=', '-', '0'].includes(key)) this.zoom(key === '0' ? 0 : key === '-' ? -1 : 1)
        else if (key.startsWith('Arrow')) {
          this.x += key === 'ArrowRight' ? -30 : key === 'ArrowLeft' ? 30 : 0
          this.y += key === 'ArrowDown' ? -30 : key === 'ArrowUp' ? 30 : 0
          this.transform()
        } else return
        e.preventDefault()
      }
      area.onpointerdown = (e) => {
        if (e.button !== 0) return
        area.setPointerCapture(e.pointerId)
        this.drag = {
          id: e.pointerId,
          x: e.clientX,
          y: e.clientY,
          left: this.x,
          top: this.y,
          node: e.target.dataset.id,
        }
      }
      area.onpointermove = (e) => {
        const d = this.drag
        if (!d || d.id !== e.pointerId) return
        if (Math.hypot(e.clientX - d.x, e.clientY - d.y) > 4) d.moved = true
        if (d.moved && d.node && this.hasAttribute('movable')) {
          const polygon = [...this.el('svg').querySelectorAll('polygon')].filter(
            (p) => p.dataset.id === d.node,
          )
          const inverse = this.el('svg').getScreenCTM()?.inverse()
          if (!inverse) return
          const a = new DOMPoint(d.x, d.y).matrixTransform(inverse)
          const b = new DOMPoint(e.clientX, e.clientY).matrixTransform(inverse)
          const dx = b.x - a.x,
            dy = b.y - a.y
          d.move = this.view === 'top' ? [dx, dy] : [dy + dx / Math.sqrt(3), dy - dx / Math.sqrt(3)]
          for (const p of polygon) {
            p.setAttribute('transform', 'translate(' + dx + ' ' + dy + ')')
            p.style.fill = 'var(--iso-ghost,#2871bc40)'
          }
          d.reset = () => {
            for (const p of polygon) {
              p.removeAttribute('transform')
              p.style.removeProperty('fill')
            }
          }
        } else if (d.moved) {
          this.x = d.left + e.clientX - d.x
          this.y = d.top + e.clientY - d.y
          this.transform()
        }
      }
      area.onpointerup = (e) => {
        if (this.drag?.id !== e.pointerId) return
        const d = this.drag
        d.reset?.()
        if (d.move) {
          this.dispatchEvent(
            new CustomEvent('nodemove', { detail: { id: d.node, dwx: d.move[0], dwy: d.move[1] } }),
          )
        } else if (!d.moved) this.select(d.node ?? '')
        this.drag = null
      }
      area.onlostpointercapture = area.onpointercancel = () => {
        this.drag?.reset?.()
        this.drag = null
      }
    }
    connectedCallback() {
      this.mounted = true
      if (!this.hasAttribute('controlled')) this.update(true)
    }
    disconnectedCallback() {
      this.mounted = false
      this.abort?.abort()
      this.engine?.dispose()
      this.engine = null
      this.release()
    }
    release() {
      if (this.picture) URL.revokeObjectURL(this.picture)
      this.picture = null
    }
    attributeChangedCallback(name, old, value) {
      if (!this.hasAttribute('controlled') && this.mounted && value !== old)
        this.update(name !== 'projection')
    }
    set source(value) {
      this.local = value
      if (this.mounted) this.update(true)
    }
    get source() {
      return this.local
    }
    get viewport() {
      const rect = this.el('main').getBoundingClientRect()
      return { x: this.x / (rect.width || 1), y: this.y / (rect.height || 1), scale: this.scale }
    }
    set viewport({ x, y, scale }) {
      if (![x, y, scale].every(Number.isFinite)) return
      const rect = this.el('main').getBoundingClientRect()
      this.x = x * rect.width
      this.y = y * rect.height
      this.scale = Math.min(8, Math.max(0.4, scale))
      this.transform(false)
    }
    transform(notify = true) {
      this.el('svg rect')?.style.setProperty('stroke-width', String(1.5 / this.scale))
      this.el('section').style.transform =
        'translate(' + this.x + 'px,' + this.y + 'px) scale(' + this.scale + ')'
      if (notify && this.hasAttribute('compact'))
        this.dispatchEvent(new CustomEvent('viewportchange', { detail: this.viewport }))
    }
    zoom(n) {
      if (!n) {
        this.x = this.y = 0
        this.scale = 1
      } else this.scale = Math.min(8, Math.max(0.4, this.scale * (n > 0 ? 1.3 : 1 / 1.3)))
      this.transform()
    }
    select(id, focus = false) {
      const model = this.result?.model ?? []
      if (!this.result) return
      const node = model.find((n) => n.id === id)
      this.selected = node?.id ?? ''
      this.el('select').value = this.selected
      const shapes = [...this.shadowRoot.querySelectorAll('polygon')]
      this.el('svg rect')?.remove()
      const selected = shapes.filter((p) => p.dataset.id === this.selected)
      if (selected.length) {
        const boxes = selected.map((shape) => shape.getBBox())
        const left = Math.min(...boxes.map((b) => b.x)),
          top = Math.min(...boxes.map((b) => b.y))
        const right = Math.max(...boxes.map((b) => b.x + b.width)),
          bottom = Math.max(...boxes.map((b) => b.y + b.height))
        const border = document.createElementNS(namespace, 'rect')
        for (const [key, value] of Object.entries({
          x: left - 12,
          y: top - 12,
          width: right - left + 24,
          height: bottom - top + 24,
        }))
          border.setAttribute(key, value)
        this.el('svg').append(border)
      }
      const edges = (this.result.connections ?? []).filter(
        (e) => e.from === node?.id || e.to === node?.id,
      )
      if (focus && selected.length) {
        this.zoom(0)
        // Frame the selected device with its peers so a reader can follow a cable.
        const peers = new Set([this.selected, ...edges.flatMap((e) => [e.from, e.to])])
        const bounds = shapes
          .filter((p) => peers.has(p.dataset.id))
          .map((p) => p.getBoundingClientRect())
        const a = this.el('main').getBoundingClientRect()
        const x1 = Math.min(...bounds.map((b) => b.left)),
          x2 = Math.max(...bounds.map((b) => b.right))
        const y1 = Math.min(...bounds.map((b) => b.top)),
          y2 = Math.max(...bounds.map((b) => b.bottom))
        this.scale = Math.min(
          2.5,
          (0.82 * a.width) / (x2 - x1 || 1),
          (0.82 * a.height) / (y2 - y1 || 1),
        )
        this.scale = Math.max(1, this.scale)
        this.x = (a.left + a.width / 2 - (x1 + x2) / 2) * this.scale
        this.y = (a.top + a.height / 2 - (y1 + y2) / 2) * this.scale
        this.transform()
      }
      const label = (id) => this.result.labels?.[id] ?? id
      const links = edges.map(
        (e) => label(e.from) + ' → ' + label(e.to) + (e.label ? ' (' + e.label + ')' : ''),
      )
      this.el('[role=status]').textContent = node
        ? label(node.id) + ' · ' + (links.join('  /  ') || 'No connections')
        : this.result.nodes.length + ' nodes · ' + (this.view === 'iso' ? 'Isometric' : 'Plan')
      this.dispatchEvent(new CustomEvent('selectionchange', { detail: { id: this.selected } }))
    }
    show(result, view) {
      this.drag?.reset?.()
      this.drag = null
      this.el('header').hidden = false
      this.el('footer button').hidden = true
      for (const b of this.shadowRoot.querySelectorAll('[data-view]'))
        b.setAttribute('aria-pressed', b.dataset.view === view)
      const svg = this.el('svg')
      // No diagram markup is injected. Only the numeric, renderer-owned
      // polygons become pointer targets, even for overlapping 2.5D slabs.
      const head = result.svg.slice(0, result.svg.indexOf('>') + 1)
      const attr = (name) => head.match(new RegExp(' ' + name + '="([^"]+)"'))?.[1]
      const tx = Number(attr('data-scene-tx') ?? 0),
        ty = Number(attr('data-scene-ty') ?? 0)
      svg.setAttribute('viewBox', attr('viewBox'))
      svg.replaceChildren()
      for (const part of result.model ?? [])
        for (const points of part.selectionRegions ?? []) {
          const shape = document.createElementNS(namespace, 'polygon')
          shape.dataset.id = part.id
          shape.setAttribute('points', points.map(([x, y]) => x + tx + ',' + (y + ty)).join(' '))
          svg.append(shape)
        }
      this.release()
      this.picture = URL.createObjectURL(new Blob([result.svg], { type: 'image/svg+xml' }))
      const img = this.el('img')
      img.src = this.picture
      img.alt = this.getAttribute('alt') || 'Architecture with ' + result.nodes.join(', ')
      this.result = result
      this.view = view
      this.el('slot').hidden = true
      this.el('main').hidden = false
      this.el('select').replaceChildren(
        new Option('Inspect node', ''),
        ...result.nodes.map(
          (id) => new Option(result.labels?.[id] ? result.labels[id] + ' · ' + id : id, id),
        ),
      )
      this.zoom(0)
      this.select(this.selected, !!this.selected)
      this.dispatchEvent(new CustomEvent('rendered', { detail: { view, nodes: result.nodes } }))
    }
    idle(message, button = 'Retry') {
      this.busy = false
      this.el('main').hidden = true
      this.el('slot').hidden = false
      this.el('[role=status]').textContent = message
      this.el('footer button').textContent = button
      this.el('footer button').hidden = false
      this.el('header').hidden = true
    }
    async update(reset = false) {
      this.abort?.abort()
      const signal = (this.abort = new AbortController()).signal
      const view = this.getAttribute('projection') || 'iso'
      for (const b of this.shadowRoot.querySelectorAll('[data-view]'))
        b.setAttribute('aria-pressed', b.dataset.view === view)
      if (reset) {
        this.cache = new Map()
        this.input = null
        this.result = undefined
        this.release()
        this.el('select').replaceChildren(new Option('Inspect node', ''))
        this.el('main').hidden = true
        this.el('slot').hidden = false
        this.selected = ''
      }
      if (this.hasAttribute('defer') && !this.started) {
        this.idle('Static preview', 'Explore diagram')
        return
      }
      this.busy = true
      this.el('header').hidden = false
      this.el('footer button').hidden = false
      this.el('footer button').textContent = 'Cancel'
      this.el('[role=status]').textContent = 'Preparing diagram…'
      try {
        const url = new URL(this.getAttribute('assets') || './', document.baseURI)
        if (url.origin !== location.origin) throw Error('Serve the renderer from this site.')
        if (!this.engine || this.assetBase !== url.href) {
          this.engine?.dispose()
          this.engine = createWorkerEngine({ assets: url.href })
          this.assetBase = url.href
        }
        if (!this.input) {
          let text = this.local
          if (text === undefined) {
            if (!this.hasAttribute('src')) throw Error('Choose a diagram.')
            const src = new URL(this.getAttribute('src'), document.baseURI)
            if (src.origin !== location.origin) throw Error('Use a local project URL.')
            const response = await fetch(src, { signal, mode: 'same-origin', redirect: 'error' })
            if (!response.ok) throw Error('Cannot open project (' + response.status + ').')
            if (Number(response.headers.get('content-length')) > 2097152)
              throw Error('Use the CLI for files above 2 MiB.')
            const reader = response.body.getReader()
            const decoder = new TextDecoder('utf-8', { fatal: true })
            let size = 0
            text = ''
            try {
              while (true) {
                const { done, value } = await reader.read()
                if (done) break
                size += value.byteLength
                if (size > 2097152) throw Error('Use the CLI for files above 2 MiB.')
                text += decoder.decode(value, { stream: true })
              }
              text += decoder.decode()
            } finally {
              await reader.cancel()
            }
          }
          if (signal.aborted) return
          this.input = this.engine.open(text, { format: this.getAttribute('format') || 'project' })
        }
        const result =
          this.cache.get(view) ??
          (await this.engine.render(this.input, { projection: view, signal }))
        if (!signal.aborted) {
          this.busy = false
          this.el('footer button').hidden = true
          this.cache.set(view, result)
          this.show(result, view)
        }
      } catch (error) {
        if (signal.aborted) return
        this.idle(error.message)
        this.dispatchEvent(new CustomEvent('diagramerror', { detail: { message: error.message } }))
      }
    }
  }
  customElements.define(tag, IsoViewer)
  return IsoViewer
}
