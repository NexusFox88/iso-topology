// Implements the service-hop rules documented by jaegertracing/jaeger
// (internal/servicehops at 8b9e01739dd842350787c7cc7154c0d9b347751a, Apache-2.0).
// This module works on private input. Exporters must use the sharing projection.
import { traceChoices, selectTrace } from './input.js'

const remoteKeys = [
  'server.service.name',
  'service.peer.name',
  'peer.service.name',
  'peer.service',
  'messaging.destination.name',
  'db.namespace',
  'db.name',
  'db.system.name',
  'db.system',
  'server.address',
]
const kinds = ['UNSPECIFIED', 'INTERNAL', 'SERVER', 'CLIENT', 'PRODUCER', 'CONSUMER']
const cmp = (a, b) => (a < b ? -1 : a > b ? 1 : 0)
const byTime = (a, b) => cmp(a.start, b.start) || cmp(a.key, b.key)
const min = (a, b) => (a < b ? a : b)
const max = (a, b) => (a > b ? a : b)
const makesCall = (s) => s.kind === 3 || s.kind === 4
function attributes(list) {
  return new Map((list || []).map(({ key, value }) => [key, value?.stringValue ?? '']))
}
function timestamp(value) {
  if (typeof value === 'number' && !Number.isSafeInteger(value)) return
  if (/^\d{1,20}$/.test(value)) return BigInt(value)
}

function read(input, trace) {
  // Preserve the original low-level API for aggregate OTLP analyses. UI
  // exports and user-facing imports always select a single request.
  const choice =
    trace != null || Array.isArray(input?.data) ? selectTrace(traceChoices(input), trace) : null
  const resources = choice?.resources ?? input?.result?.resourceSpans ?? input?.resourceSpans
  if (!Array.isArray(resources))
    throw Error('Expected OTLP JSON or a Jaeger v3 result containing resourceSpans.')
  const index = new Map(),
    issues = []
  for (const [r, res] of resources.entries()) {
    const fields = attributes(res.resource?.attributes)
    const service = fields.get('service.name')
    const instance = fields.get('service.instance.id') || ''
    for (const [sc, scope] of (res.scopeSpans || []).entries()) {
      for (const [i, value] of (scope.spans || []).entries()) {
        if (choice && value.traceId !== choice.id) continue
        const ref = `r${r}.s${sc}.p${i}`
        const { traceId, spanId, parentSpanId } = value
        if (typeof traceId !== 'string' || !traceId || typeof spanId !== 'string' || !spanId)
          throw Error('Missing span identity at ' + ref)
        const key = JSON.stringify([traceId, spanId])
        if (index.has(key)) throw Error('Duplicate span within trace at ' + ref)
        const parent =
          parentSpanId && !/^0+$/.test(parentSpanId) ? JSON.stringify([traceId, parentSpanId]) : null
        const kind =
          typeof value.kind === 'string'
            ? kinds.indexOf(value.kind.replace(/^SPAN_KIND_/, ''))
            : value.kind
        const start = timestamp(value.startTimeUnixNano),
          end = timestamp(value.endTimeUnixNano)
        if (start === undefined || end === undefined || end < start)
          issues.push({ ref, reason: 'Invalid or incomplete interval' })
        if (!service) issues.push({ ref, reason: 'Missing service name' })
        const code = value.status?.code
        const error = code === 2 || code === 'STATUS_CODE_ERROR'
        const timeout = error && /timeout|timed out|deadline exceeded/i.test(value.status?.message ?? '')
        index.set(key, {
          service: service || 'unknown-' + r,
          instance,
          key,
          parent,
          ref,
          kind,
          start: start ?? 0n,
          end: start === undefined ? 0n : max(start, end ?? start),
          clock: start !== undefined,
          attrs: attributes(value.attributes),
          name: value.name || '',
          error,
          timeout,
          children: [],
        })
        if (index.size > 50000) throw Error('Split the input into traces under 50000 spans.')
      }
    }
  }
  const ordered = []
  for (const span of index.values()) {
    const parent = index.get(span.parent)
    if (parent) parent.children.push(span)
    else {
      if (span.parent) issues.push({ ref: span.ref, reason: 'Missing parent span' })
      ordered.push(span)
    }
    span.parent = parent
  }
  if (!index.size) throw Error('No spans in input.')
  ordered.sort(byTime)
  for (const s of ordered) {
    s.children.sort(byTime)
    s.depth = s.parent ? s.parent.depth + 1 : 0
    ordered.push(...s.children)
  }
  if (ordered.length !== index.size) throw Error('Parent cycle in trace. Check the original spans.')
  return { ordered, issues }
}

function startsHop(s) {
  const p = s.parent
  return (
    !p ||
    p.service !== s.service ||
    (p.instance && s.instance && p.instance !== s.instance) ||
    (makesCall(p) && (s.kind === 2 || s.kind === 5))
  )
}

// Only the outermost client call can produce a synthetic target. An observed
// downstream boundary anywhere below it takes precedence over hints.
function infer(s) {
  const sources = [s, ...(s.nested ?? []).sort((a, b) => a.depth - b.depth || byTime(a, b))]
  for (const span of sources)
    for (const key of remoteKeys) {
      const name = span.attrs.get(key)
      if (name) return { service: name, hint: key, hintRef: span.ref }
    }
  let hash = 0x811c9dc5
  for (const byte of new TextEncoder().encode(s.service + '\0' + s.name))
    hash = Math.imul(hash ^ byte, 16777619)
  return {
    service: 'synthetic-' + (hash >>> 0).toString(16).padStart(8, '0'),
    hint: 'unnamed remote',
    hintRef: s.ref,
  }
}

function hop(s, parent, synthetic) {
  const caller = synthetic ? s : s.parent
  const failed = caller && makesCall(caller) && caller.error
  const node = {
    service: s.service,
    instance: synthetic ? '' : s.instance,
    endpoint: s.name,
    synthetic: !!synthetic,
    ...synthetic,
    time: s,
    caller,
    parent,
    children: [],
    refs: [],
    error: s.error || !!failed,
    timeout: s.timeout || !!(failed && caller.timeout),
  }
  if (parent) parent.children.push(node)
  return node
}

function exclusive(node) {
  const { start, end } = node.time
  const intervals = node.children
    .filter((c) => c.time.kind !== 5)
    .map((c) => c.time)
    .sort(byTime)
  let cursor = start,
    busy = 0n
  for (const child of intervals) {
    const until = min(child.end, end)
    busy += max(0n, until - max(cursor, child.start))
    cursor = max(cursor, until)
  }
  return end - start - busy
}

export function analyze(input, { mode = 'observed', trace } = {}) {
  if (!['jaeger', 'observed'].includes(mode)) throw Error('Use observed or jaeger mode.')
  const { ordered, issues } = read(input, trace)
  const jaeger = mode === 'jaeger',
    roots = []
  for (const s of ordered) {
    const boundary = jaeger ? startsHop(s) : s.parent?.service !== s.service
    if (boundary) {
      s.hop = hop(s, s.parent?.hop)
      if (!s.parent) roots.push(s.hop)
    } else {
      s.hop = s.parent.hop
      s.outer = s.parent.outer
    }
    s.hop.refs.push(s.ref)
    s.boundary = boundary
    if (jaeger && makesCall(s)) {
      if (s.outer) (s.outer.nested ??= []).push(s)
      else s.outer = s
    }
  }
  if (jaeger)
    for (const s of ordered.toReversed()) {
      if (s.parent && (s.hasBoundary || s.boundary)) s.parent.hasBoundary = true
      if (s.outer === s && !s.hasBoundary) hop(s, s.hop, infer(s))
    }
  const nodes = [],
    stack = roots.reverse(),
    pairs = new Map()
  while (stack.length) {
    const n = stack.pop()
    n.index = nodes.length
    n.duration = n.time.end - n.time.start
    n.self = exclusive(n)
    nodes.push(n)
    if (n.parent) {
      const from = n.parent.service,
        to = n.service,
        key = JSON.stringify([from, to])
      if (!pairs.has(key)) pairs.set(key, { from, to, hops: 0 })
      pairs.get(key).hops++
    }
    n.children.sort((a, b) => byTime(b.time, a.time))
    stack.push(...n.children)
  }
  return {
    nodes,
    links: [...pairs.values()].sort((a, b) => cmp(a.from, b.from) || cmp(a.to, b.to)),
    spanCount: ordered.length,
    issues,
    mode,
  }
}

// Keep the parent path in the key. Calls from different upstreams must not
// share a denominator. This local comparison API never writes the raw keys.
export function mergeBy(nodes, fields) {
  const rows = [],
    parents = [],
    groups = new Map()
  for (const n of nodes) {
    const parent = n.parent ? parents[n.parent.index] : undefined
    const key = fields.map((field) => n[field])
    const id = JSON.stringify([parent, key])
    if (!groups.has(id)) {
      groups.set(id, rows.length)
      rows.push({
        key,
        parent,
        count: 0,
        durationNanos: 0n,
        selfTimeNanos: 0n,
        errors: 0,
        synthetic: true,
      })
    }
    const i = groups.get(id)
    parents.push(i)
    const row = rows[i]
    row.count++
    row.durationNanos += n.duration
    row.selfTimeNanos += n.self
    row.errors += Number(n.error)
    row.synthetic &&= n.synthetic
  }
  return rows.map((row) =>
    Object.fromEntries(
      Object.entries(row)
        .filter(([, v]) => v !== undefined && v !== false && v !== 0n)
        .filter(([k, v]) => k !== 'errors' || v)
        .map(([k, v]) => [
          k,
          typeof v === 'bigint' ? (v <= BigInt(Number.MAX_SAFE_INTEGER) ? Number(v) : v.toString()) : v,
        ]),
    ),
  )
}
