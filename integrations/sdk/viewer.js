import { nodeTargets } from './targets.js'
import { DiagramError } from './index.js'
import { createWorkerEngine } from './worker.js'

const namespace = 'http://www.w3.org/2000/svg'
const loadingStages = {
  'loading-lite': 'Loading renderer…',
  'loading-full': 'Loading advanced layout…',
  downloaded: 'Starting renderer…',
  ready: 'Drawing diagram…',
}
function icon(d) {
  return '<svg class="symbol" aria-hidden="true" viewBox="0 0 24 24"><path d="' + d + '"/></svg>'
}
const controls = `<style>
:host{display:block;color:var(--iso-text,#253346);background:var(--iso-surface,#fff);font:var(--iso-font, 14px/1.45 -apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif);contain:content;container-type:inline-size}
*{box-sizing:border-box}
[hidden]{display:none!important}
header,footer,.zoom,button,.views{display:flex;align-items:center}
header,footer{padding:9px 12px;gap:10px;flex-wrap:wrap}
header{background:var(--iso-surface,transparent)}
:host([compact]) header,:host([compact]) footer:has(button[hidden]){display:none}
button,select{font:inherit;font-size:13px;color:inherit;background:none;border:0;cursor:pointer;min-height:34px;border-radius:0}
button{gap:6px;justify-content:center;padding:4px 9px;white-space:nowrap;font-weight:500}
.symbol{height:17px;width:17px;fill:none;stroke:currentColor;stroke-width:1.7;stroke-linejoin:round;stroke-linecap:round;position:static}
button:hover,select:hover{background:#8394a423}
button[aria-pressed=true]{background:var(--iso-active, #879cbf26);font-weight:650}
.views{gap:2px}
select{min-width:0;max-width:165px;padding:0 6px;text-overflow:ellipsis}
option{color:CanvasText;background:Canvas}
:focus-visible{outline:2px solid var(--iso-focus,#2a81de);outline-offset:-2px}
.zoom{gap:1px;margin-left:auto}.zoom button{min-width:34px;padding:4px}
@container(max-width:540px){header{gap:4px;padding:6px}select{order:3;max-width:none;flex:1 0 100%}button{padding:4px 6px}}
@container(max-width:330px){.views .symbol{display:none}.zoom button{min-width:30px}}
main{height:var(--iso-height,clamp(310px,52vw,610px));overflow:hidden;touch-action:none;position:relative;background:var(--iso-paper,#f4f5f2);cursor:grab}
main:active{cursor:grabbing}section,section svg,img{position:absolute;inset:0;width:100%;height:100%;object-fit:contain}
:host([wires]) footer{display:none}.wire-hit{fill:none;stroke:transparent;stroke-linecap:round;stroke-width:16px;vector-effect:non-scaling-stroke;pointer-events:stroke;cursor:pointer}
.wire-hit:hover,.wire-hit.active{stroke:#1068c626;stroke-width:11px}
.wire-hit.active{stroke:#155fa931}@media(pointer:coarse){.wire-hit{stroke-width:24px}}
:host([follow]) :is(button,select){min-width:44px;min-height:44px}
:host([follow]) select{flex:1 1 160px;max-width:none}
:host([follow]) .wire-hit.active{stroke:var(--iso-trace,#388cff80);stroke-width:6px}
@container(max-width:540px){:host([follow]) select{flex-basis:100%}}
polygon:hover{fill:#0b78cd17}
polygon{fill:transparent;pointer-events:all;cursor:pointer}
svg rect{fill:#216aa609;stroke:var(--iso-focus,#075dab);vector-effect:non-scaling-stroke;stroke-width:1.5;pointer-events:none}
footer{justify-content:space-between;overflow-wrap:anywhere;font-size:13px}
footer [role=status]{flex:1;min-width:0}
details{font-size:13px;padding:0 12px 10px;overflow-wrap:anywhere}
summary{cursor:pointer;width:fit-content;line-height:32px;font-weight:550}
details p{margin:4px 0}
details code{font-size:13px}
details .command{display:block;background:#8394a418;padding:10px;margin:8px 0;user-select:all}
::slotted(img){max-width:100%;height:auto}
@media(prefers-color-scheme:dark){:host{color:var(--iso-text,#dce3eb);background:var(--iso-surface,#191c21)}button[aria-pressed=true]{background:var(--iso-active,#98b1d525)}}
</style><header>
<div class="views" role="group" aria-label="Diagram view">
<button data-view="iso" title="Show depth and layers">${icon('M12 2 22 7.5V17L12 22 2 17V7.5Z M2 7.5 12 13 22 7.5 M12 13V22')}Isometric</button>
<button data-view="top" title="Trace connections from above">${icon('M3 3H10V10H3Z M14 14H21V21H14Z M6.5 10V17.5H14 M10 6.5H17.5V14')}Plan</button></div>
<select aria-label="Inspect node"><option value="">Find a device</option></select>
<div class="zoom"><button data-z="-1" title="Zoom out (−)" aria-label="Zoom out">${icon('M5 12H19')}</button><button data-z="0" title="Fit entire diagram (0)" aria-label="Fit">${icon('M3 9V3H9 M15 3H21V9 M21 15V21H15 M9 21H3V15 M8 9H16V15H8Z')}</button><button data-z="1" title="Zoom in (+)" aria-label="Zoom in">${icon('M5 12H19 M12 5V19')}</button></div>
</header><slot></slot>
<main tabindex="0" aria-label="Diagram. Use arrow keys to pan, plus or minus to zoom, zero to fit." hidden>
<section><img alt=""><svg xmlns="http://www.w3.org/2000/svg" aria-hidden="true"></svg></section>
</main><footer><span role="status"></span><button hidden>Retry</button></footer>
<details hidden><summary>Render locally with the CLI</summary>
<p>In an empty folder, save a copy as <code class="filename"></code>.</p>
<code class="command"></code>
<p>Open <code>preview/topology.svg</code> to see the diagram.</p>
</details>`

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
          this.stopLoading()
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
          wire: e.target.dataset.wire,
        }
      }
      area.onpointermove = (e) => {
        const d = this.drag
        if (!d || d.id !== e.pointerId) return
        if (Math.hypot(e.clientX - d.x, e.clientY - d.y) > 4) d.moved = true
        if (d.moved && d.node && this.hasAttribute('movable')) {
          const polygon = [...this.el('section svg').querySelectorAll('polygon')].filter(
            (p) => p.dataset.id === d.node,
          )
          const inverse = this.el('section svg').getScreenCTM()?.inverse()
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
        } else if (!d.moved && d.wire !== undefined) {
          if (this.hasAttribute('follow')) this.followConnection(Number(d.wire))
          this.dispatchEvent(new CustomEvent('wireselect', { detail: { index: Number(d.wire) } }))
        } else if (!d.moved) {
          this.select(d.node ?? '')
          if (!d.node) this.dispatchEvent(new CustomEvent('clearitem'))
        }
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
      this.stopLoading()
      this.release()
    }
    stopLoading() {
      this.abort?.abort()
      this.engine?.dispose()
      this.engine = null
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
      this.el('section svg rect')?.style.setProperty('stroke-width', String(1.5 / this.scale))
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
    followConnection(index) {
      const list = this.el('.connections')
      if (!list) return
      const path = [...this.shadowRoot.querySelectorAll('.wire-hit')].find(
        (p) => p.dataset.wire === String(index),
      )
      const link = this.result?.connections?.find((e) => e.index === index)
      const original = this.savedViewport ?? this.viewport
      this.select('')
      if (!path || !link) {
        this.viewport = original
        return
      }
      this.savedViewport = original
      this.traced = link
      path.classList.add('active')
      list.value = String(index)
      this.el('[role=status]').textContent = list.selectedOptions[0]?.textContent ?? ''
      this.zoom(0)
      const r = path.getBoundingClientRect(), a = this.el('main').getBoundingClientRect()
      this.scale = Math.max(1, Math.min(3, a.width / (r.width + 90), a.height / (r.height + 90)))
      this.x = (a.left + a.width / 2 - r.left - r.width / 2) * this.scale
      this.y = (a.top + a.height / 2 - r.top - r.height / 2) * this.scale
      this.transform()
    }
    select(id, focus = false) {
      if (this.traced) {
        this.traced = this.savedViewport = null
        this.el('.wire-hit.active')?.classList.remove('active')
        if (this.el('.connections')) this.el('.connections').value = ''
      }
      const model = this.result?.model ?? []
      if (!this.result) return
      const node = model.find((n) => n.id === id)
      this.selected = node?.id ?? ''
      this.el('select').value = this.selected
      const shapes = [...this.shadowRoot.querySelectorAll('polygon')]
      this.el('section svg rect')?.remove()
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
        this.el('section svg').append(border)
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
      const svg = this.el('section svg')
      // No diagram markup is injected. Only the numeric, renderer-owned
      // polygons and paths become pointer targets, even for overlapping 2.5D slabs.
      const { viewBox, faces } = nodeTargets(result)
      svg.setAttribute('viewBox', viewBox)
      svg.replaceChildren()
      // Hit test the actual routed centerline behind device faces. Only copy
      // path coordinates, never source markup or arbitrary SVG attributes.
      if (this.hasAttribute('wires') || this.hasAttribute('follow')) {
        for (const [tag, index] of result.svg.matchAll(
          /<path [^>]*data-connector="(\d+)"[^>]*>/g,
        )) {
          const d = tag.match(/ d="([^"]+)"/)?.[1]
          if (!d || !/^[MmLlCcSsQqTtAaVvHhZzEe0-9., +\-]+$/.test(d)) continue
          const hit = document.createElementNS(namespace, 'path')
          hit.setAttribute('d', d)
          hit.setAttribute('class', 'wire-hit')
          hit.dataset.wire = index
          svg.append(hit)
        }
      }
      for (const { id, points } of faces) {
        const shape = document.createElementNS(namespace, 'polygon')
        shape.dataset.id = id
        shape.setAttribute('points', points)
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
        new Option('Find a device', ''),
        ...result.nodes.map(
          (id) => new Option(result.labels?.[id] ? result.labels[id] + ' · ' + id : id, id),
        ),
      )
      const previous = this.traced
      const saved = this.savedViewport
      if (this.hasAttribute('follow')) {
        const list = this.el('.connections') ?? document.createElement('select')
        list.className = 'connections'
        list.setAttribute('aria-label', 'Follow a connection')
        list.onchange = () => this.followConnection(list.value === '' ? null : Number(list.value))
        const options = [new Option('Follow a connection', '')]
        const visible = new Set([...svg.querySelectorAll('.wire-hit')].map((p) => Number(p.dataset.wire)))
        const label = (id) => result.labels?.[id] ?? id
        for (const e of result.connections ?? []) {
          if (!visible.has(e.index)) continue
          const pair = label(e.from) + ' → ' + label(e.to)
          options.push(new Option(pair + (e.label ? ' · ' + e.label : ''), e.index))
        }
        list.replaceChildren(...options)
        list.hidden = options.length === 1
        if (!list.parentNode) this.el('select').after(list)
      } else this.el('.connections')?.remove()
      this.zoom(0)
      this.select(this.selected, !!this.selected && !this.hasAttribute('wires'))
      if (previous && result.connections?.some((e) =>
        ['index', 'from', 'to', 'fromRef', 'toRef', 'label'].every((k) => e[k] === previous[k])
      )) {
        this.savedViewport = saved
        this.followConnection(previous.index)
      }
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
    offerCLI(view) {
      const format = this.getAttribute('format') || 'project'
      if (!['project', 'yaml', 'json'].includes(format) || !['top', 'iso'].includes(view)) return
      const suffix = format === 'project' ? 'isotopo.json' : format
      // A project URL may include a private query or shell metacharacters.
      const filename = 'diagram.' + suffix
      this.el('.filename').textContent = filename
      this.el('.command').textContent = `isotopo render --projection ${view} ${filename} preview`
      this.el('details').hidden = false
    }
    failed(message, oversized = false) {
      this.idle(message, oversized ? 'Reload file' : 'Retry')
      if (oversized) {
        this.el('details').open = true
        // Only a URL can provide a different file on the next attempt.
        this.el('footer button').hidden = this.local !== undefined
      }
      this.dispatchEvent(new CustomEvent('diagramerror', { detail: { message } }))
    }
    async update(reset = false) {
      this.abort?.abort()
      const signal = (this.abort = new AbortController()).signal
      const view = this.getAttribute('projection') || 'iso'
      for (const b of this.shadowRoot.querySelectorAll('[data-view]'))
        b.setAttribute('aria-pressed', b.dataset.view === view)
      const help = this.el('details')
      help.hidden = true
      help.open = false
      if (reset) {
        this.cache = new Map()
        this.input = null
        this.traced = this.savedViewport = null
        this.el('.connections')?.remove()
        this.result = undefined
        this.release()
        this.el('select').replaceChildren(new Option('Find a device', ''))
        this.el('main').hidden = true
        this.el('slot').hidden = false
        this.selected = ''
      }
      if (this.hasAttribute('defer') && !this.started) {
        this.idle('Static preview', 'Explore diagram')
        return
      }
      this.busy = true
      this.el('header').hidden = !this.result
      this.el('footer button').hidden = false
      this.el('footer button').textContent = 'Cancel'
      const status = this.el('[role=status]')
      status.textContent = 'Drawing diagram…'
      // The worker's startup clock only starts after the project is read.
      // Bound the whole first preview, including a stalled response body.
      let deadline, hint
      if (!this.result) {
        // Node counting needs the renderer. Offer an actual local path
        // during slow starts without trying to parse the DSL a second time.
        hint = setTimeout(() => this.offerCLI(view), 650)
        deadline = setTimeout(() => {
          if (signal.aborted) return
          this.stopLoading()
          this.failed('Interactive view timed out.')
        }, 8000)
        signal.addEventListener(
          'abort',
          () => {
            clearTimeout(hint)
            clearTimeout(deadline)
          },
          { once: true },
        )
      }
      try {
        const url = new URL(this.getAttribute('assets') || './', document.baseURI)
        if (url.origin !== location.origin) throw Error('Serve the renderer from this site.')
        if (!this.engine || this.assetBase !== url.href) {
          this.engine?.dispose()
          this.engine = createWorkerEngine({
            assets: url.href,
            onStage: (stage) => {
              if (this.busy && loadingStages[stage]) status.textContent = loadingStages[stage]
            },
          })
          this.assetBase = url.href
        }
        if (!this.input) {
          let text = this.local
          if (text === undefined) {
            if (!this.hasAttribute('src')) throw Error('Choose a diagram.')
            const src = new URL(this.getAttribute('src'), document.baseURI)
            if (src.origin !== location.origin) throw Error('Use a local project URL.')
            status.textContent = 'Opening project…'
            const response = await fetch(src, { signal, mode: 'same-origin', redirect: 'error' })
            if (!response.ok || Number(response.headers.get('content-length')) > 2097152) {
              response.body?.cancel().catch(() => {})
              if (!response.ok) throw Error('Cannot open project (' + response.status + ').')
              throw new DiagramError('limitExceeded', 'Use the CLI for files above 2 MiB.')
            }
            const reader = response.body.getReader()
            const decoder = new TextDecoder('utf-8', { fatal: true })
            let size = 0
            text = ''
            try {
              while (true) {
                const { done, value } = await reader.read()
                if (done) break
                size += value.byteLength
                if (size > 2097152)
                  throw new DiagramError('limitExceeded', 'Use the CLI for files above 2 MiB.')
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
          if (!help.open) help.hidden = true
          this.cache.set(view, result)
          this.show(result, view)
        }
      } catch (error) {
        if (signal.aborted) return
        const oversized = error.code === 'limitExceeded'
        if (oversized) this.offerCLI(view)
        this.failed(error.message, oversized)
      } finally {
        clearTimeout(hint)
        clearTimeout(deadline)
      }
    }
  }
  customElements.define(tag, IsoViewer)
  return IsoViewer
}
