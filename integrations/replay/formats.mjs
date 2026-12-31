import { stable } from '../plates/io.mjs'
function word(x) {
  if (typeof x !== 'string' || !x.trim() || x.length > 180 || /[\x00-\x1f]/.test(x))
    throw Error('Expected one short, nonempty label or ID.')
  return x
}
const time = (x) => {
  const t = typeof x === 'number' ? x : Date.parse(x)
  if (!Number.isFinite(t) || Math.abs(t) > 8640000000000000) throw Error('Invalid event time.')
  return t
}
function unique(list, key) {
  const map = new Map()
  for (const v of list) {
    const k = key(v)
    if (map.has(k)) throw Error('Duplicate identity in recording.')
    map.set(k, v)
  }
  return map
}
function langfuse({ observations }) {
  const byId = unique(observations, (o) => stable(word(o.traceId), word(o.id)))
  const events = observations.map((o) => {
    const lookup = (id) => byId.get(stable(o.traceId, id))
    const seen = new Set([o.id])
    let p = o,
      problem = ''
    while (p.parentObservationId) {
      if (seen.has(p.parentObservationId)) {
        problem = 'Parent cycle'
        break
      }
      seen.add(p.parentObservationId)
      p = lookup(p.parentObservationId)
      if (!p) {
        problem = 'Parent missing in trace'
        break
      }
    }
    const parent = !problem && o.parentObservationId && lookup(o.parentObservationId)
    const call = o.callerObservationId && o.callerObservationId !== o.id && lookup(o.callerObservationId)
    if (o.callerObservationId && !call) problem = 'Unresolved caller'
    const from = call || parent
    return {
      key: stable(o.traceId, o.id),
      at: time(o.startTime),
      ref: o.traceId + ' / ' + o.id,
      to: word(o.name),
      from: from ? word(from.name) : null,
      parent: parent ? stable(o.traceId, parent.id) : null,
      source: from ? stable(o.traceId, from.id) : null,
      kind: call ? 'calls' : parent ? 'contains' : 'activity',
      status: o.level === 'ERROR' ? 'failed' : 'recorded',
      problem,
    }
  })
  return {
    title: 'Observation tree',
    hint: 'Each row is one observation. Nesting indicates containment. Calls require a recorded caller.',
    events,
  }
}
function langgraph({ nodes, edges, tasks }) {
  const graph = unique(nodes, word)
  const links = new Set(
    edges.map(([a, b]) => {
      if (!graph.has(a) || !graph.has(b)) throw Error('Unknown graph endpoint.')
      return stable(a, b)
    }),
  )
  const id = (t) => {
    if (!Number.isInteger(t.attempt) || t.attempt < 1) throw Error('Include attempt number.')
    return stable(word(t.run), word(t.namespace), word(t.task), t.attempt)
  }
  const index = unique(tasks, id)
  const events = tasks.map((t) => {
    if (!graph.has(t.node)) throw Error('Unknown task node.')
    const parents = (t.parents || []).map((ref) =>
      index.get(id({ ...ref, namespace: ref.namespace ?? t.namespace, run: t.run })),
    )
    const valid =
      parents.length &&
      parents.every(
        (p) =>
          p &&
          p !== t &&
          time(p.at) <= time(t.at) &&
          p.status === 'ok' &&
          links.has(stable(p.node, t.node)),
      )
    if (t.entry && (parents.length || t.attempt !== 1)) throw Error('Invalid entry marker.')
    return {
      key: id(t),
      ref: [t.run, t.namespace, t.task, 'attempt ' + t.attempt].join(' / '),
      at: time(t.at),
      to: t.node,
      from: valid ? parents.map((p) => p.node).join(' + ') : null,
      sources: valid ? parents.map(id) : [],
      kind: valid ? 'activates' : 'activity',
      status: word(t.status),
      problem: !valid && !t.entry && edges.some(([, b]) => b === t.node) ? 'No proven transition' : '',
    }
  })
  return {
    title: 'Task attempts',
    hint: 'Join inputs must all be recorded. The same static node can run many times.',
    events,
    definitions: nodes,
    links: edges,
  }
}
function adk({ tools, calls }) {
  const name = (t) => [word(t.set), word(t.server), word(t.name)].join(' / ')
  const declared = unique(tools, name)
  const used = new Set()
  const events = calls.map((c) => {
    const choices = tools.filter(
      (t) => t.name === c.name && (!c.server || c.server === t.server) && (!c.set || c.set === t.set),
    )
    const chosen = choices.length === 1 ? name(choices[0]) : null
    if (chosen) used.add(chosen)
    return {
      key: stable(word(c.invocation), word(c.id)),
      ref: c.invocation + ' / ' + c.id,
      at: time(c.at),
      from: chosen ? word(c.agent) : null,
      to: chosen || word(c.name),
      status: word(c.status),
      kind: chosen ? 'calls' : 'activity',
      problem: chosen ? '' : choices.length ? 'Ambiguous tool' : 'Unknown tool',
    }
  })
  return {
    title: 'Tool calls',
    hint: 'Each call ID is listed separately. Unused declarations are never invoked.',
    events,
    inactive: [...declared.keys()].filter((k) => !used.has(k)),
  }
}
function hubble({ namespace, flows }) {
  word(namespace)
  const endpoint = (e) =>
    word(e.namespace) + ' / ' + word(e.pod_name || e.podName || e.workloads?.[0]?.name)
  const events = []
  flows.forEach(({ flow: f, time: ts }, i) => {
    if (!f || ![f.source?.namespace, f.destination?.namespace].includes(namespace)) return
    const site = f.trace_observation_point || f.traceObservationPoint
    const verdict =
      f.verdict === 'FORWARDED' ? 'forwarded' : f.verdict === 'DROPPED' ? 'dropped' : 'unknown'
    const src = f.source?.pod_name || f.source?.podName || f.source?.workloads?.[0]?.name
    const dst =
      (f.destination?.namespace && f.destination?.pod_name) ||
      f.destination?.podName ||
      f.destination?.workloads?.[0]?.name
    const from = src && f.source.namespace ? endpoint(f.source) : null
    const target = dst && f.destination.namespace ? endpoint(f.destination) : null
    const observed = site && site !== 'UNKNOWN_POINT' ? word(site) : null
    const shown = verdict === 'forwarded' ? target : verdict === 'dropped' ? observed : null
    events.push({
      key: stable(i),
      ref: 'line ' + (i + 1),
      at: time(f.time ?? ts),
      from: shown && from ? from : null,
      to: shown || from || target || 'Unknown endpoint',
      intended: target,
      observation: observed,
      sourceEndpoint: from,
      status: verdict,
      kind: verdict === 'dropped' ? 'drop at' : verdict,
      problem: !shown || !from ? 'No proven route' : '',
    })
  })
  return {
    title: namespace + ' · Flow observations',
    hint: 'Forwarding is a network verdict. Multiple observation points can describe one request. Dropped traffic stops at its recorded location.',
    events,
  }
}
function signoz({ batches }) {
  const events = [],
    warnings = []
  const groups = new Map()
  for (const b of batches) {
    const source = word(b.service),
      label = b.alias
        ? word(b.alias)
        : b.inferredAlias
          ? word(b.inferredAlias)
          : 'Unresolved destination'
    if (!/^[\p{L}\p{N} _-]+$/u.test(label)) throw Error('Use an alias without a hostname or address.')
    const type = b.alias ? 'external' : b.inferredAlias ? 'inferred' : 'unknown'
    const k = stable(source, type, label)
    const group = groups.get(k) || {
      source,
      label,
      type,
      total: 0,
      errors: 0,
      window: null,
      valid: true,
      ids: [],
    }
    const window =
      b.start && b.end && b.unit === 'requests' && time(b.end) > time(b.start)
        ? stable(time(b.start), time(b.end))
        : null
    if (
      !window ||
      (group.window && window !== group.window) ||
      !Number.isSafeInteger(b.count) ||
      b.count < 1 ||
      !Number.isSafeInteger(b.errors) ||
      b.errors < 0 ||
      b.errors > b.count
    )
      group.valid = false
    if (group.valid) {
      group.window = window
      group.total += b.count
      group.errors += b.errors
    }
    group.ids.push(word(b.batch))
    if (new Set(group.ids).size !== group.ids.length) throw Error('Duplicate request batch.')
    group.at = b.start ? time(b.start) : null
    group.end = b.end ? time(b.end) : null
    groups.set(k, group)
  }
  for (const [key, g] of groups) {
    const valid = g.valid && Number.isSafeInteger(g.total)
    if (!valid)
      warnings.push(
        g.source + ' / ' + g.label + ' · Missing denominator, request unit or matching interval.',
      )
    events.push({
      key,
      ref: g.ids.join(', '),
      at: valid ? g.at : null,
      end: valid ? g.end : null,
      from: g.type === 'external' ? g.source : null,
      to: g.label,
      caller: g.source,
      kind: g.type,
      status: valid
        ? g.errors +
          ' / ' +
          g.total +
          ' errors · ' +
          Number(((100 * g.errors) / g.total).toFixed(4)) +
          '%'
        : 'Rate unavailable',
      problem: g.type === 'external' ? '' : 'No confirmed external call',
    })
  }
  return {
    title: 'Service boundaries',
    hint: 'Request totals combine distinct batches from the same interval. Use the batch IDs in your console for details.',
    events,
    warnings,
  }
}
export function analyze(format, data) {
  const decode = new Map(Object.entries({ hubble, langgraph, langfuse, adk, signoz })).get(format)
  if (!decode) throw Error('Use hubble, langgraph, langfuse, adk or signoz.')
  const result = decode(data)
  if (!result.events.length || result.events.length > 256) throw Error('Select 1 to 256 records.')
  unique(result.events, (e) => e.key)
  result.events.sort((a, b) => (a.at ?? Infinity) - (b.at ?? Infinity))
  result.warnings ??= []
  for (const e of result.events) if (e.problem) result.warnings.push(e.ref + ' · ' + e.problem)
  return result
}
