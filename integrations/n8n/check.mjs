import { stable, json } from '../plates/io.mjs'
import { readdir } from 'node:fs/promises'
import { join } from 'node:path'
const literal = (v) =>
  typeof v === 'string' && /^[A-Za-z0-9_-]{1,128}$/.test(v) && !/placeholder|to_be_replaced/i.test(v)
const scalar = (x) => (typeof x === 'number' && Number.isSafeInteger(x) ? String(x) : x)
const alias = (id) => 'W-' + id.slice(1, 9)
const callType = 'n8n-nodes-base.executeWorkflow'
const label = (n, i) => (literal(n.id) ? n.id : 'node-' + i)

export async function load(dir, scope) {
  const entries = (await readdir(dir, { withFileTypes: true })).sort((a, b) =>
    a.name.localeCompare(b.name),
  )
  const records = []
  let bytes = 0
  const files = entries.filter((e) => e.name.endsWith('.json'))
  if (!files.length || files.length > 512) throw Error('Select a folder with one to 512 JSON exports.')
  for (const file of files) {
    if (!file.isFile()) throw Error('Only regular workflow files are accepted.')
    const data = await json(join(dir, file.name))
    bytes += Buffer.byteLength(JSON.stringify(data))
    if (bytes > 16777216) throw Error('Limit each snapshot to 16 MiB.')
    if (data?.instance && data.instance !== scope) throw Error('Mismatched snapshot instance.')
    const rows = Array.isArray(data) ? data : (data?.data ?? [data])
    if (!Array.isArray(rows)) throw Error('Expected a workflow array.')
    for (const [i, item] of rows.entries())
      records.push({ item, ref: file.name + '#' + i, incomplete: Boolean(data?.nextCursor) })
  }
  return snapshot(scope, records)
}

export function snapshot(scope, records) {
  if (!literal(scope) || !records.length || records.length > 5000)
    throw Error('Specify a local instance alias and a nonempty export with at most 5000 workflows.')
  const workflows = new Map(),
    calls = [],
    unknown = []
  const keys = new Set()
  for (const { item, ref, incomplete } of records) {
    const raw = scalar(item.id)
    const verified = literal(raw)
    const id = verified ? stable(scope, raw) : stable(scope, 'unidentified', ref)
    if (workflows.has(id)) throw Error('Duplicate workflow ID. Export one version per workflow.')
    if (!Array.isArray(item.nodes)) throw Error('Missing nodes. Export full workflows.')
    const version = literal(item.versionId) ? stable(scope, id, item.versionId) : null
    const current = { id, version, verified }
    workflows.set(id, current)
    if (incomplete) unknown.push({ id, reason: 'Export includes a next page cursor' })
    if (!verified)
      unknown.push({ id, reason: 'No stable workflow ID. File position used only for this snapshot' })
    for (const [index, n] of item.nodes.entries()) {
      if (n.type !== callType) continue
      const ref = stable(id, label(n, index))
      if (keys.has(ref)) throw Error('Duplicate calling node ID.')
      keys.add(ref)
      const p = n.parameters ?? {},
        locator = p.workflowId
      const child = scalar(typeof locator === 'object' ? locator?.value : locator)
      const reason =
        p.source && p.source !== 'database'
          ? 'External or inline workflow'
          : typeof locator === 'object' && locator?.mode && !['list', 'id'].includes(locator.mode)
            ? 'Unsupported reference mode'
            : typeof child === 'string' && /\{\{|^=/.test(child)
              ? 'Dynamic expression'
              : !literal(child)
                ? 'Placeholder or missing reference'
                : null
      if (calls.length + unknown.length >= 10000)
        throw Error('Choose a smaller export with fewer workflow references.')
      const base = { id: ref, from: id, index, version, disabled: n.disabled === true }
      if (reason) {
        unknown.push({ ...base, reason })
        continue
      }
      const to = stable(scope, child)
      const revision = p.workflowVersionId ?? p.versionId ?? locator?.versionId
      const pinned = revision?.value ?? revision
      if (pinned != null && !literal(pinned)) {
        unknown.push({ ...base, reason: 'Unresolved version selector' })
        continue
      }
      calls.push({ ...base, to, requested: pinned ? stable(scope, to, pinned) : null })
    }
  }
  for (const edge of calls) {
    const target = workflows.get(edge.to)
    edge.state = !target
      ? 'missing target'
      : edge.requested && edge.requested !== target.version
        ? 'version unverified'
        : 'present'
    if (edge.state !== 'present')
      unknown.push({ id: edge.id, from: edge.from, index: edge.index, reason: edge.state })
  }
  return { scope: stable(scope), workflows: [...workflows.values()], calls, unknown }
}

export function affected(calls, target) {
  const incoming = new Map()
  for (const edge of calls) {
    if (edge.disabled) continue
    if (!incoming.has(edge.to)) incoming.set(edge.to, [])
    incoming.get(edge.to).push(edge)
  }
  const queue = [target],
    depth = new Map([[target, 0]]),
    edges = []
  for (let i = 0; i < queue.length; i++) {
    for (const edge of incoming.get(queue[i]) ?? []) {
      edges.push(edge)
      if (!depth.has(edge.from)) {
        depth.set(edge.from, depth.get(queue[i]) + 1)
        queue.push(edge.from)
      }
    }
  }
  // A second path into a dependency is not sufficient evidence of a cycle.
  if (edges.length > 256)
    throw Error(
      'More than 256 affected calls. Narrow the review scope and check external dependencies separately.',
    )
  const next = new Map(),
    cycleEdges = new Set()
  for (const edge of edges) {
    if (!next.has(edge.from)) next.set(edge.from, [])
    next.get(edge.from).push(edge.to)
  }
  for (const edge of edges) {
    const seen = new Set([edge.to])
    for (const node of seen) {
      if (node === edge.from) {
        cycleEdges.add(edge.id)
        break
      }
      for (const to of next.get(node) ?? []) seen.add(to)
    }
  }
  return {
    direct: queue.filter((id) => depth.get(id) === 1),
    indirect: queue.filter((id) => depth.get(id) > 1),
    paths: edges.map((e) => ({ ...e, distance: depth.get(e.from), cycle: cycleEdges.has(e.id) })),
  }
}

export function compare(before, after, scope, target) {
  if (!literal(target) || before.scope !== after.scope || before.scope !== stable(scope))
    throw Error('Match one instance and a literal target workflow ID.')
  const id = stable(scope, target)
  if (
    ![before, after].some(
      (x) => x.workflows.some((w) => w.id === id) || x.calls.some((e) => e.to === id),
    )
  )
    throw Error('No workflow or literal reference matches this ID.')
  const status = (x) => (x.workflows.some((w) => w.id === id) ? 'listed' : 'absent from export')
  const diff = (a, b) =>
    a.calls.filter(
      (e) =>
        !b.calls.some(
          (x) =>
            e.id === x.id && e.to === x.to && e.requested === x.requested && e.disabled === x.disabled,
        ),
    )
  const review = (x) => ({ ...x, target: status(x), ...affected(x.calls, id) })
  return {
    version: 1,
    target: id,
    before: review(before),
    after: review(after),
    added: diff(after, before),
    removed: diff(before, after),
  }
}
export function buildReport(d, names = {}) {
  const desc = (id) => (Object.hasOwn(names, id) ? names[id] : alias(id))
  const rows = (state) =>
    state.paths.map((edge) => ({
      id: edge.id,
      from: desc(edge.from),
      to: desc(edge.to),
      tag: edge.cycle ? 'cycle' : edge.distance === 1 ? 'direct' : 'indirect',
      status:
        edge.state === 'missing target'
          ? 'removed'
          : edge.state !== 'present' || edge.cycle
            ? 'warning'
            : 'active',
      note: `nodes[${edge.index}] · ${edge.state}${edge.version ? ' · version ' + edge.version.slice(1, 9) : ''}${edge.cycle ? ' · cycle' : ''}`,
    }))
  const summary = [],
    warnings = [],
    groups = []
  for (const slug of ['before', 'after']) {
    const state = d[slug],
      title = slug === 'before' ? 'Before' : 'After'
    summary.push(
      `${title} · ${state.target} · ${state.direct.length} direct · ${state.indirect.length} indirect · ${state.calls.filter((e) => e.disabled).length} disabled calls excluded`,
    )
    for (const u of state.unknown)
      warnings.push(
        title +
          ' · ' +
          desc(u.from ?? u.id) +
          (u.index != null ? ' · nodes[' + u.index + ']' : '') +
          ' · ' +
          u.reason,
      )
    groups.push({
      slug,
      title,
      hint: 'Follow the arrows from a caller to the workflow it invokes. Each row identifies one call node.',
      rows: rows(state),
    })
  }
  summary.push(d.added.length + ' added calls · ' + d.removed.length + ' removed calls')
  return {
    title: 'Who calls ' + desc(d.target) + '?',
    intro:
      'Only literal workflow references in these exports are traceable. Check dynamic calls, other instances and missing pages before deleting anything.',
    warnings,
    summary,
    groups,
  }
}
export function namesFor(d, scope, aliases) {
  const known = new Set([
    d.target,
    ...[d.before, d.after].flatMap((s) => [
      ...s.workflows.map((w) => w.id),
      ...s.calls.map((e) => e.to),
    ]),
  ])
  const names = {},
    used = new Set()
  for (const [key, v] of Object.entries(aliases)) {
    const id = stable(scope, key)
    if (
      !literal(key) ||
      typeof v !== 'string' ||
      !/^[A-Za-z0-9][A-Za-z0-9 _-]{0,18}$/.test(v) ||
      !known.has(id)
    )
      throw Error('Use literal IDs and plain aliases up to 19 characters.')
    names[id] = v
  }
  for (const k of known) {
    const v = (names[k] ?? alias(k)).toLowerCase()
    if (used.has(v)) throw Error('Ambiguous workflow labels. Choose unique aliases.')
    used.add(v)
  }
  return names
}
