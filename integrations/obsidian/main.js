import { Plugin, MarkdownRenderChild, MarkdownView, Modal, Notice } from 'obsidian'
import { relative, sep, resolve, dirname, isAbsolute } from 'node:path'
import { realpath } from 'node:fs/promises'
import { loadFence } from '../sdk/fence.js'
import { createEmbeddedEngine } from '../sdk/worker.js'
import { defineIsoEditor } from '../sdk/editor.js'
import { defineIsoDiagram } from '../sdk/viewer.js'
import { locateFence, updateFence, allowVaultFile, editedProject, retarget } from './blocks.mjs'
import { savePhoneViews } from './prepare.mjs'
import workerSource from 'embedded:worker'
import lite from 'embedded:lite'

const portable = (path) => path.split(sep).join('/')
const showError = (error) => new Notice(error.message)
function action(parent, text, fn) {
  const button = parent.createEl('button', { text })
  button.type = 'button'
  button.onclick = () => Promise.resolve().then(fn).catch(showError)
  return button
}
// Obsidian can dismiss a modal before an input receives Escape.
class DiscardPrompt extends Modal {
  constructor(parent) {
    super(parent.app)
    this.parent = parent
  }
  onOpen() {
    this.setTitle('Discard your edits?')
    this.contentEl.createEl('p', { text: 'Closing now will lose the changes you have not saved.' })
    const buttons = this.contentEl.createDiv({ cls: 'modal-button-container' })
    const keep = action(buttons, 'Keep editing', () => this.close())
    action(buttons, 'Discard changes', () => {
      this.close()
      this.parent.discard()
    }).addClass('mod-warning')
    keep.focus()
  }
  onClose() {
    this.parent.prompt = null
    this.contentEl.empty()
  }
}
class EditModal extends Modal {
  createEditor() {
    this.modalEl.addClass('isotopo-note-modal')
    this.editor = this.contentEl.createEl('iso-editor')
    // The host opens its close prompt during capture. Don't also reset
    // the pending fields when this same key reaches the embedded form.
    this.editor.addEventListener(
      'keydown',
      (event) => {
        if (event.key === 'Escape' && this.unsaved) event.stopPropagation()
      },
      true,
    )
    this.editor.addEventListener('draftguard', (event) => {
      this.unsaved = event.detail
    })
    return this.editor
  }
  close() {
    if (!this.unsaved) return super.close()
    if (this.editor.busy) return
    if (!this.prompt) {
      this.prompt = new DiscardPrompt(this)
      this.prompt.open()
    }
  }
  discard() {
    if (!this.editor.busy) super.close()
  }
  onClose() {
    this.contentEl.empty()
  }
}
class Draft extends EditModal {
  constructor(block, view, source) {
    super(block.plugin.app)
    this.block = block
    this.view = view
    this.original = view.editor.getValue()
    this.content = source
    this.range = locateFence(this.original, source, block.position())
  }
  async onOpen() {
    const plugin = this.block.plugin
    const editor = this.createEditor()
    const file = this.view.file
    await editor.load({
      document: plugin.engine.open(this.content, { format: this.block.format, origin: 'block' }),
      documentId: file.basename,
      version: '1',
      engine: plugin.engine,
      commit: async (request) => {
        if (this.view.file !== file || request.expectedSource !== this.content) return null
        const host = this.view.editor
        const change = updateFence(
          host.getValue(),
          this.original,
          this.content,
          this.range,
          request.source,
        )
        host.replaceRange(
          change.body,
          { line: this.range.from, ch: 0 },
          { line: this.range.to, ch: 0 },
        )
        this.original = change.text
        this.range = change.next
        this.content = request.source
        return String(Number(request.expectedVersion) + 1)
      },
    })
  }
}

class ProjectDraft extends EditModal {
  constructor(plugin, file, source, projection) {
    super(plugin.app)
    this.plugin = plugin
    this.file = file
    this.path = file.path
    this.source = source
    this.projection = projection
  }
  async onOpen() {
    const plugin = this.plugin
    const editor = this.createEditor()
    const vault = plugin.app.vault
    let version = 1
    await editor.load({
      document: plugin.engine.open(this.source),
      documentId: this.path,
      version: '1',
      engine: plugin.engine,
      projection: this.projection,
      commit: async (change) => {
        const path = this.path
        if (
          this.file.path !== path ||
          String(version) !== change.expectedVersion ||
          vault.getFileByPath(path) !== this.file ||
          (await realpath(resolve(plugin.root, path))) !== resolve(plugin.root, path)
        )
          return null
        if (plugin.app.workspace.getLeavesOfType('markdown').some((l) => l.view.file === this.file))
          return null
        await vault.process(this.file, (actual) => {
          if (this.file.path !== path) throw Error('The project moved. Reopen it to continue.')
          return editedProject(actual, change.expectedSource, change.source)
        })
        return String(++version)
      },
    })
  }
}

class Diagram extends MarkdownRenderChild {
  constructor(plugin, el, content, ctx) {
    super(el)
    this.plugin = plugin
    this.content = content
    this.ctx = ctx
    this.paths = new Set()
    this.serial = 0
    this.alive = false
  }
  position() {
    return this.ctx.getSectionInfo(this.containerEl)?.lineStart
  }
  async source() {
    const file = this.plugin.app.vault.getFileByPath(this.ctx.sourcePath)
    if (!file) throw Error('Open the note to edit this diagram.')
    const line = this.position()
    const { workspace } = this.plugin.app
    const leaf = workspace
      .getLeavesOfType('markdown')
      .find((l) => l.view.file === file && l.view.containerEl.contains(this.containerEl))
    if (!leaf) throw Error('Open the original note to edit this diagram.')
    if (leaf.view.getMode() !== 'source') {
      const state = leaf.getViewState()
      await leaf.setViewState({ ...state, state: { ...state.state, mode: 'source' } })
    }
    const view = leaf.view
    if (!(view instanceof MarkdownView) || view.file !== file) throw Error('The note changed.')
    const position =
      line == null ? locateFence(view.editor.getValue(), this.content).from : line + 1
    view.editor.setCursor({ line: position, ch: 0 })
    view.editor.focus()
    return view
  }
  onload() {
    this.plugin.blocks.add(this)
    this.alive = true
    this.refresh()
  }
  onunload() {
    this.alive = false
    this.serial++
    this.plugin.blocks.delete(this)
    this.containerEl.empty()
  }
  async refresh() {
    const id = ++this.serial
    const active = () => this.alive && this.serial === id
    const { engine, root } = this.plugin
    const el = this.containerEl
    el.empty()
    const wrapper = el.createDiv({ cls: 'isotopo-note' })
    const tools = wrapper.createDiv({ cls: 'isotopo-tools' })
    action(tools, 'Go to source', () => this.source())
    const state = wrapper.createEl('small', { text: 'Loading diagram…' })
    try {
      const ref = this.content.trimStart().startsWith('{') ? JSON.parse(this.content) : null
      const options = { ...ref }
      delete options.focus
      delete options.replay
      let alias
      if (typeof ref?.src === 'string') {
        const noteDir = resolve(root, dirname(this.ctx.sourcePath))
        const original = portable(relative(root, resolve(noteDir, ref.src)))
        if (allowVaultFile(original)) {
          this.paths = new Set([original])
          const vault = this.plugin.app.vault
          const moved = this.plugin.moves.get(original)
          if (!vault.getFileByPath(original) && moved && vault.getFileByPath(moved)) {
            this.paths.add(moved)
            alias = portable(relative(noteDir, resolve(root, moved)))
            options.src = alias
          }
        }
      }
      const data = await loadFence({
        root,
        allow: allowVaultFile,
        file: this.ctx.sourcePath,
        content: ref?.src ? JSON.stringify(options) : this.content,
      })
      if (!active()) return
      this.paths = new Set(data.dependencies.map((p) => portable(relative(root, p))))
      this.project = ref?.src ? [...this.paths][0] : null
      if (alias) {
        this.paths.add(
          portable(relative(root, resolve(root, dirname(this.ctx.sourcePath), ref.src))),
        )
        action(tools, 'Update reference', async () => {
          const next = retarget(this.content, alias)
          const start = this.position()
          const view = await this.source()
          const original = view.editor.getValue()
          const range = locateFence(original, this.content, start)
          const change = updateFence(original, original, this.content, range, next)
          view.editor.replaceRange(
            change.body,
            { line: range.from, ch: 0 },
            { line: range.to, ch: 0 },
          )
        })
      }
      this.format = data.format
      const doc = engine.open(data.source, {
        format: data.format,
        origin: this.project ? 'reference' : 'block',
      })
      const result = await engine.render(doc, { projection: data.projection })
      if (!active()) return
      const viewer = document.createElement('iso-diagram')
      viewer.setAttribute('controlled', '')
      if (data.alt) viewer.setAttribute('alt', data.alt)
      wrapper.append(viewer)
      viewer.show(result, data.projection)
      state.setText(alias ? 'Project moved. Update the reference to ' + alias : data.alt)
      state.hidden = !state.textContent
      if (ref?.src && ref.focus) viewer.select(ref.focus, true)
      let request = 0
      viewer.addEventListener('projectionrequest', async (event) => {
        event.preventDefault()
        const token = ++request
        const view = event.detail.view
        try {
          const next = await engine.render(doc, { projection: view })
          if (active() && token === request) viewer.show(next, view)
        } catch (error) {
          if (active() && token === request) showError(error)
        }
      })
      if (!this.project && this.format !== 'project') {
        const edit = action(tools, 'Edit diagram', async () => {
          const host = await this.source()
          new Draft(this, host, this.content).open()
        })
        edit.addClass('isotopo-edit')
        edit.title = 'Change this block in the note'
      }
      if (this.project) {
        const file = this.plugin.app.vault.getFileByPath(this.project)
        if (file && data.format === 'project' && !Object.keys(options.icons ?? {}).length) {
          const edit = action(tools, 'Edit shared project', () =>
            new ProjectDraft(this.plugin, file, data.source, data.projection).open(),
          )
          edit.addClass('isotopo-edit')
          edit.title = 'Edit the project used by all linked notes'
        } else {
          action(tools, 'Copy project path', () => navigator.clipboard.writeText(this.project))
        }
        if (ref.replay) {
          if (
            typeof ref.replay !== 'string' ||
            isAbsolute(ref.replay) ||
            /[:\\\0]/.test(ref.replay)
          )
            throw Error('Expected a relative MP4 path.')
          const path = await realpath(resolve(root, dirname(this.ctx.sourcePath), ref.replay))
          if (!active()) return
          const rel = portable(relative(root, path))
          const video = this.plugin.app.vault.getFileByPath(rel)
          if (
            !video ||
            !allowVaultFile(rel) ||
            !rel.endsWith('.mp4') ||
            rel.startsWith('../') ||
            isAbsolute(rel)
          )
            throw Error('Choose a local MP4 in this vault.')
          const player = wrapper.createEl('video', {
            attr: { controls: '', preload: 'none', 'aria-label': 'Connection replay' },
          })
          player.hidden = true
          player.src = this.plugin.app.vault.getResourcePath(video)
          const captions = this.plugin.app.vault.getFileByPath(rel.slice(0, -4) + '-en.vtt')
          if (captions) {
            const track = player.createEl('track', {
              attr: { kind: 'captions', label: 'English', srclang: 'en' },
            })
            track.src = this.plugin.app.vault.getResourcePath(captions)
            track.default = true
          }
          const replay = action(tools, 'Play recording', () => {
            player.hidden = !player.hidden
            viewer.hidden = !player.hidden
            replay.setText(player.hidden ? 'Play recording' : 'Back to diagram')
            if (player.hidden) player.pause()
            else return player.play()
          })
          tools.insertBefore(replay, tools.querySelector('.isotopo-edit'))
        }
      }
    } catch (error) {
      if (active()) {
        state.hidden = false
        state.setText(error.message)
        wrapper.createEl('pre', { text: this.content.slice(0, 1400) })
      }
    }
  }
}

export default class TopologyPlugin extends Plugin {
  async onload() {
    const vault = this.app.vault
    this.root = await realpath(vault.adapter.getBasePath())
    this.blocks = new Set()
    this.moves = new Map()
    const url = URL.createObjectURL(new Blob([workerSource], { type: 'text/javascript' }))
    this.engine = createEmbeddedEngine({ spawn: () => new Worker(url), lite })
    this.register(() => {
      this.engine.dispose()
      URL.revokeObjectURL(url)
      this.blocks.clear()
    })
    defineIsoDiagram()
    defineIsoEditor()
    this.registerMarkdownCodeBlockProcessor('isotopo', (content, el, ctx) => {
      ctx.addChild(new Diagram(this, el, content, ctx))
    })
    this.addCommand({
      id: 'phone-views',
      name: 'Save phone views',
      callback: async () => {
        try {
          const note = this.app.workspace.getActiveFile()?.path
          const blocks = [...this.blocks].filter((block) => block.ctx.sourcePath === note)
          if (!blocks.length) throw Error('Open a note with a linked project in Reading view.')
          const saved = await savePhoneViews(
            this,
            note,
            blocks.map((block) => block.content),
          )
          new Notice(
            saved
              ? 'Phone views saved. Sync the project and its new preview.'
              : 'Phone views are up to date.',
          )
        } catch (error) {
          showError(error)
        }
      },
    })
    const changed = (file, oldPath) => {
      if (typeof oldPath !== 'string') oldPath = undefined
      if (oldPath && allowVaultFile(oldPath) && allowVaultFile(file.path)) {
        for (const [from, to] of this.moves) if (to === oldPath) this.moves.set(from, file.path)
        this.moves.set(oldPath, file.path)
      }
      for (const block of this.blocks) {
        if (!block.paths.has(oldPath ?? file.path)) continue
        block.refresh()
      }
    }
    for (const event of ['create', 'modify', 'delete', 'rename'])
      this.registerEvent(vault.on(event, changed))
  }
}
