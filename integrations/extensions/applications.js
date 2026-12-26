export function openapi(g, input) {
  if (!input.openapi?.startsWith('3.') || !input.paths) throw Error('Expected OpenAPI 3 paths.')
  const refs = new Map(),
    ids = new Map(),
    links = []
  function local(obj) {
    const seen = new Set()
    while (obj?.$ref) {
      const ref = obj.$ref
      if (typeof ref !== 'string' || !ref.startsWith('#/')) {
        g.warn('External reference omitted.')
        return
      }
      if (seen.has(ref) || seen.size > 20) {
        g.warn('Cyclic or deep reference omitted.')
        return
      }
      seen.add(ref)
      obj = input
      for (const raw of ref.slice(2).split('/')) {
        const key = raw.replaceAll('~1', '/').replaceAll('~0', '~')
        obj = obj && Object.hasOwn(obj, key) ? obj[key] : undefined
      }
      if (!obj) g.warn('Unresolved local reference.')
    }
    return obj
  }
  g.node('api', input.info?.title ?? 'API', 'service')
  for (const [path, item] of Object.entries(input.paths)) {
    if (!path.startsWith('/')) continue
    for (const [method, op] of Object.entries(local(item) ?? {})) {
      if (!['get', 'post', 'head', 'put', 'options', 'patch', 'delete', 'trace'].includes(method))
        continue
      const key = method.toUpperCase() + ' ' + path
      g.node(key, key, 'operation')
      g.edge('api', key, 'exposes')
      refs.set('#/paths/' + path.replaceAll('~', '~0').replaceAll('/', '~1') + '/' + method, key)
      if (op.operationId) {
        if (ids.has(op.operationId)) throw Error('Duplicate operationId.')
        ids.set(op.operationId, key)
      }
      for (const response of Object.values(op.responses ?? {}))
        for (const value of Object.values(local(response)?.links ?? {})) {
          const link = local(value)
          if (link) links.push([key, link])
        }
    }
  }
  for (const [from, link] of links) {
    const to = link.operationId ? ids.get(link.operationId) : refs.get(link.operationRef)
    if (to) g.edge(from, to, 'link')
    else g.warn('Unresolved operation link on ' + from)
  }
}

export function otel(g, data) {
  const spans = new Map(),
    calls = new Map()
  for (const resource of data.resourceSpans ?? []) {
    const name = resource.resource?.attributes?.find((a) => a.key === 'service.name')?.value
      ?.stringValue
    if (!name) {
      g.warn('Span group without service.name omitted.')
      continue
    }
    if (!g.has(name)) g.node(name, name, 'service')
    for (const scope of resource.scopeSpans ?? [])
      for (const span of scope.spans ?? []) {
        if (!span.traceId || !span.spanId) {
          g.warn('Incomplete span identity.')
          continue
        }
        const id = JSON.stringify([span.traceId, span.spanId])
        if (spans.has(id)) throw Error('Duplicate span ID in trace.')
        spans.set(id, {
          name,
          parent: span.parentSpanId ? JSON.stringify([span.traceId, span.parentSpanId]) : null,
          start: span.startTimeUnixNano,
          end: span.endTimeUnixNano,
        })
      }
  }
  for (const { name, parent, start, end } of spans.values()) {
    if (!parent) continue
    const from = spans.get(parent)?.name
    if (!from) {
      g.warn('Missing parent span.')
      continue
    }
    if (from === name) continue
    const key = JSON.stringify([from, name])
    if (!calls.has(key)) calls.set(key, { from, to: name, samples: 0 })
    const group = calls.get(key)
    group.samples++
    if (!/^\d{1,20}$/.test(start) || !/^\d{1,20}$/.test(end) || BigInt(start) > BigInt(end)) {
      g.warn('Some spans lack a valid time range.')
      continue
    }
    if (!group.first || BigInt(group.first) > BigInt(start)) group.first = String(start)
    if (!group.last || BigInt(group.last) < BigInt(end)) group.last = String(end)
  }
  for (const { from, to, samples, first, last } of calls.values())
    g.edge(from, to, 'observed', { samples, first, last, label: samples + ' observed' })
  g.warn(
    'Only observed cross-service parent relationships are shown. Missing samples do not establish absence.',
  )
}

export function dbt(g, data) {
  const records = []
  for (const table of [data.sources, data.nodes]) {
    for (const [key, entry] of Object.entries(table ?? {}).sort(([a], [b]) =>
      a < b ? -1 : a > b ? 1 : 0,
    )) {
      if (!['source', 'model', 'snapshot', 'seed'].includes(entry.resource_type)) continue
      g.node(key, entry.name, entry.resource_type)
      records.push([key, entry])
    }
  }
  for (const [key, entry] of records) {
    for (const dependency of entry.depends_on?.nodes ?? []) g.edge(dependency, key, 'feeds')
    for (const ref of entry.refs ?? []) {
      const name = Array.isArray(ref) ? ref.at(-1) : ref.name
      if (!name || !(entry.depends_on?.nodes ?? []).some((dep) => dep.split('.').includes(name)))
        g.warn('Unresolved ref on ' + key + ': ' + String(name ?? '?'))
    }
  }
}

export function langgraph(g, data) {
  const key = (id) => typeof id + ':' + id
  for (const n of data.nodes ?? []) {
    if (!['string', 'number'].includes(typeof n.id)) throw Error('Missing graph ID.')
    const label = typeof n.data?.name === 'string' ? n.data.name : String(n.id)
    const kind = ['__start__', '__end__'].includes(label)
      ? 'boundary'
      : n.metadata?.review === true
        ? 'review'
        : 'step'
    g.node(key(n.id), label, kind)
    if (!['schema', 'runnable', 'step'].includes(n.type)) g.warn('Unknown node type at ' + label)
  }
  for (const e of data.edges ?? []) {
    const kind = e.conditional ? 'conditional' : 'next'
    g.edge(key(e.source), key(e.target), kind, {
      label: typeof e.data === 'string' ? e.data : kind,
    })
  }
}
