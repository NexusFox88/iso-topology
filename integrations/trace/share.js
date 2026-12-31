import { createHash } from 'node:crypto'

const digest = (key) => createHash('sha256').update(key).digest('hex').slice(0, 12)
const alias = (key) => 'svc-' + digest(key).slice(0, 7)
const millis = (ns) => Number(ns) / 1e6

// Only safe aliases, relative intervals, element offsets and classified facts
// leave this function. The span object itself never enters an export.
export function projectEvidence(analysis, names = {}) {
  if (!names || typeof names !== 'object' || Array.isArray(names))
    throw Error('Use an object of service aliases.')
  const labels = new Map(),
    seen = new Set()
  const label = (service) => {
    if (labels.has(service)) return labels.get(service)
    const value = Object.hasOwn(names, service) ? names[service] : alias(service)
    if (
      typeof value !== 'string' ||
      !/^[A-Za-z0-9][A-Za-z0-9 ._-]{0,15}$/.test(value) ||
      seen.has(value.toLowerCase())
    )
      throw Error('Use unique, plain service labels up to 16 characters.')
    seen.add(value.toLowerCase())
    labels.set(service, value)
    return value
  }
  const { nodes, spanCount, issues, mode } = analysis
  const epoch = nodes.reduce(
    (t, n) => (n.time.clock && (t === null || n.time.start < t) ? n.time.start : t),
    null,
  )
  const groups = new Map(),
    starts = []
  for (const n of nodes) {
    const to = label(n.service)
    const common = {
      to,
      ref: n.time.ref,
      startMs: n.time.clock ? millis(n.time.start - epoch) : null,
      durationMs: millis(n.duration),
      selfMs: millis(n.self),
      status: n.timeout ? 'timeout' : n.error ? 'error' : 'ok',
    }
    if (!n.parent) {
      starts.push(common)
      continue
    }
    const from = label(n.parent.service)
    const evidence = n.synthetic
      ? 'inferred'
      : n.service === n.parent.service
        ? 'same-service'
        : 'observed'
    const id = 'e' + digest(JSON.stringify([n.parent.service, n.service, evidence]))
    if (!groups.has(id)) groups.set(id, { id, from, to, evidence, events: [] })
    const event = { ...common, caller: n.caller.ref }
    if (n.synthetic) Object.assign(event, { via: n.hint, hintRef: n.hintRef })
    groups.get(id).events.push(event)
  }
  const links = [...groups.values()]
  for (const link of links)
    link.events.sort(
      (a, b) => (a.startMs ?? Infinity) - (b.startMs ?? Infinity) || a.ref.localeCompare(b.ref),
    )
  links.sort(
    (a, b) =>
      (a.events[0].startMs ?? Infinity) - (b.events[0].startMs ?? Infinity) || a.id.localeCompare(b.id),
  )
  if (links.length > 240) throw Error('Choose a smaller trace with at most 240 link groups.')
  return {
    version: 1,
    mode,
    spanCount,
    links,
    starts,
    issues,
    serviceCount: labels.size,
    missingParents: issues.filter((i) => i.reason === 'Missing parent span').length,
    aliases: labels.size,
    customAliases: [...labels.keys()].filter((s) => Object.hasOwn(names, s)).length,
  }
}

// Each lane represents a directed relationship. Repeated service labels are
// intentional, including the two sides of an intra-service hop.
export function laneProject(links) {
  const parts = [],
    connectors = []
  const bg = '#FBFCFD'
  for (const [i, link] of links.entries()) {
    const { id, from, to, events, evidence } = link
    const color = events.some((e) => e.status !== 'ok')
      ? '#B02C40'
      : evidence === 'inferred'
        ? '#946013'
        : '#006D78'
    for (const [side, text] of [
      ['a', from],
      ['b', to],
    ]) {
      const source = side === 'a'
      const inferred = !source && evidence === 'inferred'
      const palette = source
        ? ['#193752', '#11273D', '#0E2134']
        : inferred
          ? ['#FDEBBC', '#EDCA80', '#E3B755']
          : ['#C9F1E9', '#8AD4C8', '#6ABFAF']
      parts.push({
        id: id + side,
        label: text,
        shape: 'rectangle',
        geom: { w: 154, d: 59, h: 10 },
        offset: { wx: source ? 0 : 339, wy: i * 96, wz: 0 },
        style: {
          palette: { top: palette[0], left: palette[1], right: palette[2] },
          text: {
            family: 'sans-serif',
            size: 14,
            weight: '600',
            orient: 'iso',
            color: source ? '#FFFFFF' : '#14324A',
          },
          stroke: { width: 1.3, color: source ? '#193752' : color },
          effects: { cornerRadius: 0, faceSplit: false },
        },
      })
    }
    const failures = events.filter((e) => e.status !== 'ok').length
    const title = { observed: 'observed', 'same-service': 'internal', inferred: 'inferred' }[evidence]
    connectors.push({
      from: id + 'a.port-right',
      to: id + 'b.port-left',
      arrow: 'triangle',
      routing: 'orthogonal2',
      stroke: { width: 2, color, ...(evidence === 'inferred' ? { dash: '9 5' } : {}) },
      label: events.length + ' ' + title + (failures ? ' · ' + failures + ' failed' : ''),
      labelColor: color,
      labelBg: bg,
      labelFontFamily: 'sans-serif',
      labelFontSize: 11,
      labelFontWeight: '600',
    })
  }
  const source = {
    canvas: { background: bg, padding: 17, aspectRatio: -1 },
    nodes: { scene: { shape: 'composite', parts, connectors } },
  }
  return {
    version: 1,
    format: 'json',
    source: JSON.stringify(source, null, 2),
    layout_state: { version: 1, positions: {} },
  }
}
