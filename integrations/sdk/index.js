import { projectFields } from './project.js'
// Transport-independent document and editing contract. Keep the original text
// as the authority, including CRLF, comments and fields unknown to this host.
export class DiagramError extends Error {
  constructor(code, message, path = '$') {
    super(message)
    this.name = 'DiagramError'
    this.code = code
    this.path = path
  }
}

export function open(source, { format = 'project', origin = 'file' } = {}) {
  if (typeof source !== 'string' || !source.trim())
    throw new DiagramError('invalidInput', 'Expected a non-empty source string.', 'source')
  if (
    !['project', 'yaml', 'json'].includes(format) ||
    !['file', 'block', 'reference'].includes(origin)
  )
    throw new DiagramError('unsupported', 'Unsupported document type.')
  if (new TextEncoder().encode(source).length > 2097152)
    throw new DiagramError('limitExceeded', 'Use the CLI for files above 2 MiB.', 'source')
  let version
  if (format === 'project') {
    let data
    try {
      data = projectFields(source).value
    } catch {
      throw new DiagramError('invalidInput', 'Cannot parse project JSON.', 'source')
    }
    version = data?.version
    if (!Number.isSafeInteger(version) || version < 1)
      throw new DiagramError('invalidInput', 'Invalid project version.', 'version')
    if (version === 1 && (typeof data.source !== 'string' || !data.source.trim()))
      throw new DiagramError('invalidInput', 'Project has no source.', 'source')
  }
  return Object.freeze({
    source,
    format,
    origin,
    version,
    readOnly: version > 1 || origin === 'reference',
  })
}

export function unwrap(response) {
  if (response?.protocol !== 1) throw new DiagramError('unsupported', 'Expected protocol 1.')
  if (response.error) {
    const { code, message, path } = response.error
    throw Object.assign(new DiagramError(code, message, path), { issues: response.issues ?? [] })
  }
  return response
}

export function createClient(transport) {
  let closed = false
  async function invoke(request, signal) {
    if (closed || signal?.aborted) throw new DiagramError('cancelled', 'Request cancelled.')
    const result = unwrap(await transport.send({ protocol: 1, ...request }, signal))
    if (closed || signal?.aborted) throw new DiagramError('cancelled', 'Request cancelled.')
    return result
  }
  function request(document, projection) {
    if (document.version > 1)
      throw new DiagramError(
        'unsupported',
        'Newer project. Keep the original and upgrade the engine.',
        'version',
      )
    return { source: document.source, format: document.format, projection }
  }
  return {
    open,
    async review() {
      throw new DiagramError('unsupported', 'Use the native engine for reviews.')
    },
    async verify() {
      throw new DiagramError('unsupported', 'Use the native engine for policies.')
    },
    async animateChanges() {
      throw new DiagramError('unsupported', 'Use the native engine for replay.')
    },

    async capabilities({ signal } = {}) {
      return (await invoke({ operation: 'capabilities' }, signal)).capabilities
    },
    async render(document, { projection = 'iso', signal } = {}) {
      return invoke({ ...request(document, projection), operation: 'render' }, signal)
    },
    async edit(document, operations, { signal, expectedSource = document.source } = {}) {
      if (document.readOnly) throw new DiagramError('unsupported', 'This document is read-only.')
      if (expectedSource !== document.source)
        throw new DiagramError('conflict', 'The document changed.')
      if (!Array.isArray(operations) || !operations.length)
        throw new DiagramError('invalidInput', 'Supply at least one edit.')
      let draft = document
      for (const edit of operations) {
        const result = await invoke({ ...request(draft), operation: 'edit', edit }, signal)
        let source = result.source
        if (draft.format === 'project') {
          try {
            source = projectFields(draft.source).replace({
              source,
              layout_state: result.layout_state,
            })
          } catch (e) {
            throw new DiagramError('invalidInput', e.message, 'source')
          }
        }
        draft = open(source, draft)
      }
      return draft
    },
    dispose() {
      if (!closed) transport.dispose()
      closed = true
    },
  }
}
