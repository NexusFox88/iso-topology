import { defineIsoDiagram } from './viewer.js'
import { createWorkerEngine } from './worker.js'
import { compareViews, exportViews } from './changes.js'

const template = `<style>
:host{display:block;--line:#8493a34a;color:var(--iso-text,#182634);background:var(--iso-surface,#fff);font:var(--iso-font,14px/1.5 system-ui,sans-serif);container-type:inline-size;border:1px solid var(--line)}
*{box-sizing:border-box}button,select{font:inherit;color:inherit;background:none;cursor:pointer;padding:6px 10px;border:1px solid transparent;min-height:35px;border-radius:0}
button:hover:not(:disabled){background:#819ab421}button:disabled{cursor:default;opacity:.55}
select{max-width:100%;border-color:var(--line)}button[data-action=play]:enabled{background:var(--iso-active,#8394a422);font-weight:600}option{background:Canvas;color:CanvasText}
button:focus-visible,select:focus-visible{outline:2px solid #3579ce;outline-offset:2px}
header,nav,footer,.title{display:flex;align-items:center;gap:8px;flex-wrap:wrap;padding:12px 16px}
header,nav{border-bottom:1px solid var(--line)}strong,select,.title{font-weight:600}
header strong,nav select,footer span{margin-right:auto}
.pair{display:grid;grid-template-columns:1fr 1fr;background:var(--line);gap:1px}
article{min-width:0;background:var(--iso-surface,#fff)}
.title{padding:9px 14px;font-size:13px;justify-content:space-between}
.title small{font-weight:400;letter-spacing:.04em;font-variant-numeric:tabular-nums}
iso-diagram{--iso-height:var(--iso-diff-height,clamp(150px,60cqw,555px))}
ul{list-style:none;margin:0;padding:0;max-height:230px;overflow:auto}
li button{width:100%;display:flex;text-align:left;justify-content:space-between;align-items:baseline;gap:4px 16px;flex-wrap:wrap;padding:12px 16px;border:0;border-bottom:1px solid var(--line);overflow-wrap:anywhere}
li button:focus-visible{outline-offset:-3px}
li button[aria-current=true]:enabled{background:var(--iso-selection-bg,#5395dc24);color:var(--iso-selection-fg,inherit)}
li button span{font-weight:550}
li button span::before{content:attr(data-symbol);font:600 15px/1 ui-monospace,monospace;display:inline-block;margin-right:9px}
li button[data-side=add] span::before{color:#168159}
li button[data-side=remove] span::before{color:#c44924}

li small{font:13px/1.4 ui-monospace,monospace;color:inherit}
[role=status]{font-variant-numeric:tabular-nums}footer,small{font-size:13px}
[hidden]{display:none!important}
@container(max-width:800px){header,nav,footer,.title{padding:8px}li button{padding:10px}}
@container(max-width:545px){.pair{grid-template-columns:1fr}header strong{flex-basis:100%}}
@media(prefers-color-scheme:dark){:host,article{background:var(--iso-surface,#191c21);color:var(--iso-text,#dce3eb)}}
</style>
<header><strong>Compare revisions</strong><select aria-label="Projection"><option value="iso">Isometric</option><option value="top">Plan</option></select>
<button data-action="out" aria-label="Zoom out">−</button><button data-action="fit">Fit both</button><button data-action="in" aria-label="Zoom in">+</button></header>
<div class="pair" hidden>
<article><div class="title">Before <small></small></div><iso-diagram compact controlled alt="Prior diagram"></iso-diagram></article>
<article><div class="title">Proposed <small></small></div><iso-diagram compact controlled alt="Proposed diagram"></iso-diagram></article>
</div>
<nav aria-label="Review controls"><select aria-label="Filter changes"><option value="all">All changes</option><option value="structure">Connections &amp; nodes</option><option value="labels">Labels</option><option value="layout">Layout</option></select>
<span role="status">Choose two revisions</span><button data-action="prev">Previous</button><button data-action="play">Play</button><button data-action="next">Next</button></nav>
<ul aria-label="Changes"></ul>
<footer><span></span><button data-action="static">Export SVG</button><button data-action="motion">Animated SVG</button></footer>`
const positions = (doc) =>
  doc.format === 'project' ? (JSON.parse(doc.source).layout_state?.positions ?? {}) : {}

export function defineIsoDiff(tag = 'iso-diff') {
  if (customElements.get(tag)) return customElements.get(tag)
  defineIsoDiagram()
  class IsoDiff extends HTMLElement {
    constructor() {
      super()
      const root = this.attachShadow({ mode: 'open' })
      root.innerHTML = template
      this.el = (s) => root.querySelector(s)
      this.action = (name) => this.el('[data-action="' + name + '"]')
      this.panes = [...root.querySelectorAll('iso-diagram')]
      this.view = this.el('header select')
      this.filter = this.el('nav select')
      this.status = this.el('[role=status]')
      this.motion = matchMedia('(prefers-reduced-motion: reduce)')
      this.motionChange = () => this.pause()
      this.generation = 0
      this.changes = []
      for (const [i, pane] of this.panes.entries()) {
        const other = this.panes[1 - i]
        pane.addEventListener('viewportchange', (e) => {
          if (!this.syncing) other.viewport = e.detail
        })
        pane.addEventListener('selectionchange', (e) => {
          if (!this.syncing) {
            this.pause()
            this.syncing = true
            try {
              other.select(e.detail.id)
            } finally {
              this.syncing = false
            }
          }
        })
        pane.addEventListener('pointerdown', () => this.pause())
      }
      this.view.onchange = () => this.renderPair()
      this.filter.onchange = () => this.drawList()
      for (const [key, n] of [
        ['in', 1],
        ['fit', 0],
        ['out', -1],
      ])
        this.action(key).onclick = () => {
          this.pause()
          this.panes[0].zoom(n)
        }
      this.action('next').onclick = () => {
        this.pause()
        this.step(this.active + 1)
      }
      this.action('prev').onclick = () => {
        this.pause()
        this.step(this.active - 1)
      }
      this.action('play').onclick = () => (this.timer ? this.pause() : this.play())
      for (const key of ['static', 'motion'])
        this.action(key).onclick = () => this.download(key === 'motion')
      this.available(false)
    }
    connectedCallback() {
      this.motion.addEventListener('change', this.motionChange)
    }
    disconnectedCallback() {
      this.motion.removeEventListener('change', this.motionChange)
      this.close()
    }
    available(ok) {
      for (const el of this.shadowRoot.querySelectorAll('select,button')) el.disabled = !ok
      this.el('.pair').hidden = !ok
      if (!ok) {
        this.el('nav').hidden = false
        this.el('ul').replaceChildren()
        this.el('footer span').textContent = ''
      }
    }
    async load({ before, after, engine, assets, projection = 'iso' }) {
      this.close()
      this.docs = [before, after]
      this.engine = engine ?? createWorkerEngine({ assets: assets ?? './' })
      this.owned = !engine
      this.filter.value = 'all'
      this.view.value = projection
      return this.renderPair()
    }
    async renderPair() {
      this.pause()
      this.abort?.abort()
      const token = ++this.generation
      const signal = (this.abort = new AbortController()).signal
      const projection = this.view.value
      this.available(false)
      this.status.textContent = 'Comparing…'
      try {
        if (!projection) throw Error('Choose Plan or Isometric.')
        const results = []
        for (const doc of this.docs) {
          results.push(await this.engine.render(doc, { projection, signal }))
          if (token !== this.generation) return
        }
        this.changes = compareViews(...results, ...this.docs.map(positions))
        this.results = results
        this.syncing = true
        this.available(true)
        for (const [i, pane] of this.panes.entries()) {
          pane.selected = ''
          pane.show(results[i], projection)
          pane.parentElement.querySelector('small').textContent = results[i].nodes.length + ' nodes'
        }
        this.syncing = false
        this.drawList()
        this.dispatchEvent(
          new CustomEvent('compared', { detail: { projection, changes: this.changes } }),
        )
      } catch (error) {
        if (token !== this.generation) return
        this.syncing = false
        this.available(false)
        this.results = null
        this.status.textContent = error.message
        this.dispatchEvent(new CustomEvent('diagramerror', { detail: { message: error.message } }))
      }
    }
    drawList() {
      this.pause()
      this.visible = this.changes.filter(
        (c) => this.filter.value === 'all' || this.filter.value === c.kind,
      )
      this.active = -1
      const list = this.el('ul')
      list.replaceChildren()
      for (const [i, change] of this.visible.entries()) {
        const item = document.createElement('li'),
          button = document.createElement('button')
        button.type = 'button'
        button.dataset.side = !change.from ? 'add' : !change.to ? 'remove' : 'both'
        for (const [tag, content] of [
          ['span', change.title],
          ['small', change.detail],
        ]) {
          const el = document.createElement(tag)
          el.textContent = content
          if (tag === 'span') el.dataset.symbol = !change.from ? '+' : !change.to ? '−' : '↔'
          button.append(el)
        }
        button.onclick = () => {
          this.pause()
          this.step(i)
        }
        item.append(button)
        list.append(item)
      }
      this.syncing = true
      for (const pane of this.panes) {
        pane.select('')
        pane.zoom(0)
      }
      this.syncing = false
      const count = this.visible.length
      this.filter.hidden = this.changes.length < 2
      this.el('nav').hidden = this.changes.length === 1
      for (const action of ['prev', 'play', 'next']) this.action(action).hidden = count < 2
      const hint = this.el('footer span')
      hint.textContent = ''
      if (count === 1) {
        this.step(0)
      } else if (count > 1) {
        this.status.textContent = count + ' changes'
        hint.textContent = 'Select a change to highlight it.'
      } else if (this.changes.length) {
        this.status.textContent = 'No matching changes'
        hint.textContent = 'Choose All changes to clear the filter.'
      } else {
        this.status.textContent = 'No visible changes'
      }
      this.buttons()
    }
    buttons() {
      this.action('prev').disabled = this.active <= 0
      this.action('next').disabled = this.active >= this.visible.length - 1
      this.action('play').disabled = !this.visible.length || this.motion.matches
      this.action('play').textContent = this.timer ? 'Pause' : 'Play'
      this.action('play').title = this.motion.matches
        ? 'Reduced motion is enabled. Use Previous and Next.'
        : ''
    }
    pause() {
      clearInterval(this.timer)
      this.timer = 0
      if (this.visible && this.results && !this.el('.pair').hidden) this.buttons()
    }
    play() {
      if (this.motion.matches || !this.visible?.length || !this.results) return
      if (this.active >= this.visible.length - 1) this.active = -1
      this.step(this.active + 1)
      this.timer = setInterval(() => {
        if (this.active >= this.visible.length - 1) this.pause()
        else this.step(this.active + 1)
      }, 2200)
      this.buttons()
    }
    step(i) {
      const change = this.visible?.[i]
      if (!change || !this.results) return
      this.active = i
      this.syncing = true
      try {
        this.panes[0].select(change.from, false)
        this.panes[1].select(change.to, false)
      } finally {
        this.syncing = false
      }
      this.status.textContent = this.visible.length === 1 ? '1 change' : i + 1 + ' / ' + this.visible.length
      for (const [j, button] of [...this.shadowRoot.querySelectorAll('li button')].entries()) {
        button.setAttribute('aria-current', String(i === j))
        if (i === j) {
          const list = this.el('ul')
          const y = button.getBoundingClientRect().top - list.getBoundingClientRect().top
          if (y < 0 || y + button.offsetHeight > list.clientHeight) list.scrollTop += y
        }
      }
      this.buttons()
      this.dispatchEvent(new CustomEvent('stepchange', { detail: { index: i, change } }))
    }
    exportSVG(animated = false) {
      if (!this.results || this.el('.pair').hidden)
        throw Error('Load both diagrams before exporting.')
      return exportViews(...this.results, animated)
    }
    download(animated) {
      // Embedded hosts may need a native save dialog instead of an anchor download.
      const request = new CustomEvent('exportrequest', {
        detail: { animated, projection: this.view.value },
        cancelable: true,
      })
      if (!this.dispatchEvent(request)) return
      const url = URL.createObjectURL(
        new Blob([this.exportSVG(animated)], { type: 'image/svg+xml' }),
      )
      const link = document.createElement('a')
      link.href = url
      link.download = animated ? 'comparison.motion.svg' : 'comparison.svg'
      link.click()
      setTimeout(() => URL.revokeObjectURL(url), 1000)
    }
    close() {
      this.pause()
      this.generation++
      this.abort?.abort()
      if (this.owned) this.engine?.dispose()
      this.results = this.engine = this.docs = this.visible = null
      this.changes = []
      this.available(false)
      for (const pane of this.panes) {
        pane.release()
        pane.result = null
      }
      this.status.textContent = 'Choose two revisions'
    }
  }
  customElements.define(tag, IsoDiff)
  return IsoDiff
}
