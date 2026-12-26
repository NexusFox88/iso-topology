import { DiagramError } from './index.js'

// The host owns persistence. Its commit callback must compare the expected
// version and bytes and apply one atomic, undoable change or return null.
export function createSession({
  engine,
  documentId,
  document,
  version,
  commit,
  notify = () => {},
  historyLimit = 24,
}) {
  if (
    typeof documentId !== 'string' ||
    !documentId ||
    typeof version !== 'string' ||
    !version ||
    !Number.isInteger(historyLimit) ||
    historyLimit < 1 ||
    historyLimit > 100
  )
    throw new DiagramError(
      'invalidInput',
      'A document ID, host version and bounded history are required.',
    )
  let base = document,
    current = document,
    revision = 0,
    serial = 0,
    disposed = false,
    saving = false,
    active,
    selected = ''
  const past = [],
    future = []
  const conflict = (message) => new DiagramError('conflict', message)
  function assertActive() {
    if (disposed) throw new DiagramError('cancelled', 'The session has closed.')
  }
  function idle() {
    assertActive()
    if (saving) throw conflict('Save in progress. Keep the draft open.')
  }
  function snapshot() {
    return Object.freeze({
      documentId,
      revision,
      version,
      document: current,
      dirty: current.source !== base.source,
      selected,
      canUndo: past.length > 0,
      canRedo: future.length > 0,
      saving,
    })
  }
  function emit(type, requestId, detail = {}) {
    const event = Object.freeze({
      ...detail,
      type,
      requestId,
      documentId,
      origin: current.origin,
      revision,
    })
    // A throwing observer cannot roll back a successful host write.
    try {
      notify(event)
    } catch (e) {
      globalThis.reportError?.(e)
    }
  }
  function cancel() {
    active?.abort()
    active = undefined
  }
  function change(next, requestId) {
    current = next
    revision++
    emit('change', requestId, { document: next })
    return snapshot()
  }
  function history(from, to) {
    idle()
    cancel()
    if (!from.length) return snapshot()
    to.push(current)
    return change(from.pop(), ++serial)
  }
  function push(value) {
    past.push(value)
    if (past.length > historyLimit) past.shift()
    future.length = 0
  }
  function reload(value, newVersion, { discard = false } = {}) {
    idle()
    if (
      !newVersion ||
      typeof newVersion !== 'string' ||
      value.format !== document.format ||
      value.origin !== document.origin
    )
      throw new DiagramError('invalidInput', 'Supply the current host document and version.')
    if (!discard && current.source !== base.source)
      throw conflict('Draft not saved. Compare or save a copy before reloading.')
    cancel()
    base = value
    version = newVersion
    past.length = future.length = 0
    selected = ''
    return change(base, ++serial)
  }
  emit('ready', ++serial)
  return {
    snapshot,
    reload,
    undo: () => history(past, future),
    redo: () => history(future, past),
    select(id) {
      assertActive()
      if (id === selected) return
      selected = id
      emit('selectionChange', ++serial, { id })
    },
    async edit(operations, { expectedRevision = revision, signal } = {}) {
      idle()
      if (expectedRevision !== revision) throw conflict('The draft has changed.')
      if (current.readOnly) throw new DiagramError('unsupported', 'The document is read-only.')
      if (signal?.aborted) throw new DiagramError('cancelled', 'Edit cancelled.')
      cancel()
      const controller = (active = new AbortController())
      const abort = () => controller.abort()
      signal?.addEventListener('abort', abort, { once: true })
      const id = ++serial
      try {
        const next = await engine.edit(current, operations, {
          signal: controller.signal,
          expectedSource: current.source,
        })
        if (
          disposed ||
          controller.signal.aborted ||
          active !== controller ||
          revision !== expectedRevision
        )
          throw new DiagramError('cancelled', 'Draft superseded.')
        if (next.source === current.source) return snapshot()
        push(current)
        return change(next, id)
      } catch (e) {
        if (!disposed && !controller.signal.aborted)
          emit('diagnostics', id, { code: e.code ?? 'runtimeFailed', message: e.message })
        throw e
      } finally {
        signal?.removeEventListener('abort', abort)
        if (active === controller) active = undefined
      }
    },
    async save({ expectedRevision = revision } = {}) {
      idle()
      if (expectedRevision !== revision || active)
        throw conflict('Wait for the current edit before saving.')
      if (current.readOnly || !commit)
        throw new DiagramError('unsupported', 'This host does not support saving.')
      if (base.source === current.source) return snapshot()
      const id = ++serial
      saving = true
      try {
        emit('saveRequest', id)
        const nextVersion = await commit(
          Object.freeze({
            documentId,
            expectedVersion: version,
            expectedSource: base.source,
            source: current.source,
            revision,
            requestId: id,
          }),
        )
        if (typeof nextVersion !== 'string' || !nextVersion || nextVersion === version)
          throw conflict('The host changed. Compare, reload or save the draft separately.')
        version = nextVersion
        base = current
        saving = false
        emit('saved', id, { version })
        return snapshot()
      } catch (e) {
        emit(e.code === 'conflict' ? 'conflict' : 'diagnostics', id, {
          code: e.code ?? 'runtimeFailed',
          message: e.message,
        })
        throw e
      } finally {
        saving = false
      }
    },
    dispose() {
      if (disposed) return
      idle()
      disposed = true
      cancel()
      past.length = future.length = 0
      emit('dispose', ++serial)
    },
  }
}
