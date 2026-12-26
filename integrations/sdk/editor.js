import { defineIsoDiagram } from './viewer.js'
import { createSession } from './session.js'
import { createWorkerEngine } from './worker.js'
import { DiagramError } from './index.js'

const ui = `<style>
:host{display:block;container-type:inline-size;font:14px/1.45 system-ui,sans-serif;color:var(--iso-text,#222b33);background:var(--iso-surface,#fff);--rule:#86929a52;--accent:var(--iso-selected,#163d5b)}
*{box-sizing:border-box} [hidden]{display:none!important}
nav,aside,form,fieldset{display:flex;gap:12px}nav{align-items:center;flex-wrap:wrap;border-bottom:1px solid var(--rule);padding:10px 14px;gap:5px}
strong{margin-right:auto;overflow-wrap:anywhere}aside,form,fieldset{flex-direction:column;min-width:0}
main{display:grid;grid-template-columns:minmax(0,1fr) 285px}aside{padding:16px 18px;border-left:1px solid var(--rule)}
button,input,select{font:inherit;color:inherit;background:transparent;border:1px solid var(--rule);padding:7px 10px;min-height:36px}
input,select{display:block;width:100%;margin-top:4px} option{color:CanvasText;background:Canvas}
button{cursor:pointer;font-weight:520}button:hover{background:#819ab427}
:focus-visible{outline:2px solid #397ee5;outline-offset:2px}button:disabled{opacity:.45;cursor:default}
button[data-action=save],button[type=submit]{color:var(--iso-surface,#fff);background:var(--accent);border-color:transparent}
label{font-size:13px} label input,label select{font-size:14px}fieldset{border:0;padding:0;margin:0}
p{font-size:13px;margin:0;overflow-wrap:anywhere}output{font-size:13px;margin-left:6px;margin-right:12px}
small{opacity:.8;font-weight:400} .pair{display:grid;grid-template-columns:1fr 1fr;gap:8px}
[role=alert]:not(:empty){padding:10px 16px;background:#d780241c;overflow-wrap:anywhere}
@media(prefers-color-scheme:dark){:host{color:var(--iso-text,#dce3eb);background:var(--iso-surface,#191c21);--accent:var(--iso-selected,#c2d3ea)}button[data-action=save],button[type=submit]{color:var(--iso-surface,#141d24)}}
@container(max-width:760px){main{display:block}aside{border-left:0;border-top:1px solid var(--rule)}strong{width:100%}nav{padding:8px}output{margin:0 4px}button{padding:6px 8px}}
</style>
<nav aria-label="Edit diagram"><strong></strong><output aria-live="polite"></output>
<button data-action="undo">Undo</button><button data-action="redo">Redo</button>
<button data-action="discard">Discard</button><button data-action="save">Save</button></nav>
<div role="alert"></div>
<main><iso-diagram controlled></iso-diagram>
<aside><form><fieldset disabled>
<label>Inspect or edit<select name="item"></select></label>
<div class="ports"><label>From<select name="from"></select></label>
<label>To<select name="to"></select></label></div>
<label>Label<input name="label" autocomplete="off"></label>
<div class="movement"><div class="pair">
<label>Move X<input type="number" step="any" name="dx" value="0" required></label>
<label>Move Y<input type="number" step="any" name="dy" value="0" required></label></div>
<label>Snap to grid<select name="snap"><option value="0">Off</option><option>5</option><option selected>10</option><option>20</option></select></label></div>
<button type="submit">Apply to draft</button><button type="button" class="reset" hidden>Reset fields</button></fieldset></form>
<p class="advice">Drag a node or enter a distance. Save writes the draft to your host.</p>
<p class="checks" aria-live="polite"></p>
</aside></main>`

function endpoints(result, current) {
  const options = new Map()
  for (const node of result.model) {
    const base = /[."]/.test(node.id) ? JSON.stringify(node.id) : node.id
    const name = result.labels?.[node.id] || node.id
    options.set(base, name + ' · Auto')
    for (const p of [...(node.ports ?? []), ...(node.anchors ?? [])]) {
      if (!p.name) continue
      options.set(base + '.' + p.name, name + ' · ' + p.name)
    }
  }
  if (!options.has(current)) options.set(current, current)
  return [...options].map(([ref, label]) => new Option(label, ref, false, ref === current))
}

export function defineIsoEditor(tag = 'iso-editor') {
  defineIsoDiagram()
  if (customElements.get(tag)) return customElements.get(tag)
  class IsoEditor extends HTMLElement {
    constructor() {
      super()
      const root = this.attachShadow({ mode: 'open' })
      root.innerHTML = ui
      this.el = (q) => root.querySelector(q)
      this.field = (name) => this.el('[name="' + name + '"]')
      this.viewer = this.el('iso-diagram')
      this.viewer.addEventListener('projectionrequest', (event) => {
        event.preventDefault()
        if (!this.busy) this.run(() => this.preview(event.detail.view))
      })
      this.viewer.addEventListener('selectionchange', ({ detail: { id } }) => {
        if (this.busy || this.pending || !this.session || !id) return
        this.field('item').value = 'node:' + id
        this.inspect()
      })
      this.viewer.addEventListener('nodemove', ({ detail }) => {
        if (!this.busy && this.canEdit) {
          this.field('item').value = 'node:' + detail.id
          this.apply([this.move(detail.id, detail.dwx, detail.dwy)])
        }
      })
      this.field('item').onchange = () => this.inspect(true)
      this.viewer.el('select').hidden = true
      this.el('.reset').onclick = () => {
        this.inspect()
        this.controls()
      }
      this.el('form').oninput = ({ target }) => {
        if (!this.canEdit || ['item', 'snap'].includes(target.name)) return
        this.pending = true
        this.controls()
      }
      this.el('form').onsubmit = (e) => {
        e.preventDefault()
        if (!this.canEdit || this.busy) return
        const ops = [],
          fields = {}
        const edge = this.edge()
        const id = this.field('item').value.slice(5)
        const label = this.field('label').value
        if (label !== (edge ? (edge.label ?? '') : (this.result.labels?.[id] ?? '')))
          fields.label = label
        if (edge) {
          for (const key of ['from', 'to'])
            if (this.field(key).value !== edge[key + 'Ref']) fields[key] = this.field(key).value
          if (Object.keys(fields).length)
            ops.push({ kind: 'set-field', target: 'edge', ci: edge.index, fields })
        } else {
          if (Object.keys(fields).length)
            ops.push({ kind: 'set-field', target: 'node', id, fields })
          const x = +this.field('dx').value,
            y = +this.field('dy').value
          if (x || y) ops.push(this.move(id, x, y))
        }
        if (ops.length) this.apply(ops)
        else {
          this.pending = false
          this.controls()
        }
      }
      for (const button of root.querySelectorAll('[data-action]'))
        button.onclick = () =>
          this.run(async () => {
            const action = button.dataset.action
            if (action === 'save') {
              const state = await this.session.save()
              this.base = state.document
              return
            }
            if (action === 'discard')
              this.session.reload(this.base, this.session.snapshot().version, { discard: true })
            else this.session[action]()
            await this.preview()
          })
    }
    move(id, dwx, dwy) {
      return { kind: 'move', target: 'node', id, dwx, dwy, snap: +this.field('snap').value }
    }
    apply(ops) {
      return this.run(async () => {
        if (this.applyToBuffer) {
          const session = this.session
          const next = await this.applyToBuffer(ops, this.view)
          if (session !== this.session) return
          session.reload(next.document, next.version, { discard: true })
          this.base = next.document
        } else await this.session.edit(ops)
        await this.preview()
      })
    }
    async run(fn, previewOnly = false) {
      if (this.busy || !this.session) return
      this.busy = true
      this.previewOnly = previewOnly
      this.el('[role=alert]').textContent = ''
      this.controls()
      const session = this.session
      try {
        await fn()
      } catch (error) {
        if (session === this.session) this.el('[role=alert]').textContent = error.message
      } finally {
        if (session === this.session) {
          this.busy = false
          this.controls()
          if (this.removeAfterSave && !this.isConnected) this.close()
        }
      }
    }
    controls() {
      const s = this.session.snapshot()
      const guarded = !!(s.dirty || this.pending || (this.busy && !this.previewOnly))
      if (guarded !== this.guarded) {
        this.guarded = guarded
        this.dispatchEvent(new CustomEvent('draftguard', { detail: guarded }))
      }
      const current = this.rendered === s.revision
      this.canEdit = !s.document.readOnly && current
      this.el('output').textContent = this.busy
        ? 'Working…'
        : s.document.readOnly
          ? 'Read only'
          : this.pending
            ? 'Not applied'
            : s.dirty
              ? 'Unsaved draft'
              : 'Saved'
      this.el('fieldset').disabled = this.busy || !current
      for (const input of this.el('fieldset').querySelectorAll(
        'button,select:not([name=item]),input',
      ))
        input.disabled = !this.canEdit
      this.viewer.inert = !!(this.pending || this.busy)
      this.field('item').disabled = !!this.pending
      this.el('.reset').hidden = !this.pending
      this.viewer.toggleAttribute('movable', this.canEdit && !this.busy && !this.pending)
      for (const button of this.shadowRoot.querySelectorAll('[data-action]')) {
        const action = button.dataset.action
        button.disabled =
          !!this.pending ||
          this.busy ||
          (action === 'undo' && !s.canUndo) ||
          (action === 'redo' && !s.canRedo) ||
          (action === 'discard' && !s.dirty) ||
          (action === 'save' && (!s.dirty || !this.canEdit || !this.hasCommit))
      }
    }
    edge() {
      const value = this.field('item').value
      if (value.startsWith('edge:'))
        return this.result.connections.find((c) => c.index === Number(value.slice(5)))
    }
    inspect(focus = false) {
      this.pending = false
      const edge = this.edge()
      const id = this.field('item').value.slice(5)
      this.el('.ports').hidden = !edge
      this.el('.movement').hidden = !!edge
      this.el('.advice').textContent = this.base.readOnly
        ? 'Read only. Inspect a node or connection.'
        : this.applyToBuffer
          ? 'Apply a change or drop a device. Undo in the text editor.'
          : !this.hasCommit
            ? 'Draft only. This host has no save handler.'
            : edge
              ? 'Choose both ends of the connection. The label records the physical port.'
              : 'Drag a node or enter a distance. Save writes the draft to your host.'
      this.field('dx').value = this.field('dy').value = 0
      if (edge) {
        this.field('label').value = edge.label ?? ''
        for (const key of ['from', 'to'])
          this.field(key).replaceChildren(...endpoints(this.result, edge[key + 'Ref']))
        this.viewer.select('')
      } else {
        this.field('label').value = this.result.labels?.[id] ?? ''
        if (focus) this.viewer.select(id, true)
      }
      this.session.select(edge ? 'edge:' + edge.index : id)
    }
    async preview(view = this.view) {
      const session = this.session
      const s = session.snapshot()
      const result = await this.engine.render(s.document, { projection: view })
      if (this.session !== session || session.snapshot().revision !== s.revision) return
      this.result = result
      this.view = view
      const choice = this.field('item'),
        last = choice.value
      choice.replaceChildren(
        ...result.nodes.map(
          (id) => new Option((result.labels?.[id] || id) + ' · ' + id, 'node:' + id),
        ),
        ...(result.connections ?? []).map(
          (e) => new Option(e.label || e.from + ' → ' + e.to, 'edge:' + e.index),
        ),
      )
      if ([...choice.options].some((o) => o.value === last)) choice.value = last
      this.viewer.show(result, view)
      if (choice.value) this.inspect()
      this.el('.checks').textContent = result.issues?.length
        ? result.issues.map((i) => i.path + ' · ' + i.message).join(' / ')
        : result.nodes.length + ' nodes · ' + (result.connections?.length ?? 0) + ' connections'
      this.rendered = s.revision
    }
    async load({
      document,
      documentId,
      version,
      commit,
      notify,
      engine,
      assets,
      applyToBuffer,
      discard = false,
      projection = 'iso',
    }) {
      if (
        ((this.busy && !this.previewOnly) || this.pending || this.session?.snapshot().dirty) &&
        !discard
      )
        throw new DiagramError(
          'conflict',
          'Save or discard your draft before opening a new document.',
        )
      this.close()
      this.removeAfterSave = false
      this.owned = !engine
      this.engine = engine ?? createWorkerEngine({ assets: assets ?? './' })
      this.view = projection
      this.hasCommit = !!commit
      this.applyToBuffer = applyToBuffer
      this.el('nav').hidden = !!applyToBuffer
      this.el('button[type=submit]').textContent = applyToBuffer
        ? 'Apply to buffer'
        : 'Apply to draft'
      this.base = document
      this.el('strong').textContent = documentId
      this.el('.advice').textContent = document.readOnly
        ? 'Read only. Inspect a node or connection.'
        : commit
          ? 'Drag a node or enter a distance. Save writes the draft to your host.'
          : 'Draft only. This host has no save handler.'
      this.session = createSession({
        document,
        documentId,
        version,
        engine: this.engine,
        commit,
        notify: (event) => {
          this.dispatchEvent(new CustomEvent('sessionevent', { detail: event }))
          notify?.(event)
        },
      })
      await this.run(() => this.preview(), true)
    }
    snapshot() {
      return this.session?.snapshot()
    }
    close() {
      this.session?.dispose()
      this.session = undefined
      if (this.owned) this.engine?.dispose()
      this.engine = undefined
      this.viewer.release()
      this.viewer.el('main').hidden = true
      this.viewer.result = this.result = this.base = this.rendered = undefined
      this.viewer.selected = ''
      this.pending = false
      this.el('form').reset()
      this.el('strong').textContent =
        this.el('output').textContent =
        this.el('.checks').textContent =
        this.el('[role=alert]').textContent =
          ''
      this.viewer.el('select').replaceChildren()
      this.viewer.el('header').hidden = true
      this.viewer.el('[role=status]').textContent = ''
      this.viewer.el('footer button').hidden = true
      for (const key of ['from', 'to']) this.field(key).replaceChildren()
      this.field('item').replaceChildren()
      this.el('fieldset').disabled = true
      this.busy = false
    }
    disconnectedCallback() {
      if (this.session?.snapshot().saving) this.removeAfterSave = true
      else this.close()
    }
  }
  customElements.define(tag, IsoEditor)
  return IsoEditor
}
