import { createClient, DiagramError } from './index.js'

export function createWorkerEngine({ assets, timeout = 8000, onStage = () => {} }) {
  const base = new URL(assets, document.baseURI)
  if (base.origin !== location.origin)
    throw new DiagramError('assetDenied', 'Serve the engine locally.')
  if (!base.pathname.endsWith('/')) base.pathname += '/'
  const asset = (name) => new URL(name, base).href
  const pending = new Map()
  let id = 0,
    reload = false,
    worker,
    ready = false,
    full = false,
    dead = false,
    timer
  function terminate() {
    clearTimeout(timer)
    worker?.terminate()
    worker = undefined
    ready = false
  }
  function rejectAll(code, message) {
    terminate()
    reload = true
    for (const job of [...pending.values()]) job.reject(new DiagramError(code, message))
  }
  function flush() {
    if (!pending.size || dead) return
    if (!worker) {
      onStage(full ? 'loading-full' : 'loading-lite')
      let instance
      try {
        instance = new Worker(asset('worker-runtime.js'))
      } catch (e) {
        rejectAll('runtimeFailed', e.message)
        return
      }
      worker = instance
      timer = setTimeout(() => rejectAll('runtimeFailed', 'Renderer startup timed out.'), timeout)
      instance.onmessage = ({ data }) => {
        if (worker !== instance) return
        if (data.stage) {
          onStage(data.stage)
          return
        }
        if (data.fatal) return rejectAll('runtimeFailed', data.fatal)
        if (data.ready) {
          clearTimeout(timer)
          ready = true
          reload = false
          onStage('ready')
          flush()
          return
        }
        const job = pending.get(data.id)
        if (!job) return
        if (data.reply?.needsFullEngine) {
          if (full) return rejectAll('unsupported', 'Advanced layout is unavailable.')
          terminate()
          full = true
          for (const task of pending.values()) task.sent = false
          flush()
          return
        }
        job.resolve(data.reply)
      }
      instance.onerror = (e) => {
        if (worker === instance) rejectAll('runtimeFailed', e.message || 'Cannot load the worker.')
      }
      const engine =
        (full ? 'engine' : 'lite') + (globalThis.DecompressionStream ? '.wasm.gz' : '.wasm')
      instance.postMessage({
        init: { reload, engine: asset(engine), runtime: asset('wasm_exec.js') },
      })
    }
    if (ready)
      for (const [id, job] of pending) {
        if (job.sent) continue
        job.sent = true
        try {
          worker.postMessage({ id, request: job.request })
        } catch (e) {
          job.reject(new DiagramError('invalidInput', e.message))
        }
      }
  }
  return createClient({
    send(request, signal) {
      return new Promise((resolve, reject) => {
        const key = ++id
        const abort = () => {
          const sent = pending.get(key)?.sent
          finish(reject, new DiagramError('cancelled', 'Request cancelled.'))
          // A synchronous Go call cannot process a cancel message. Stop an
          // otherwise idle worker without interrupting other clients.
          if (sent && !pending.size) terminate()
        }
        const deadline = setTimeout(
          () => rejectAll('runtimeFailed', 'Render timed out.'),
          timeout * 3,
        )
        function finish(fn, value) {
          clearTimeout(deadline)
          signal?.removeEventListener('abort', abort)
          pending.delete(key)
          fn(value)
        }
        pending.set(key, {
          request,
          resolve: (v) => finish(resolve, v),
          reject: (e) => finish(reject, e),
        })
        signal?.addEventListener('abort', abort, { once: true })
        flush()
      })
    },
    dispose() {
      dead = true
      rejectAll('cancelled', 'Engine disposed.')
    },
  })
}
