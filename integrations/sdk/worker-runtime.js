// Classic worker. A new worker owns one Go runtime. Never run two different
// wasm_exec versions or two global Go entry points in the same scope.
const mark = (stage) => postMessage({ stage })
async function start({ engine, runtime, reload, bytes }) {
  if (self.isotopoBridge) throw Error('Engine is already running.')
  if (!bytes) importScripts(runtime)
  const go = new Go()
  // SVG and layout buffers are short-lived. Leave room for one more
  // projection between collections, bounded by a per-worker soft GC limit.
  go.env.GOGC = '200'
  go.env.GOMEMLIMIT = '128MiB'
  mark('downloading')
  let buffer = bytes
  if (!bytes) {
    const response = await fetch(engine, {
      cache: reload ? 'reload' : 'default',
      mode: 'same-origin',
      redirect: 'error',
    })
    if (!response.ok) throw Error('Engine download failed (' + response.status + ').')
    buffer = await response.arrayBuffer()
  }
  mark('downloaded')
  const magic = new Uint8Array(buffer)
  if (magic[0] === 31 && magic[1] === 139) {
    if (!self.DecompressionStream)
      throw Error('Serve the uncompressed WebAssembly build in this browser.')
    const stream = new Blob([buffer]).stream().pipeThrough(new DecompressionStream('gzip'))
    buffer = await new Response(stream).arrayBuffer()
  }
  mark('decompressed')
  const { instance } = await WebAssembly.instantiate(buffer, go.importObject)
  mark('instantiated')
  go.run(instance).then(() => fatal(Error('Renderer exited.')), fatal)
  if (typeof self.isotopoBridge !== 'function')
    throw Error('Renderer did not register its entry point.')
  mark('registered')
  const hello = JSON.parse(self.isotopoBridge('{"protocol":1,"operation":"capabilities"}'))
  if (hello.protocol !== 1 || !hello.capabilities) throw Error('Protocol handshake failed.')
  postMessage({ ready: true })
}

function fatal(e) {
  postMessage({ fatal: String(e?.message ?? e) })
}
self.onmessage = ({ data }) => {
  if (data.init) {
    start(data.init).catch(fatal)
    return
  }
  try {
    const invoke =
      data.request.operation === 'edit' && self.isotopoEditSource
        ? self.isotopoEditSource
        : self.isotopoBridge
    const reply = JSON.parse(invoke(JSON.stringify(data.request)))
    postMessage({ id: data.id, reply })
  } catch (e) {
    fatal(e)
  }
}
