import { paperColor, darkPaper } from './brand.mjs'
// The workbench contributes file operations. The SDK still owns selection,
// viewport transforms, field validation and the native edit transaction.
import { decorate } from './workbench-style.js'

export function workbench(editor, diff, call, current, report) {
  const $ = (selector) => document.querySelector(selector)
  const view = editor.viewer
  const field = editor.field
  const canvas = view.el('main')
  const item = () => field('item').value
  const node = () => item().startsWith('node:') && item().slice(5)
  const button = (id, caption, icon, title) => {
    const el = document.createElement('button')
    el.id = id
    el.type = 'button'
    el.title = title ?? caption
    el.setAttribute('aria-label', caption)
    el.innerHTML = `<svg aria-hidden="true" class="symbol" viewBox="0 0 24 24"><path d="${icon}"/></svg>`
    if (!title) el.append(caption)
    return el
  }
  const add = button('add', 'Add node', 'M4 12h16M12 4v16')
  const connect = button('connect', 'Connect', 'M2 14h7v7H2zM15 3h7v7h-7zM9 17h3V6h3')
  const undo = button('undo', 'Undo', 'M8 5 3 10l5 5M4 10h11a6 6 0 0 1 6 6v3', 'Undo')
  const redo = button('redo', 'Redo', 'M16 5l5 5-5 5M20 10H9a6 6 0 0 0-6 6v3', 'Redo')
  const tools = document.createElement('div')
  tools.className = 'tools'
  tools.append(add, connect, undo, redo)
  view.el('header').insertBefore(tools, view.el('.zoom'))
  const duplicate = button('duplicate', 'Duplicate', 'M9 9h12v12H9z M4 15H3V3h12v2')
  const remove = button('remove', 'Delete', 'M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7M14 10v7')
  const row = document.createElement('div')
  row.className = 'commands'
  row.append(duplicate, remove)
  editor.el('.fields').append(row)
  const guide = document.createElement('div')
  guide.className = 'guide'
  guide.setAttribute('role', 'status')
  editor.el('aside').prepend(guide)
  const rename = document.createElement('form')
  rename.id = 'rename'
  rename.hidden = true
  rename.innerHTML =
    '<input aria-label="Rename node" autocomplete="off"><button class="primary">Apply</button><button type="button" aria-label="Cancel rename">×</button>'
  document.body.append(rename)
  const input = rename.querySelector('input')
  const save = $('#saveProject')
  const state = $('#state')
  const compare = $('#compare')
  let connecting = false,
    from = '',
    locked = false,
    committing = false
  const blocked = () =>
    !editor.result ||
    editor.busy ||
    editor.pending ||
    locked ||
    !$('#reload').hidden ||
    !rename.hidden
  const caption = (id) => editor.result.labels?.[id] || id
  const run = async (fn) => {
    if (locked) return
    locked = true
    refresh()
    try {
      await fn()
    } catch (error) {
      report(error.message)
    } finally {
      locked = false
      refresh()
    }
  }
  function choose(value) {
    field('item').value = value
    editor.inspect()
    editor.controls()
    refresh()
  }
  function setPaper(view, svg) {
    const paper = paperColor(svg)
    view.style.setProperty('--ink-on-paper', darkPaper(svg) ? '#81e1ce' : '#006857')
    if (paper) view.style.setProperty('--iso-paper', paper)
    else view.style.removeProperty('--iso-paper')
  }
  diff.addEventListener('compared', () => {
    diff.panes.forEach((pane, i) => setPaper(pane, diff.results[i].svg))
  })
  function refresh() {
    const data = current()
    if (!data || !editor.result) return
    const { practice, dirty } = data
    const selected = node()
    const inactive = blocked()
    $('#source').hidden = practice || !diff.hidden
    $('#agent').hidden = practice || !diff.hidden
    for (const el of [$('#source'), $('#agent'), $('#home')]) el.disabled = inactive
    save.textContent = practice ? 'Save as…' : 'Save'
    save.disabled = inactive || (!dirty && !practice)
    state.textContent =
      editor.pending || !rename.hidden
        ? 'Editing'
        : practice
          ? dirty
            ? 'Unsaved draft'
            : 'Practice copy'
          : dirty
            ? 'Unsaved changes'
            : 'Saved'
    state.classList.toggle('dirty', dirty)
    const { nodes, connections = [] } = editor.result
    $('header strong').textContent =
      nodes.length +
      (nodes.length === 1 ? ' node' : ' nodes') +
      ' · ' +
      connections.length +
      (connections.length === 1 ? ' connection' : ' connections')
    add.disabled = duplicate.disabled = remove.disabled = inactive || !editor.canEdit
    duplicate.hidden = !selected
    connect.disabled = add.disabled || nodes.length < 2
    connect.title =
      nodes.length < 2 ? 'Add another node to connect it' : 'Choose two nodes to draw a connection'
    connect.lastChild.textContent = connecting ? 'Cancel' : 'Connect'
    connect.setAttribute('aria-pressed', String(connecting))
    undo.disabled = inactive || !data.canUndo
    redo.disabled = inactive || !data.canRedo
    if (!rename.hidden) {
      $('#options').disabled = compare.disabled = true
    }
    guide.hidden = !connecting && !!item()
    guide.textContent = connecting
      ? (from ? 'Select a destination for ' + caption(from) + '. ' : 'Select the first node. ') +
        'Esc to cancel.'
      : nodes.length === 1
        ? 'Add a second node, then choose Connect.'
        : practice && !dirty && nodes.includes('build')
          ? 'Double-click the orange Build 02 to rename it.'
          : 'Double-click to rename. Drag a node to move it. Select a line to rewire it.'
    if (editor.pending) editor.el('.advice').textContent = 'Enter to apply · Esc to cancel'
    if (field('item').options.length) field('item').options[0].text = 'Find a node or connection'
    setPaper(view, editor.result.svg)
    canvas.classList.toggle('connecting', connecting)
  }
  function stop() {
    connecting = false
    from = ''
    refresh()
  }
  const edit = async (op, select) => {
    if (blocked() || !editor.canEdit) return
    stop()
    const previous = editor.result
    await editor.apply([op])
    if (editor.result === previous) return
    const value = select?.(previous, editor.result)
    choose(value || '')
    if (value?.startsWith('node:')) beginRename()
  }
  const newNode = (before, after) => {
    const id = after.nodes.find((n) => !before.nodes.includes(n))
    return id && 'node:' + id
  }
  add.onclick = () => edit({ kind: 'add', target: 'node', id: node() || '' }, newNode)
  duplicate.onclick = () =>
    node() && edit({ kind: 'duplicate', target: 'node', id: node() }, newNode)
  remove.onclick = () => {
    if (blocked() || !item()) return
    const edge = editor.edge()
    const count = editor.result.connections?.filter((c) => [c.from, c.to].includes(node())).length
    if (!edge && count) {
      const confirm = document.createElement('dialog')
      const note = document.createElement('p')
      note.textContent =
        'Delete ' +
        caption(node()) +
        ' and ' +
        count +
        (count === 1 ? ' connection?' : ' connections?')
      const cancel = document.createElement('button')
      cancel.textContent = 'Cancel'
      cancel.onclick = () => confirm.close()
      const yes = document.createElement('button')
      yes.className = 'primary'
      yes.textContent = 'Delete'
      const id = node(),
        before = editor.result
      yes.onclick = () => {
        confirm.close()
        if (before === editor.result) edit({ kind: 'delete', target: 'node', id })
      }
      confirm.onclose = () => confirm.remove()
      confirm.append(note, cancel, yes)
      document.body.append(confirm)
      confirm.showModal()
      return
    }
    edit(
      edge
        ? { kind: 'delete', target: 'edge', ci: edge.index }
        : { kind: 'delete', target: 'node', id: node() },
    )
  }
  connect.onclick = () => {
    if (connecting) return stop()
    connecting = true
    from = node() || ''
    refresh()
  }
  function selected() {
    if (connecting && !editor.busy) {
      if (!node()) return stop()
      if (!from) from = node()
      else if (node() !== from) {
        const fields = { from, to: node() }
        return edit(
          { kind: 'add-edge', fields },
          (_, after) => 'edge:' + after.connections.at(-1).index,
        )
      }
    }
    refresh()
  }
  for (const type of ['selectionchange', 'wireselect', 'clearitem'])
    view.addEventListener(type, selected)
  field('item').addEventListener('change', selected)
  editor.el('.clear').addEventListener('click', stop)
  function position() {
    const rect = view.el('section svg rect')?.getBoundingClientRect()
    if (!rect) return
    rename.style.left =
      Math.max(
        8,
        Math.min(
          innerWidth - rename.offsetWidth - 8,
          rect.x + (rect.width - rename.offsetWidth) / 2,
        ),
      ) + 'px'
    rename.style.top =
      Math.max(
        8,
        Math.min(
          innerHeight - rename.offsetHeight - 8,
          rect.top > rename.offsetHeight + 80
            ? rect.top - rename.offsetHeight - 6
            : rect.bottom + 6,
        ),
      ) + 'px'
  }
  function beginRename() {
    if (!node() || blocked() || connecting || !editor.canEdit) return
    rename.hidden = false
    input.value = field('label').value
    editor.inert = true
    editor.toggleAttribute('renaming', true)
    position()
    input.focus()
    input.select()
    refresh()
  }
  let previewTimer,
    previewRevision = 0,
    picture
  function clearPreview() {
    clearTimeout(previewTimer)
    previewRevision++
    view.el('.rename-preview')?.remove()
    if (picture) URL.revokeObjectURL(picture)
    picture = undefined
  }
  input.oninput = () => {
    clearTimeout(previewTimer)
    const ticket = ++previewRevision
    previewTimer = setTimeout(async () => {
      try {
        const svg = await call('previewLabel', {
          node: node(),
          label: input.value,
          projection: editor.view,
        })
        if (ticket !== previewRevision) return
        const image = new Image()
        image.className = 'rename-preview'
        image.alt = ''
        clearPreview()
        picture = URL.createObjectURL(new Blob([svg], { type: 'image/svg+xml' }))
        image.src = picture
        view.el('section svg').before(image)
      } catch {
        /* The Apply action reports any validation errors. */
      }
    }, 175)
  }
  function endRename() {
    if (rename.hidden) return
    rename.hidden = true
    clearPreview()
    editor.toggleAttribute('renaming', false)
    editor.inert = false
    canvas.focus({ preventScroll: true })
    $('#options').disabled = compare.disabled = blocked()
    refresh()
  }
  rename.onsubmit = (e) => {
    e.preventDefault()
    endRename()
    field('label').value = input.value
    editor.el('form').requestSubmit()
  }
  rename.lastChild.onclick = endRename
  window.addEventListener('resize', position)
  canvas.addEventListener('dblclick', beginRename)
  // Connect accepts either two clicks or a single drag between faces.
  let wire
  const cancelWire = () => {
    wire?.path.remove()
    wire = undefined
  }
  canvas.addEventListener(
    'pointerdown',
    (e) => {
      const id = e.target.dataset.id
      if (!connecting || !id || e.button !== 0 || blocked()) return
      e.stopImmediatePropagation()
      e.preventDefault()
      canvas.setPointerCapture(e.pointerId)
      const layer = view.el('section svg')
      const inverse = layer.getScreenCTM().inverse()
      const a = new DOMPoint(e.clientX, e.clientY).matrixTransform(inverse)
      const path = document.createElementNS(layer.namespaceURI, 'path')
      path.setAttribute('class', 'guide-wire')
      layer.append(path)
      wire = { id, a, inverse, path, pointer: e.pointerId }
    },
    true,
  )
  canvas.addEventListener(
    'pointermove',
    (e) => {
      if (wire?.pointer !== e.pointerId) return
      const b = new DOMPoint(e.clientX, e.clientY).matrixTransform(wire.inverse)
      wire.path.setAttribute('d', 'M' + wire.a.x + ' ' + wire.a.y + 'L' + b.x + ' ' + b.y)
    },
    true,
  )
  canvas.addEventListener(
    'pointerup',
    (e) => {
      if (wire?.pointer !== e.pointerId) return
      e.stopImmediatePropagation()
      const end = view.shadowRoot.elementFromPoint(e.clientX, e.clientY)?.dataset.id
      const start = wire.id
      cancelWire()
      if (!connecting || !end || blocked()) return
      if (start !== end) from = start
      choose('node:' + end)
      selected()
    },
    true,
  )
  canvas.addEventListener('lostpointercapture', cancelWire)
  canvas.addEventListener('pointercancel', cancelWire)
  const history = (action) =>
    run(async () => {
      stop()
      await call(action)
    })
  undo.onclick = () => history('undo')
  redo.onclick = () => history('redo')
  save.onclick = () =>
    run(async () => {
      const data = current()
      const result = await call('saveProject', { projection: editor.view })
      if (data === current()) Object.assign(data, result)
    })
  $('#home').onclick = () => run(() => call('start'))
  $('#source').onclick = () => run(() => call('source', { narrow: innerWidth < 790 }))
  $('#agent').onclick = () => {
    $('#prompt pre').textContent = current().prompt
    $('#prompt').hidden = !$('#prompt').hidden
    $('#copyPrompt').textContent = 'Copy prompt'
  }
  $('#closePrompt').onclick = () => {
    $('#prompt').hidden = true
  }
  $('#copyPrompt').onclick = () =>
    run(async () => {
      await call('copyPrompt')
      $('#copyPrompt').textContent = 'Copied · Paste into chat'
    })
  function key(e) {
    if (e.isComposing || editor.hidden || !editor.result || document.querySelector('dialog[open]'))
      return
    const key = e.key.toLowerCase()
    const mod = e.ctrlKey || e.metaKey
    if (mod && key === 's' && !e.shiftKey) {
      e.preventDefault()
      if (committing) return
      committing = true
      const apply = async () => {
        if (!rename.hidden) rename.requestSubmit()
        else if (editor.pending) editor.el('form').requestSubmit()
        if (editor.busy)
          await new Promise((resolve) => {
            // Even a rejected edit ends the wait. A failed field validation
            // keeps the draft guard on, so it cannot serve as a completion event.
            const observer = new MutationObserver(() => {
              if (editor.busy) return
              observer.disconnect()
              resolve()
            })
            observer.observe(editor.el('output'), { childList: true })
          })
        if (!editor.pending && !editor.el('[role=alert]').textContent) save.click()
      }
      apply().finally(() => {
        committing = false
      })
      return
    }
    if (key === 'escape' && !$('#prompt').hidden) {
      $('#closePrompt').click()
      $('#agent').focus()
      return
    }
    if (key === 'escape' && (!rename.hidden || connecting)) {
      e.preventDefault()
      endRename()
      stop()
      return
    }
    if (blocked()) return
    if (key === 'f2' && node()) beginRename()
    else if (/INPUT|SELECT|TEXTAREA/.test(e.composedPath()[0].tagName)) return
    else if (mod && key === 'd') duplicate.click()
    else if (mod && ['z', 'y'].includes(key)) (key === 'y' || e.shiftKey ? redo : undo).click()
    else if (key === 'delete' || key === 'backspace') remove.click()
    else return
    e.preventDefault()
  }
  window.addEventListener('keydown', key, true)
  decorate(editor, diff)
  return { refresh, stop, editing: () => !rename.hidden, endRename }
}
