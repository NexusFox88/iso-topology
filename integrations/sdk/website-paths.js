// The temporary preview is distinct from the committed choice. A focus
// change caused by a pointer leaving the map must not lose the pinned path.
export function bindPaths(root, options = {}) {
  const get = () => [...root.querySelectorAll('button[data-path]')]
  const button = (id) => get().find((b) => b.dataset.path === id)
  const clean = []
  let pinned = null,
    preview = null,
    order = get().map((b) => b.dataset.path)
  const on = (name, fn) => {
    root.addEventListener(name, fn)
    clean.push(() => root.removeEventListener(name, fn))
  }
  function paint(reason) {
    const current = preview ?? pinned
    for (const el of root.querySelectorAll('[data-node],[data-port]')) {
      el.toggleAttribute(
        'data-preview',
        !!current && (el.dataset.port ?? el.dataset.node) === current,
      )
    }
    for (const b of get())
      b.setAttribute('aria-pressed', String(b.dataset.path === pinned))
    options.onPreview?.({ current, pinned, reason })
  }
  function select(id, reason = 'controlled') {
    if (id != null && !button(id)) throw Error('Unknown path ' + id)
    const changed = id !== pinned
    pinned = id
    preview = null
    paint(reason)
    if (changed && reason !== 'controlled') options.onChange?.(id, reason)
  }
  function probe(target) {
    const el = target?.closest?.('button[data-path],a[data-node]')
    const id =
      el && root.contains(el) ? (el.dataset.path ?? el.dataset.node) : null
    if (id === preview) return
    preview = id
    paint('preview')
  }
  on('pointerover', (e) => {
    if (e.pointerType !== 'touch') probe(e.target)
  })
  on('pointerout', (e) => {
    if (e.pointerType !== 'touch') probe(e.relatedTarget)
  })
  on('focusin', (e) => probe(e.target))
  on('focusout', (e) => probe(e.relatedTarget))
  on('click', (e) => {
    const b = e.target.closest('button[data-path]')
    if (b) select(b.dataset.path === pinned ? null : b.dataset.path, 'activate')
  })
  on('keydown', (e) => {
    if (e.key === 'Escape' && pinned) {
      const b = button(pinned)
      b?.focus()
      select(null, 'escape')
      e.stopPropagation()
    }
  })
  const observer = new root.ownerDocument.defaultView.MutationObserver(() => {
    const next = get().map((b) => b.dataset.path)
    if (preview && !next.includes(preview)) preview = null
    if (pinned && !next.includes(pinned)) {
      const id = pinned
      const neighbor = button(
        next[Math.min(order.indexOf(id), next.length - 1)],
      )
      const fallback = neighbor ?? root.querySelector('h3') ?? root
      if (!neighbor) fallback.tabIndex = -1
      fallback.focus()
      select(null, 'removed')
      options.announce?.(id)
    } else paint('refresh')
    order = next
  })
  observer.observe(root, {
    childList: true,
    subtree: true,
    attributes: true,
    attributeFilter: ['data-path'],
  })
  select(options.selected ?? null)
  return {
    select,
    get selected() {
      return pinned
    },
    clearPreview() {
      probe(null)
    },
    dispose() {
      observer.disconnect()
      clean.forEach((fn) => fn())
    },
  }
}
