// A snapshot describes declared dependencies. Only copy the fields used on screen.
const paper = '#F8FBFF'
const palette = new Map(
  Object.entries({
    entry: '0B65C2 004F9E 003D7F 064783 FFFFFF',
    logic: 'E1EEFF B5D3FA 93BDF1 477BBB 103C70',
    hub: '102F53 0D2643 071B32 061F40 FFFFFF',
    data: 'D1F4EF 92E0D3 6BC8BE 238879 005D53',
    external: 'FCE0E9 F1ADC4 E790AB B43261 881039',
    integration: 'EAE3FF C3B5F1 AD97EF 7456AA 463181',
  }),
)
const icons = new Map(
  Object.entries({
    'rest-endpoint': 'globe',
    'rest-client': 'cloud',
    database: 'database',
    'message-broker': 'stream',
    repository: 'table',
    cache: 'bolt',
    entity: 'doc',
    scheduled: 'gauge',
    messaging: 'queue',
    'http-service': 'cloud',
    bean: 'code',
  }),
)

function field(value, key) {
  if (typeof value !== 'string' || !value.trim() || value.length > 2048 || /[\x00-\x1f\x7f]/.test(value))
    throw Error('Invalid component map field ' + key)
  return value
}
async function alias(value) {
  const bytes = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(value))
  return 'n' + [...new Uint8Array(bytes, 0, 12)].map((b) => b.toString(16).padStart(2, '0')).join('')
}

export async function graph(raw) {
  if (!Array.isArray(raw?.nodes) || !Array.isArray(raw.edges))
    throw Error('Choose a Quarkus architecture JSON file with nodes and edges.')
  if (!raw.nodes.length) throw Error('No components found. Add a CDI bean or open a snapshot.')
  if (raw.nodes.length > 40 || raw.edges.length > 256)
    throw Error('Choose a smaller module with at most 40 components and 256 links.')
  const byID = new Map()
  const nodes = await Promise.all(
    raw.nodes.map(async (n) => {
      const id = await alias(field(n?.id, 'id'))
      if (byID.has(n.id)) throw Error('Duplicate component ID.')
      byID.set(n.id, id)
      return {
        id,
        name: field(n.name, 'name'),
        layer: field(n.layer ?? 'logic', 'layer'),
        kind: field(n.kind, 'kind'),
      }
    }),
  )
  const seen = new Map()
  const edges = await Promise.all(
    raw.edges.map(async (e) => {
      const from = byID.get(e?.source),
        to = byID.get(e?.target)
      if (!from || !to) throw Error('Link refers to a missing component.')
      if (from === to) throw Error('This map cannot show self-references.')
      const kind = field(e.kind, 'kind'),
        label = e.label ? field(e.label, 'label') : ''
      const key = JSON.stringify([from, to, kind, label])
      const ordinal = seen.get(key) ?? 0
      seen.set(key, ordinal + 1)
      return { id: await alias(key + ordinal), from, to, kind, label }
    }),
  )
  const byKey = (a, b) => (a.id < b.id ? -1 : a.id > b.id ? 1 : 0)
  return { nodes: nodes.sort(byKey), edges: edges.sort(byKey) }
}

// Traverse incoming links iteratively, retaining cycles and parallel edges exactly once.
export function upstream({ edges }, start) {
  const nodes = new Set([start]),
    links = new Set()
  for (const target of nodes) {
    for (const e of edges)
      if (e.to === target) {
        nodes.add(e.from)
        links.add(e.id)
      }
  }
  return { nodes, links }
}

export function arrange({ nodes, edges }, previous = {}) {
  const queue = []
  const pos = {},
    slots = new Set()
  const adjacent = (id) => edges.filter((e) => e.from === id || e.to === id)
  const rank = [...nodes].sort((a, b) => adjacent(b.id).length - adjacent(a.id).length)
  function put(id, x, y) {
    let step = 0
    while (slots.has([x, y].join())) y += ++step % 2 ? step : -step
    slots.add([x, y].join())
    pos[id] = [x, y]
    queue.push(id)
  }
  for (const { id } of rank) {
    const p = previous?.[id]
    if (Array.isArray(p) && p.length === 2 && p.every((i) => Number.isInteger(i) && Math.abs(i) < 100))
      put(id, ...p)
  }
  function fill(id) {
    const [x, y] = pos[id]
    const neighbors = adjacent(id).sort(
      (a, b) =>
        adjacent(b.from === id ? b.to : b.from).length - adjacent(a.from === id ? a.to : a.from).length,
    )
    for (const { from, to } of neighbors) {
      const other = from === id ? to : from
      if (pos[other]) continue
      const dx = from === id ? 1 : -1
      if (!slots.has([x + dx, y].join())) put(other, x + dx, y)
      else if (!slots.has([x, y + 1].join())) put(other, x, y + 1)
      else if (!slots.has([x, y - 1].join())) put(other, x, y - 1)
      else put(other, x + dx, y)
    }
  }
  // Grow the known components first. Disconnected groups start their own traversal.
  let next = 0
  for (const { id } of rank) {
    while (next < queue.length) fill(queue[next++])
    if (!pos[id]) put(id, 0, 0)
  }
  return pos
}

function short(s) {
  const chars = Array.from(s)
  return chars.length <= 18 ? s : chars.slice(0, 17).join('') + '…'
}

export function project({ nodes, edges }, pos) {
  const parts = nodes.map(({ id, name, kind, layer }) => {
    const [x, y] = pos[id]
    const hub = kind === 'bean' && edges.filter((e) => e.from === id).length > 2
    const role = kind === 'database' ? 'data' : hub ? 'hub' : layer
    const [top, left, right, stroke, color] = (palette.get(role) || palette.get('logic'))
      .split(' ')
      .map((c) => '#' + c)
    const glyph = hub ? 'layers' : icons.get(kind) || 'gear'
    return {
      id,
      label: short(name),
      shape: 'rectangle',
      geom: { w: 156, d: 96, h: 16 },
      offset: { wx: x * 306, wy: y * 207, wz: 0 },
      icon: 'iso://glyph/' + glyph + '/' + color.slice(1),
      style: {
        palette: { top, left, right },
        stroke: { color: stroke, width: 1 },
        text: { family: 'sans-serif', size: 19, weight: '600', orient: 'iso', color },
        effects: { cornerRadius: 0 },
      },
    }
  })
  const connectors = edges.map((e) => {
    let { from, to } = e
    const [x, y] = pos[from],
      [u, v] = pos[to]
    const pair = edges.filter(
      (o) => (o.from === from && o.to === to) || (o.from === to && o.to === from),
    )
    if ((x === u || y === v) && pair.length <= 5) {
      const suffix =
        pair.length === 1 ? '' : '-' + Math.round((100 * (pair.indexOf(e) + 0.5)) / pair.length)
      const sides =
        x === u
          ? v > y
            ? ['front', 'back']
            : ['back', 'front']
          : u > x
            ? ['right', 'left']
            : ['left', 'right']
      from += '.port-' + sides[0] + suffix
      to += '.port-' + sides[1] + suffix
    }
    const color = e.kind === 'delivers' ? '#AF164A' : '#28659F'
    const link = { from, to, routing: 'orthogonal2', arrow: 'triangle', stroke: { color, width: 2.2 } }
    if (e.label || e.kind !== 'injects')
      Object.assign(link, {
        label: short(e.label || e.kind),
        labelColor: color,
        labelBg: paper,
        labelFontFamily: 'sans-serif',
        labelFontSize: 15,
        labelFontWeight: '600',
      })
    return link
  })
  const source = JSON.stringify(
    {
      canvas: { background: paper, padding: 22, aspectRatio: -1, iconMode: 'face' },
      nodes: { scene: { shape: 'composite', parts, connectors } },
    },
    null,
    2,
  )
  return JSON.stringify(
    { version: 1, format: 'json', source, layout_state: { version: 1, positions: {} } },
    null,
    2,
  )
}
