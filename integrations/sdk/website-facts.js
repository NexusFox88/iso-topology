// Node-only, offline by construction. Capture metadata is owned by the host.
// A tool description or its name cannot establish a read/write boundary.
import { createHash } from 'node:crypto'
import { validateMap, localPath } from './website.js'
const digest = (x) =>
  createHash('sha256').update(JSON.stringify(x)).digest('hex')
const text = (x) => typeof x === 'string' && x.trim().length > 0
const scope = (s) => [s.deployment, s.role, s.endpoint]
const key = (s) => JSON.stringify(scope(s))
function invalid(status, issues) {
  return { version: 1, status, exit: status === 'unknown' ? 2 : 1, issues }
}
export function inventory(snapshot, policy) {
  const issues = []
  const fault = (id, reason) => issues.push({ id, reason })
  const now = Date.parse(policy?.asOf)
  const scopes = []
  if (
    snapshot?.version !== 1 ||
    !Array.isArray(snapshot.captures) ||
    !snapshot.captures.length ||
    !text(policy?.asOf) ||
    !Number.isFinite(now) ||
    !(Number.isFinite(policy?.maxAgeMs) && policy.maxAgeMs >= 0)
  )
    return invalid('unknown', [
      { id: 'snapshot', reason: 'Invalid version, scope or clock' },
    ])
  const seen = new Set()
  for (const [index, s] of snapshot.captures.entries()) {
    const id = 'captures[' + index + ']'
    if (!s || !scope(s).every(text) || seen.has(key(s))) {
      fault(id, 'Missing or duplicate scope')
      continue
    }
    seen.add(key(s))
    if (s.authorized === false) {
      fault(id, 'Inventory unavailable for this role')
      continue
    }
    const age = now - Date.parse(s.at)
    if (
      !text(s.at) ||
      !Number.isFinite(age) ||
      age < 0 ||
      age > policy.maxAgeMs
    )
      fault(id, 'Expired or invalid timestamp')
    if (s.complete !== true || !Array.isArray(s.pages) || !s.pages.length) {
      fault(id, 'Incomplete inventory')
      continue
    }
    if (s.sha256 !== undefined && s.sha256 !== digest(s.pages))
      fault(id, 'Source digest mismatch')
    const pages = new Map()
    for (const p of s.pages) {
      const cursor = p?.cursor ?? null
      if (
        !p ||
        pages.has(cursor) ||
        (cursor !== null && !text(cursor)) ||
        !Array.isArray(p.tools)
      ) {
        fault(id, 'Malformed or duplicate page')
        continue
      }
      pages.set(cursor, p)
    }
    const tools = new Map()
    let cursor = null
    do {
      const page = pages.get(cursor)
      if (!page) {
        fault(id, 'Missing page or cursor cycle')
        break
      }
      pages.delete(cursor)
      for (const t of page.tools) {
        if (
          !text(t?.name) ||
          tools.has(t.name) ||
          !['read', 'write'].includes(t.access)
        ) {
          fault(id, 'Unknown access or invalid or duplicate tool')
          continue
        }
        tools.set(t.name, t.access)
      }
      cursor = page.nextCursor ?? null
    } while (cursor !== null)
    if (pages.size) fault(id, 'Unreachable page')
    scopes.push({
      deployment: s.deployment,
      role: s.role,
      endpoint: s.endpoint,
      tools: [...tools].sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0)),
    })
  }
  if (issues.length) return invalid('unknown', issues)
  scopes.sort((a, b) => (key(a) < key(b) ? -1 : 1))
  return {
    version: 1,
    status: 'pass',
    exit: 0,
    scopes,
    semantic: digest(scopes),
    source: digest(snapshot),
  }
}
export function checkFacts(input) {
  const { snapshot, policy, map, rules, routes } = input ?? {}
  const inv = inventory(snapshot, policy)
  if (inv.exit) return inv
  if (
    !rules ||
    !scope(rules).every(text) ||
    !routes ||
    typeof routes !== 'object' ||
    Array.isArray(routes)
  )
    return invalid('unknown', [
      { id: 'bindings', reason: 'Missing scope or route inventory' },
    ])
  const found = inv.scopes.find((s) => key(s) === key(rules))
  if (!found)
    return invalid('unknown', [
      { id: 'scope', reason: 'No complete matching capture' },
    ])
  const tools = new Map(found.tools)
  const issues = []
  function issue(id, field, expected, actual, unknown = false) {
    issues.push({
      id,
      field,
      expected,
      actual,
      status: unknown ? 'unknown' : 'violation',
    })
  }
  try {
    validateMap(map)
  } catch (e) {
    return invalid('unknown', [{ id: 'map', reason: e.message }])
  }
  const readCount = found.tools.filter(([, kind]) => kind === 'read').length
  if (map.hub.endpoint !== rules.endpoint)
    issue(map.hub.id, 'endpoint', rules.endpoint, map.hub.endpoint)
  if (
    rules.count !== undefined &&
    (!Number.isSafeInteger(rules.count) || rules.count < 0)
  )
    return invalid('unknown', [
      { id: 'count', reason: 'Expected nonnegative integer' },
    ])
  if (rules.count !== undefined && rules.count !== readCount)
    issue(map.hub.id, 'count', readCount, rules.count)
  const expected = new Set()
  for (const binding of rules.required ?? []) {
    if (!text(binding?.id) || expected.has(binding.id))
      return invalid('unknown', [
        { id: 'bindings', reason: 'Invalid or duplicate required ID' },
      ])
    expected.add(binding.id)
    const item = map.items.find((n) => n.id === binding.id)
    if (!item) issue(binding.id, 'required', 'visible', 'missing')
    else
      for (const field of ['name', 'operation', 'href']) {
        if (binding[field] !== undefined && binding[field] !== item[field])
          issue(binding.id, field, binding[field], item[field])
      }
  }
  for (const item of map.items) {
    if (tools.get(item.operation) !== 'read')
      issue(
        item.id,
        'operation',
        item.operation + ' (read)',
        tools.get(item.operation) ?? 'absent',
      )
    const u = new URL(localPath(item.href), 'https://local.invalid')
    const anchors = Object.hasOwn(routes, u.pathname)
      ? routes[u.pathname]
      : undefined
    if (anchors === undefined) issue(item.id, 'path', u.pathname, 'absent')
    else if (!Array.isArray(anchors))
      issue(item.id, 'routeEvidence', u.pathname, 'incomplete', true)
    else if (u.hash) {
      let anchor
      try {
        anchor = decodeURIComponent(u.hash.slice(1))
      } catch {
        issue(item.id, 'fragment', u.hash, 'malformed')
        continue
      }
      if (!anchors.includes(anchor))
        issue(item.id, 'fragment', anchor, 'absent')
    }
  }
  for (const claim of rules.claims ?? []) {
    const ok = rules.evidence?.some(
      (e) =>
        key(e) === key(rules) &&
        e.from === claim.from &&
        e.to === claim.to &&
        text(e.source),
    )
    if (!ok) issue(claim.from, 'evidence', claim.to, 'unknown', true)
  }
  const exit = issues.some((i) => i.status === 'unknown')
    ? 2
    : issues.length
      ? 1
      : 0
  return {
    version: 1,
    status: ['pass', 'violation', 'unknown'][exit],
    exit,
    scope: scope(found),
    readCount,
    featured: map.items.length,
    ...(issues.some((i) => i.field === 'count')
      ? {
          proposedPatch: [
            { op: 'test', path: '/rules/count', value: rules.count },
            { op: 'replace', path: '/rules/count', value: readCount },
          ],
        }
      : {}),
    semantic: inv.semantic,
    source: inv.source,
    issues,
  }
}
