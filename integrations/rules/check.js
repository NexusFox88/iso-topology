// A missing fact is different from a failed rule or a broken rule definition.
const nonempty = (v) => typeof v === 'string' && v.trim().length > 0
const pair = (from, to) => JSON.stringify([from, to])
function requireList(values, name) {
  if (!Array.isArray(values) || !values.length || !values.every(nonempty))
    throw Error('Expected nonempty ' + name)
  return values
}
function routes(list) {
  if (!Array.isArray(list)) throw Error('Supply allowed directed pairs.')
  return list.map((item) => {
    if (!nonempty(item?.from) || !nonempty(item?.to))
      throw Error('A directed pair requires from and to.')
    return pair(item.from, item.to)
  })
}
const point = (p) =>
  p && Number.isFinite(p.x) && Number.isFinite(p.y) && (p.z === undefined || Number.isFinite(p.z))
function checkOne(rule, context, record) {
  const { current, base, facts } = context
  const fact = (id) => (Object.hasOwn(facts, id) ? facts[id] : undefined)
  const graph = new Set(current.nodes)
  const edges = current.connections
  function known(id) {
    if (graph.has(id)) return true
    record('unknown', 'nodes/' + id, 'Missing device')
    return false
  }
  if (rule.id === 'no-public-database') {
    for (const id of requireList(rule.databases, 'database IDs')) {
      if (!known(id)) continue
      const exposure = fact(id)?.exposure
      const path = 'facts/' + id + '/exposure'
      if (!['public', 'private'].includes(exposure))
        record('unknown', path, 'Missing exposure declaration')
      else if (exposure === 'public')
        record('violation', path, 'Database declared public', [id, exposure])
      else record('pass', path, 'Declared private')
      if (rule.publicSources) {
        if (!Array.isArray(edges)) {
          record('unknown', 'connections', 'Missing paths')
          continue
        }
        const allowed = new Set(routes(rule.via ?? []))
        for (const start of requireList(rule.publicSources, 'public ingress IDs')) {
          if (!known(start)) continue
          // Check all paths that bypass an approved boundary, including paths through cycles.
          const pending = [start],
            parent = new Map([[start, null]])
          for (const src of pending) {
            for (const { from, to } of edges) {
              if (src !== from || allowed.has(pair(from, to)) || parent.has(to)) continue
              parent.set(to, from)
              pending.push(to)
            }
          }
          if (parent.has(id)) {
            const chain = []
            for (let end = id; end !== null; end = parent.get(end)) chain.push(end)
            record(
              'violation',
              'nodes/' + id,
              'Public path bypasses approved boundary',
              chain.reverse(),
            )
          }
        }
      }
    }
  } else if (rule.id === 'require-redundant-uplink') {
    if (!['device', 'domain'].includes(rule.distinct)) throw Error('Choose device or domain.')
    const min = rule.min ?? 2
    if (!Number.isInteger(min) || min < 2 || !['in', 'out'].includes(rule.direction))
      throw Error('Invalid minimum or uplink direction.')
    for (const id of requireList(rule.devices, 'device IDs')) {
      if (!known(id)) continue
      if (!Array.isArray(edges)) {
        record('unknown', 'connections', 'No connection inventory')
        continue
      }
      const peers = new Set()
      let incomplete = false
      for (const e of edges) {
        const [target, peer] = rule.direction === 'in' ? [e.to, e.from] : [e.from, e.to]
        if (target !== id || peer === id) continue
        const key = rule.distinct === 'domain' ? fact(peer)?.domain : peer
        if (!nonempty(key) || !graph.has(peer)) incomplete = true
        else peers.add(key)
      }
      record(
        peers.size >= min ? 'pass' : incomplete ? 'unknown' : 'violation',
        'nodes/' + id,
        'Distinct upstream ' + rule.distinct + ' count: ' + peers.size,
        [...peers].sort(),
      )
    }
  } else if (rule.id === 'enforce-network-segmentation') {
    const permitted = new Set(routes(rule.allow))
    const exceptions = new Set(routes(rule.exceptions ?? []))
    if (!edges?.length) record('unknown', 'connections', 'Missing connection evidence')
    for (const [i, e] of (edges ?? []).entries()) {
      const a = fact(e.from)?.zone,
        b = fact(e.to)?.zone
      const path = 'connections/' + i
      if (!nonempty(a) || !nonempty(b))
        record('unknown', path, 'Missing endpoint zone', [e.from, e.to])
      else
        record(
          a === b || permitted.has(pair(a, b)) || exceptions.has(pair(e.from, e.to))
            ? 'pass'
            : 'violation',
          path,
          'Directed zones',
          [e.from, a, e.to, b],
        )
    }
  } else if (rule.id === 'no-unapproved-connection') {
    const allowed = routes(rule.allow)
    if (!Array.isArray(base?.connections) || !Array.isArray(edges))
      return record('unknown', 'baseline', 'Missing baseline or candidate connections')
    const remaining = new Map()
    for (const key of [
      ...routes(base.connections.map((e) => ({ from: e.fromRef, to: e.toRef }))),
      ...allowed,
    ])
      remaining.set(key, (remaining.get(key) ?? 0) + 1)
    for (const [i, e] of edges.entries()) {
      if (!nonempty(e.fromRef) || !nonempty(e.toRef)) {
        record('unknown', 'connections/' + i, 'Missing attachment')
        continue
      }
      const key = pair(e.fromRef, e.toRef),
        n = remaining.get(key) ?? 0
      record(
        n ? 'pass' : 'violation',
        'connections/' + i,
        n ? 'Existing or allowed' : 'Unexpected connection',
        [e.fromRef, e.toRef],
      )
      if (n) remaining.set(key, n - 1)
    }
    if (!edges.length) record('pass', 'connections', 'No additions')
  } else if (rule.id === 'preserve-existing-layout') {
    const tolerance = rule.tolerance ?? 0
    if (!Number.isFinite(tolerance) || tolerance < 0) throw Error('Invalid tolerance.')
    const approved = new Set(rule.approved === undefined ? [] : requireListOrEmpty(rule.approved))
    if (!base?.nodes?.length) return record('unknown', 'baseline', 'Missing baseline devices')
    for (const id of base.nodes) {
      if (!graph.has(id)) continue
      const a = base.positions?.[id],
        b = current.positions?.[id]
      const path = 'layout_state/positions/' + id
      if (!point(a) || !point(b)) record('unknown', path, 'Missing saved position')
      else {
        const coords = (p) => [p.x, p.y, p.z ?? 0]
        const prev = coords(a),
          next = coords(b)
        const distance = Math.hypot(...prev.map((n, i) => n - next[i]))
        record(
          distance <= tolerance || approved.has(id) ? 'pass' : 'violation',
          path,
          approved.has(id) ? 'Approved move' : 'World distance ' + distance,
          { before: prev, after: next },
        )
      }
    }
  } else throw Error('Unknown rule ID.')
}
function requireListOrEmpty(list) {
  return Array.isArray(list) && !list.length ? [] : requireList(list, 'approved IDs')
}
export function evaluate(policy, current, base, { now = Date.now() } = {}) {
  if (policy?.version !== 1 || !Array.isArray(policy.rules) || !policy.rules.length)
    throw Error('Expected policy version 1 with rules.')
  if (!Number.isFinite(now)) throw Error('Invalid evaluation time.')
  const rules = policy.rules.map((rule) => {
    const evidence = []
    const record = (status, path, message, values) =>
      evidence.push({ status, path, message, values })
    const severity = rule?.severity ?? 'error'
    try {
      if (!['warning', 'error'].includes(severity)) throw Error('Invalid severity.')
      checkOne(rule, { current, base, facts: policy.facts ?? {} }, record)
      if (!evidence.length) record('unknown', 'nodes', 'No comparable records')
      for (const waiver of rule.waivers ?? []) {
        if (
          !nonempty(waiver.reason) ||
          !nonempty(waiver.path) ||
          !/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$/.test(waiver.expires) ||
          new Date(waiver.expires).toISOString() !== waiver.expires.slice(0, -1) + '.000Z'
        )
          throw Error('Invalid waiver.')
        for (const item of evidence) {
          if (
            item.status === 'violation' &&
            item.path === waiver.path &&
            item.values &&
            JSON.stringify(waiver.values) === JSON.stringify(item.values) &&
            Date.parse(waiver.expires) > now
          )
            item.waiver = waiver
        }
      }
    } catch (error) {
      record('error', 'policy', error.message)
    }
    const status = ['error', 'violation', 'unknown', 'pass'].find((state) =>
      evidence.some((item) => item.status === state),
    )
    const blocked = evidence.some(
      (item) =>
        item.status === 'error' || (severity === 'error' && item.status !== 'pass' && !item.waiver),
    )
    return { id: rule?.id, severity, status, blocked, evidence }
  })
  return { version: 1, blocked: rules.some((r) => r.blocked), rules }
}
