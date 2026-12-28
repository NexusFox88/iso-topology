import { defineIsoDiagram } from './viewer.js'
import { createSession } from './session.js'
import { createWorkerEngine } from './worker.js'
import { DiagramError } from './index.js'

const ui = `<style>
:host{display:block;container-type:inline-size;font:var(--iso-font,14px/1.45 -apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif);color:var(--iso-text,#1d2b35);background:var(--iso-surface,#fff);--rule:#86929a52;--accent:var(--iso-selected,#163d5b);--on:var(--iso-on-selected,#fff)}
*{box-sizing:border-box} [hidden]{display:none!important}
nav,.actions,.picker{display:flex;align-items:center;gap:6px}
nav.quiet button{display:none}nav.quiet output{opacity:.76}nav{min-height:54px;flex-wrap:wrap;padding:9px 14px;border-bottom:1px solid var(--rule)}
strong{margin-right:auto;overflow-wrap:anywhere;font-weight:600}
button,input,select{font:inherit;color:inherit;background:transparent;border:1px solid var(--rule);padding:6px 9px;min-width:0;min-height:35px;border-radius:0}
input,select{display:block;width:100%;margin-top:5px;background:#8596ab0b}option,optgroup{color:CanvasText;background:Canvas}
button{cursor:pointer;font-size:13px;font-weight:530;border-color:transparent}button:hover:enabled{background:#819ab427}
button:disabled{opacity:.48;cursor:default}
:focus-visible{outline:2px solid var(--iso-focus,#397ee5);outline-offset:1px}
button[type=submit],button[data-action=save]:enabled{background:var(--accent);color:var(--on);font-weight:600;padding-inline:16px}
button[type=submit]:enabled:hover,button[data-action=save]:enabled:hover{background:var(--accent);filter:brightness(1.12)}
output{font-size:13px;margin-right:10px}
[role=alert]:not(:empty){padding:10px 16px;background:#d780241c;overflow-wrap:anywhere}
main{display:grid;grid-template-columns:minmax(0,1fr) minmax(255px,25%);align-items:start}
aside{min-width:0;padding:15px;border-left:1px solid var(--rule);align-self:stretch}
main.idle{display:block}
main.idle aside{display:flex;align-items:center;flex-wrap:wrap;border-left:0;gap:4px 16px;padding:12px}
main.idle form{width:min(100%,260px)}main.idle .advice{flex:1 1 220px}
fieldset{margin:0;padding:0;border:0;min-width:0}
label,summary{font-size:13px;font-weight:510}
label{display:block}label input,label select{font-size:14px;font-weight:400}
.picker select{margin:0;font-weight:560;text-overflow:ellipsis}
.picker button{min-width:34px;font-size:19px;line-height:1}
.fields,.ports{display:grid;gap:12px;margin-top:14px}
.ports{margin:0}
details{font-size:13px}summary{cursor:pointer;padding:6px 0}
.pair{display:grid;grid-template-columns:1fr 1fr;gap:10px;margin:6px 0 10px}
.actions{flex-wrap:wrap}.actions:has(button:only-child){justify-content:flex-end}
p{font-size:13px;margin:10px 0 0;overflow-wrap:anywhere}
.advice{opacity:.85}.checks:empty{display:none}main.idle p{margin:0}
@media(prefers-color-scheme:dark){:host{color:var(--iso-text,#dce3eb);background:var(--iso-surface,#191c21);--accent:var(--iso-selected,#c2d3ea);--on:var(--iso-on-selected,#141d24)}}
@container(max-width:780px){
 main{display:block}aside{border:0;padding:8px 12px 14px}
 .fields,.ports{gap:9px}.fields{margin-top:10px}.ports{grid-template-columns:repeat(2,minmax(0,1fr))}
 .picker select{flex:1}
 main:not(.idle) iso-diagram{--iso-height:clamp(180px,min(46vh,56cqw,100vh - 410px),420px)}
 main.idle iso-diagram{--iso-height:min(64vh,59cqw)}
 nav{padding:6px 10px;gap:3px}output{margin:0 5px}button{padding:5px 7px}
}
@container(max-width:490px){strong{width:100%}main.idle form{width:100%}main.idle aside{gap:8px}
 main.idle iso-diagram{--iso-height:clamp(205px,66cqw,300px)}
 main:not(.idle) iso-diagram{--iso-height:clamp(165px,min(66cqw,100vh - 375px),300px)}
 .ports select{text-overflow:ellipsis}
}
@container(max-width:410px){
 .ports{grid-template-columns:1fr}
 main:not(.idle) iso-diagram{--iso-height:clamp(145px,min(66cqw,100vh - 460px),285px)}
}
@container(max-width:780px) {
 main.idle iso-diagram[data-projection="top"]{--iso-height:var(--iso-plan-height,min(64vh,96cqw))}
}
</style>
<nav aria-label="Edit diagram"><strong></strong><output aria-live="polite"></output>
<button data-action="undo">Undo</button><button data-action="redo">Redo</button>
<button data-action="discard">Discard</button><button data-action="save">Save</button></nav>
<div role="alert"></div>
<main class="idle"><iso-diagram controlled wires></iso-diagram>
<aside><form><fieldset disabled>
<div class="picker"><select aria-label="Device or connection" name="item"></select>
<button class="clear" type="button" aria-label="Clear selection" title="Clear selection" hidden>×</button></div>
<div class="fields" hidden>
<div class="ports"><label>From<select name="from"></select></label>
<label>To<select name="to"></select></label></div>
<label>Label<input name="label" autocomplete="off"></label>
<details class="movement"><summary>Position &amp; snapping</summary><div class="pair">
<label>Move X<input type="number" step="any" name="dx" value="0" required></label>
<label>Move Y<input type="number" step="any" name="dy" value="0" required></label></div>
<label>Snap to grid<select name="snap"><option value="0">Off</option><option>5</option><option selected>10</option><option>20</option></select></label></details>
<div class="actions"><button type="submit">Preview change</button><button type="button" class="reset" hidden>Cancel</button></div>
</div></fieldset></form>
<p class="advice"></p>
<p class="checks" aria-live="polite"></p>
</aside></main>`

function endpoints(result, current) {
  const options = new Map()
  for (const node of result.model) {
    const base = /[."]/.test(node.id) ? JSON.stringify(node.id) : node.id
    const label = result.labels?.[node.id] || node.id
    const name = result.model.some(
      (other) => other.id !== node.id && (result.labels?.[other.id] || other.id) === label,
    )
      ? label + ' · ' + node.id
      : label
    options.set(base, name + ' · Auto')
    for (const p of [...(node.ports ?? []), ...(node.anchors ?? [])]) {
      if (!p.name) continue
      options.set(
        base + '.' + p.name,
        name +
          ' · ' +
          p.name.replace(
            /^port-(left|right|back|front|top|bottom)$/,
            (_, side) => side[0].toUpperCase() + side.slice(1) + ' port',
          ),
      )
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
        this.controls()
      })
      const choose = (value) => {
        if (this.busy || this.pending || !this.session) return
        this.field('item').value = value
        this.inspect()
        this.controls()
      }
      this.viewer.addEventListener('wireselect', ({ detail }) => choose('edge:' + detail.index))
      this.viewer.addEventListener('clearitem', () => choose(''))
      this.el('.clear').onclick = () => {
        choose('')
        this.field('item').focus()
      }
      this.viewer.addEventListener('nodemove', ({ detail }) => {
        if (!this.busy && this.canEdit) {
          this.field('item').value = 'node:' + detail.id
          this.apply([this.move(detail.id, detail.dwx, detail.dwy)])
        }
      })
      this.field('item').onchange = () => {
        this.inspect(this.viewer.scale > 1)
        this.controls()
      }
      this.viewer.el('select').hidden = true
      this.el('.reset').onclick = () => {
        this.inspect()
        this.controls()
      }
      this.el('form').onkeydown = (event) => {
        if (event.key !== 'Escape' || this.busy || !this.field('item').value) return
        event.preventDefault()
        event.stopPropagation()
        if (this.pending) {
          this.inspect()
          this.controls()
        } else this.el('.clear').click()
      }
      this.el('form').oninput = ({ target }) => {
        if (!this.canEdit || ['item', 'snap'].includes(target.name)) return
        this.pending = true
        this.controls()
      }
      this.el('form').onsubmit = (e) => {
        e.preventDefault()
        if (!this.canEdit || this.busy || !this.field('item').value) return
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
      this.el('nav').classList.toggle(
        'quiet',
        !s.dirty && !s.canUndo && !s.canRedo && !s.document.readOnly,
      )
      this.el('.actions').hidden = !this.pending
      this.el('.clear').disabled = !!this.pending
      this.el('button[type=submit]').disabled = !this.pending || !this.canEdit
      this.el('.advice').textContent = this.advice(s)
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
    advice(s) {
      if (s.document.readOnly) return 'Read only. Select a device or line to inspect it.'
      if (this.pending)
        return this.applyToBuffer
          ? 'After applying, save or undo in your editor.'
          : this.hasCommit
            ? 'Preview first. Save writes to the project.'
            : 'Local preview only. Saving is unavailable.'
      if (!this.hasCommit && !this.applyToBuffer)
        return 'Local preview only. Saving is unavailable.'
      if (s.dirty) return 'Review your changes, then save or undo.'
      if (!this.field('item').value) return 'Click a device to rename it or a line to reconnect it.'
      if (this.edge()) return 'Change either end to reconnect this line.'
      return 'Drag to move. Edit the label to rename.'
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
      const idle = !this.field('item').value
      this.el('main').classList.toggle('idle', idle)
      this.el('.fields').hidden = idle
      this.el('.clear').hidden = idle
      this.el('.movement').open = false
      for (const path of this.viewer.shadowRoot.querySelectorAll('[data-wire]'))
        path.classList.toggle('active', !!edge && Number(path.dataset.wire) === edge.index)
      if (idle) {
        this.viewer.select('')
        this.session.select('')
        return
      }
      this.field('dx').value = this.field('dy').value = 0
      if (edge) {
        this.field('label').value = edge.label ?? ''
        for (const key of ['from', 'to'])
          this.field(key).replaceChildren(...endpoints(this.result, edge[key + 'Ref']))
        this.viewer.select('')
      } else {
        this.field('label').value = this.result.labels?.[id] ?? ''
        if (focus || this.viewer.selected !== id) this.viewer.select(id, focus)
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
      this.viewer.dataset.projection = view
      const choice = this.field('item'),
        last = choice.value
      const group = (label, items) => {
        const g = document.createElement('optgroup')
        g.label = label
        g.append(...items)
        return g
      }
      const title = (id) => result.labels?.[id] || id
      const names = result.nodes.map(title)
      choice.replaceChildren(
        new Option('Choose a device or line', ''),
        group(
          'Devices',
          result.nodes.map(
            (id) =>
              new Option(
                title(id) +
                  (names.indexOf(title(id)) !== names.lastIndexOf(title(id)) ? ' · ' + id : ''),
                'node:' + id,
              ),
          ),
        ),
        group(
          'Connections',
          (result.connections ?? []).map((e) => {
            const opt = new Option(
              e.label || title(e.from) + ' → ' + title(e.to),
              'edge:' + e.index,
            )
            opt.title = title(e.from) + ' → ' + title(e.to)
            if (
              e.label &&
              result.connections.some((other) => other.index !== e.index && other.label === e.label)
            )
              opt.text += ' · ' + opt.title
            return opt
          }),
        ),
      )
      if ([...choice.options].some((o) => o.value === last)) choice.value = last
      // Keep editing and save locked while the browser still shows the previous SVG.
      this.rendered = undefined
      this.viewer.show(result, view)
      const picture = this.viewer.picture
      const image = this.viewer.el('img')
      // Firefox may resolve decode() for the outgoing image while the new
      // request is pending. Wait for the replacement to become current first.
      if (!image.complete || image.currentSrc !== picture) {
        await new Promise((resolve) => {
          const done = () => {
            image.removeEventListener('load', done)
            image.removeEventListener('error', done)
            resolve()
          }
          image.addEventListener('load', done)
          image.addEventListener('error', done)
        })
      }
      if (this.session !== session) return
      await image.decode()
      if (this.session !== session || session.snapshot().revision !== s.revision) return
      if (image.currentSrc !== picture || this.viewer.picture !== picture)
        throw new DiagramError('preview', 'Preview changed. Select a view to try again.')
      this.inspect()
      this.el('.checks').textContent = result.issues?.length
        ? result.issues.map((i) => i.path + ' · ' + i.message).join(' / ')
        : ''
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
      this.el('button[type=submit]').textContent = applyToBuffer ? 'Apply edit' : 'Preview change'
      this.base = document
      this.el('strong').textContent = documentId
      this.el('.advice').textContent = ''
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
