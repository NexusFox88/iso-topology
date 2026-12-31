import { stable, pretty } from '../plates/io.mjs'

const side = { R: 'right', L: 'left', B: 'front', T: 'back' }
const direction = { R: [1, 0], L: [-1, 0], B: [0, 1], T: [0, -1] }
const lineError = (n, s) => {
  throw Error('Line ' + n + ' · ' + s)
}
export function parse(input) {
  const groups = [],
    services = [],
    edges = [],
    known = new Map()
  let started = false
  for (const [i, raw] of input.split(/\r?\n/).entries()) {
    const n = i + 1,
      s = raw.trim()
    if (!s || /^%%(?!\{)/.test(s)) continue
    if (!started) {
      if (!/^architecture(?:-beta)?$/.test(s)) lineError(n, 'Expected architecture-beta.')
      started = true
      continue
    }
    const item = s.match(
      /^(service|group|junction)\s+([A-Za-z][\w-]*)(?:\(([\w:-]+)\))?(?:\[([\p{L}\p{N} ._-]+)\])?(?:\s+in\s+([A-Za-z][\w-]*))?$/u,
    )
    if (item) {
      const [, kind, id, icon, label, group] = item
      if (known.has(id)) lineError(n, 'Duplicate identifier.')
      if (group && known.get(group)?.kind !== 'group') lineError(n, 'Declare the group first.')
      if (kind === 'group' && group) lineError(n, 'Nested boundaries are unsupported.')
      if (kind === 'junction' && (label || icon)) lineError(n, 'Junctions have no icon or title.')
      const node = { kind, id, icon, label: label || id, group, line: n }
      known.set(id, node)
      ;(kind === 'group' ? groups : services).push(node)
      continue
    }
    const connection = s.match(/^([\w-]+):([LRTB])\s*(-->|<--|--)\s*([LRTB]):([\w-]+)$/)
    if (!connection) lineError(n, 'Unsupported syntax. Use a single port pair per line.')
    const [, a, p, arrow, q, b] = connection
    if (![a, b].every((id) => known.has(id) && known.get(id).kind !== 'group') || a === b)
      lineError(n, 'Expected two distinct, previously declared services or junctions.')
    const [from, start, end, to] = arrow === '<--' ? [b, q, p, a] : [a, p, q, b]
    edges.push({
      id: stable(from, start, end, to, arrow !== '--'),
      from,
      start,
      end,
      to,
      directed: arrow !== '--',
      line: n,
    })
  }
  if (!services.length || known.size > 40 || edges.length > 256)
    throw Error('Use one to 40 items and up to 256 edges.')
  const seen = new Set()
  for (const e of edges) {
    if (seen.has(e.id)) lineError(e.line, 'Duplicate edge.')
    seen.add(e.id)
  }
  for (const g of groups) if (!services.some((s) => s.group === g.id)) lineError(g.line, 'Empty group.')
  return { groups, services, edges }
}

// Place connected services according to the two authored sides, once per component.
// An existing project's coordinates take priority over all new suggestions.
function grid(model, old) {
  const points = new Map(),
    queue = []
  let right = -1
  const put = (id, x, y) => {
    while ([...points.values()].some(([u, v]) => Math.abs(x - u) < 0.86 && Math.abs(y - v) < 0.84)) y++
    points.set(id, [x, y])
    queue.push(id)
    right = Math.max(right, x)
  }
  const prior = new Map()
  if (old) {
    if (old.format !== 'json' || old.version !== 1)
      throw Error('Save the previous JSON project in Studio.')
    for (const p of JSON.parse(old.source).nodes.scene.parts) {
      for (const n of p.parts ?? [p]) {
        const x = (p === n ? 0 : p.offset.wx) + n.offset.wx + n.geom.w / 2
        const y = (p === n ? 0 : p.offset.wy) + n.offset.wy + n.geom.d / 2
        if (![x, y].every((v) => Number.isFinite(v) && Math.abs(v) < 50000))
          throw Error('Invalid saved coordinates.')
        prior.set(n.id, [x / 332, y / 272])
      }
    }
  }
  for (const node of model.services) {
    const xy = prior.get(stable(node.id))
    if (xy) {
      points.set(node.id, xy)
      queue.push(node.id)
      right = Math.max(right, xy[0])
    }
  }
  while (points.size < model.services.length) {
    if (!queue.length) put(model.services.find((n) => !points.has(n.id)).id, right + 1, 0)
    const id = queue.shift()
    const [x, y] = points.get(id)
    for (const e of model.edges) {
      if (id !== e.from && id !== e.to) continue
      const forward = id === e.from,
        other = forward ? e.to : e.from
      if (points.has(other)) continue
      const [dx, dy] = direction[forward ? e.start : e.end],
        [ox, oy] = direction[forward ? e.end : e.start]
      put(other, x + Math.sign(dx - ox), y + Math.sign(dy - oy))
    }
  }
  return points
}
const brand = {
  aws: ['#283B53', '#FFFFFF', '#FCE8D3', '#DD6C13', '#FFF7ED'],
  azure: ['#115792', '#FFFFFF', '#C0E1FA', '#0472BA', '#ECF7FE'],
  gcp: ['#164DA9', '#FFFFFF', '#BFD6FF', '#155ECB', '#ECF3FF'],
  neutral: ['#26445B', '#FFFFFF', '#DBE8F3', '#167266', '#E7F6F3'],
}
export function project(model, icons, previous) {
  const positions = grid(model, previous),
    warnings = []
  const prefix = model.services.map((n) => n.icon?.split(':')[0]).find((k) => Object.hasOwn(brand, k))
  const [ink, paper, shadow, tint, fill] = brand[prefix ?? 'neutral']
  const parts = [],
    inner = new Map()
  for (const n of model.services) {
    const [x, y] = positions.get(n.id)
    const joint = n.kind === 'junction',
      w = joint ? 38 : 166,
      d = joint ? 38 : 128
    const icon = Object.hasOwn(icons, n.icon) ? icons[n.icon] : null
    if (n.icon && !icon) warnings.push('Line ' + n.line + ' · No local icon. Using the service label.')
    if (
      icon &&
      !/^(?:cloud:\/\/[a-z0-9-]+@\d+\/[a-z0-9-]+|iso:\/\/glyph\/[a-z0-9-]+\/[a-fA-F0-9]{6})$/.test(icon)
    )
      lineError(n.line, 'Use a local glyph or bundled cloud symbol.')
    const top = joint
      ? tint
      : n.icon === 'azure:firewall'
        ? '#FFE6DC'
        : n.icon === 'gcp:storage'
          ? '#D9F3E4'
          : n.icon === 'aws:ecs'
            ? '#FFF0D9'
            : paper
    const part = {
      id: stable(n.id),
      label: joint ? '' : n.label,
      shape: 'rectangle',
      ...(icon ? { icon } : {}),
      offset: { wx: x * 332 - w / 2, wy: y * 272 - d / 2, wz: n.group ? 12 : 22 },
      geom: { w, d, h: 18 },
      style: {
        palette: { top, left: shadow, right: fill },
        stroke: { width: 1.6, color: joint ? tint : ink },
        text: {
          orient: 'iso',
          family: 'Source Sans Pro',
          color: ink,
          size: prefix === 'gcp' ? 25 : 22,
          weight: '600',
        },
        effects: { cornerRadius: 0, faceSplit: false },
      },
    }
    if (!n.group) parts.push(part)
    else {
      if (!inner.has(n.group)) inner.set(n.group, [])
      inner.get(n.group).push(part)
    }
  }
  for (const g of model.groups) {
    const children = inner.get(g.id)
    const wx = Math.min(...children.map((n) => n.offset.wx)) - (prefix === 'azure' ? 59 : 37),
      wy = Math.min(...children.map((n) => n.offset.wy)) - 57
    const w = Math.max(...children.map((n) => n.offset.wx + n.geom.w)) + 37 - wx,
      d = Math.max(...children.map((n) => n.offset.wy + n.geom.d)) + 37 - wy
    for (const n of children) {
      n.offset.wx -= wx
      n.offset.wy -= wy
    }
    parts.unshift({
      id: stable(g.id),
      shape: prefix === 'aws' ? 'boundary' : 'group',
      label: g.label,
      parts: children,
      offset: { wx, wy, wz: 0 },
      geom: { w, d, h: 10 },
      style: {
        palette: { top: fill, left: shadow, right: shadow },
        text: { size: prefix === 'gcp' ? 25 : 22, color: ink, weight: '600' },
        stroke: { width: 1.6, color: tint, ...(prefix === 'aws' ? { dash: '7 5' } : {}) },
      },
    })
  }
  const connectors = model.edges.map((e) => ({
    from: stable(e.from) + '.port-' + side[e.start],
    to: stable(e.to) + '.port-' + side[e.end],
    arrow: e.directed ? 'triangle' : 'none',
    routing: 'orthogonal2',
    stroke: { width: 3.2, color: e.directed ? ink : tint },
  }))
  const source = {
    canvas: { background: '#FFFFFF', padding: 24, iconMode: 'face', aspectRatio: -1 },
    nodes: { scene: { shape: 'composite', parts, connectors } },
  }
  return {
    warnings,
    project: {
      version: 1,
      format: 'json',
      source: pretty(source),
      layout_state: { version: 1, positions: {} },
    },
  }
}

// Validate the outgoing and incoming segments in the actual renderer output.
// For iso paths, data-route carries world coordinates in the last two fields.
export function checkPorts(svg, view, model) {
  const elements = [...svg.matchAll(/<path\b[^>]* data-connector="\d+"[^>]*>/g)]
  const seen = new Set()
  for (const [el] of elements) {
    const get = (k) => el.match(new RegExp(' ' + k + '="([^"]*)"'))?.[1]
    const i = Number(get('data-connector')),
      edge = model.edges[i]
    if (!edge || seen.has(i)) throw Error('Missing or ambiguous route identity.')
    seen.add(i)
    if (get('data-from') !== stable(edge.from) || get('data-to') !== stable(edge.to))
      lineError(edge.line, 'Rendered endpoints differ from source.')
    const points =
      view === 'iso'
        ? get('data-route')
            ?.split(' ')
            .map((v) => v.split(',').slice(-2).map(Number))
        : [...get('d').matchAll(/[ML]\s*([-\d.]+)[ ,]+([-\d.]+)/g)].map((m) => [
            Number(m[1]),
            Number(m[2]),
          ])
    if (!points || points.length < 2) lineError(edge.line, 'Missing path geometry.')
    for (const [start, next, port] of [
      [points[0], points[1], edge.start],
      [points.at(-1), points.at(-2), edge.end],
    ]) {
      const [x, y] = direction[port],
        dx = next[0] - start[0],
        dy = next[1] - start[1]
      if (!(x * dx + y * dy > 0 && Math.abs(x * dy - y * dx) < 0.1))
        lineError(edge.line, 'Rendered segment leaves the requested side. Adjust the layout.')
    }
  }
  if (seen.size !== model.edges.length) throw Error('One or more routes are missing.')
}
