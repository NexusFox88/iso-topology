import { Platform, Plugin, MarkdownRenderChild } from 'obsidian'
import { reference, previewPath, readProject, readViews } from './phone.mjs'

function button(doc, label, click) {
  const el = doc.createElement('button')
  el.type = 'button'
  el.textContent = label
  el.onclick = click
  return el
}

class PhoneView extends MarkdownRenderChild {
  constructor(el, plugin, ctx, content) {
    super(el)
    this.plugin = plugin
    this.ctx = ctx
    this.content = content
    this.generation = 0
  }
  onload() {
    this.plugin.views.add(this)
    // Obsidian can keep a hidden copy in the navigation stack.
    this.observer = new IntersectionObserver(
      ([entry]) => {
        this.visible = entry.isIntersecting
        this.refresh()
      },
      { rootMargin: '150px 0px' },
    )
    this.observer.observe(this.containerEl)
  }
  onunload() {
    this.observer?.disconnect()
    this.plugin.views.delete(this)
    this.clear()
  }
  clear() {
    this.generation++
    const height = this.containerEl.clientHeight
    this.containerEl.replaceChildren()
    if (height && !this.visible && this.plugin.views.has(this)) {
      const spacer = this.containerEl.ownerDocument.createElement('div')
      spacer.style.height = height + 'px'
      this.containerEl.append(spacer)
    }
  }
  async refresh() {
    this.clear()
    const doc = this.containerEl.ownerDocument
    if (doc.hidden || !this.visible || !this.plugin.views.has(this)) return
    const generation = this.generation
    const current = () => generation === this.generation
    const box = doc.createElement('div')
    box.className = 'iso-phone'
    this.containerEl.append(box)
    const status = doc.createElement('div')
    status.setAttribute('role', 'status')
    status.textContent = 'Checking phone views…'
    box.append(status)
    const fail = (message) => {
      if (!current()) return
      status.textContent = message
      box.replaceChildren(
        status,
        button(doc, 'Retry', () => this.refresh()),
      )
    }
    try {
      const { vault } = this.plugin.app
      let ref
      try {
        ref = reference(this.ctx.sourcePath, this.content)
      } catch (error) {
        status.textContent =
          error instanceof SyntaxError ? 'Check the diagram reference on desktop.' : error.message
        return
      }
      this.project = ref.project
      const { hash } = await readProject(vault, ref.project)
      if (!current()) return
      this.preview = previewPath(ref.project, hash)
      const views = await readViews(vault, ref.project, hash)
      if (!current()) return
      if ((await readProject(vault, ref.project)).hash !== hash)
        throw Error('The project changed. Retry when sync finishes.')
      if (!current()) return

      const frame = doc.createElement('div')
      frame.className = 'iso-phone-frame'
      const image = doc.createElement('img')
      image.onerror = () => fail('Cannot open this preview. Sync the original file again.')
      const paper = doc.createElement('div')
      paper.append(image)
      frame.append(paper)
      const controls = doc.createElement('div')
      controls.className = 'iso-phone-actions'
      const zoom = button(doc, 'Enlarge', () => {
        this.enlarged = !this.enlarged
        resize()
      })
      const resize = (x = 0.5, y = 0.5) => {
        frame.classList.toggle('iso-phone-large', !!this.enlarged)
        zoom.textContent = this.enlarged ? 'Fit' : 'Enlarge'
        frame.scrollTo(
          frame.scrollWidth * x - frame.clientWidth / 2,
          frame.scrollHeight * y - frame.clientHeight / 2,
        )
      }
      image.onload = () => resize()
      image.onclick = (event) => {
        event.stopPropagation()
        if (this.enlarged) return
        const bounds = image.getBoundingClientRect()
        this.enlarged = true
        resize(
          (event.clientX - bounds.left) / bounds.width,
          (event.clientY - bounds.top) / bounds.height,
        )
      }
      const show = (projection) => {
        this.view = projection
        const name = projection === 'top' ? 'Plan' : 'Isometric'
        status.textContent = name + ' view · Read only'
        status.title = 'Project ' + hash.slice(0, 12)
        image.alt =
          projection === ref.projection && ref.alt
            ? ref.alt
            : name + ' view of ' + ref.project.split('/').pop()
        image.src = 'data:image/png;base64,' + views[projection]
        toggle.textContent = projection === 'top' ? 'Show isometric' : 'Show plan'
        resize()
      }
      const toggle = button(doc, '', () => show(this.view === 'top' ? 'iso' : 'top'))
      controls.append(toggle, zoom)
      box.replaceChildren(frame, controls, status)
      show(this.view ?? ref.projection)
    } catch (error) {
      fail(error.message)
    }
  }
}

// This companion never registers a second processor alongside Desktop.
export default class PhoneReader extends Plugin {
  onload() {
    if (!Platform.isMobile) return
    this.views = new Set()
    this.registerMarkdownCodeBlockProcessor('isotopo', (content, el, ctx) => {
      ctx.addChild(new PhoneView(el, this, ctx, content))
    })
    const changed = (file, old) => {
      for (const view of this.views) {
        if (
          [file.path, typeof old === 'string' ? old : null].some(
            (path) =>
              path &&
              (path === view.project || path === view.preview || path === view.ctx.sourcePath),
          )
        )
          view.refresh()
      }
    }
    for (const event of ['modify', 'delete', 'rename', 'create'])
      this.registerEvent(this.app.vault.on(event, changed))
    this.registerDomEvent(activeDocument, 'visibilitychange', () => {
      for (const view of this.views) view.refresh()
    })
    this.register(() => {
      for (const view of this.views) view.onunload()
      this.views.clear()
    })
  }
}
