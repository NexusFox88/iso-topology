// Load editing code only on the client. Keep callbacks fresh without
// rebuilding an active session on every React render or Vue update.
export function bindPanel(element, kind) {
  const editor = kind === 'editor'
  let host,
    last,
    stopped = false,
    generation = 0
  const emitError = (event) => host?.onError?.(event.detail.message)
  const compared = (event) => host?.onCompared?.(event.detail)
  const guard = (event) => host?.onGuard?.(event.detail)
  const step = (event) => host?.onStep?.(event.detail)
  element.addEventListener('diagramerror', emitError)
  element.addEventListener('compared', compared)
  element.addEventListener('draftguard', guard)
  element.addEventListener('stepchange', step)
  const ready = editor
    ? import('./editor.js').then((m) => m.defineIsoEditor())
    : import('./diff.js').then((m) => m.defineIsoDiff())
  const inputs = (doc) => [doc.source, doc.format, doc.origin, doc.readOnly]
  async function update(props) {
    host = props
    const options = editor
      ? [
          props.documentId,
          props.version,
          !!props.commit,
          !!props.readOnly,
          !!props.discard,
          ...inputs(props.document),
        ]
      : [...inputs(props.before), ...inputs(props.after)]
    options.push(props.assets, props.engine, props.projection)
    if (last && options.every((val, i) => val === last[i])) return
    last = options
    const seq = ++generation
    try {
      await ready
      if (stopped || seq !== generation) return
      if (!editor) {
        await element.load(props)
        return
      }
      const doc = props.readOnly ? { ...props.document, readOnly: true } : props.document
      const current = element.snapshot()
      if (
        current &&
        (!props.engine || element.engine === props.engine) &&
        current.documentId === props.documentId &&
        current.version === props.version &&
        current.document.source === doc.source &&
        current.document.readOnly === doc.readOnly &&
        !current.dirty &&
        element.view === (props.projection ?? 'iso') &&
        element.hasCommit === !!props.commit &&
        !props.discard
      )
        return
      await element.load({
        ...props,
        document: doc,
        commit:
          props.commit &&
          ((request) => {
            if (
              stopped ||
              request.documentId !== host.documentId ||
              host.readOnly ||
              host.document.readOnly
            )
              return Promise.resolve(null)
            return host.commit?.(request) ?? Promise.resolve(null)
          }),
        notify: (event) => {
          if (stopped || event.documentId !== host.documentId) return
          host.notify?.(event)
          if (event.type === 'conflict' || event.type === 'diagnostics')
            host.onError?.(event.message)
        },
      })
    } catch (error) {
      if (!stopped && seq === generation) {
        last = undefined
        host.onError?.(error.message)
      }
    }
  }
  return {
    update,
    stop() {
      stopped = true
      element.removeEventListener('diagramerror', emitError)
      element.removeEventListener('compared', compared)
      element.removeEventListener('draftguard', guard)
      element.removeEventListener('stepchange', step)
      if (!editor || !element.snapshot?.()?.saving) element.close?.()
    },
  }
}
