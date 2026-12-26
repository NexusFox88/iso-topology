import { digest } from './catalog.js'

// A source ID is evidence. A drawing ID must also be safe in a port reference.
export function builder() {
  const vertices = new Map(),
    edges = [],
    warnings = new Set()
  const id = (key) => 'n' + digest(key).slice(0, 15)
  function node(key, label, kind, metadata = {}) {
    if (typeof key !== 'string' || !key.trim() || typeof label !== 'string' || !label.trim())
      throw Error('Missing object ID or label.')
    if (vertices.size >= 40 && !vertices.has(key)) throw Error('Narrow the export to 40 nodes.')
    if (vertices.has(key)) throw Error('Ambiguous source object ID.')
    vertices.set(key, { id: id(key), sourceId: key, label, kind, ...metadata })
  }
  function edge(a, b, kind, detail = {}) {
    if (!vertices.has(a) || !vertices.has(b)) {
      warnings.add('Unresolved ' + kind + ' endpoint: ' + (!vertices.has(a) ? a : b))
      return
    }
    if (edges.length >= 256) throw Error('Narrow the export to 256 connections.')
    edges.push({ from: id(a), to: id(b), kind, ...detail })
  }
  return {
    node,
    edge,
    warn: (msg) => warnings.add(msg),
    has: (key) => vertices.has(key),
    keys: () => [...vertices.keys()],
    finish() {
      if (!vertices.size) throw Error('No supported objects found in this snapshot.')
      return { version: 1, nodes: [...vertices.values()], edges, warnings: [...warnings] }
    },
  }
}
const palettes = {
  compose: ['#F2F8FF', '#1457A6', '#0E3274', '#1D428A', '#A8CBFF', '#628AC1', '#799CCE'],
  kubernetes: ['#F7F9FE', '#305EDB', '#133BA1', '#2849BA', '#9FC5FC', '#527AB3', '#749AC9'],
  dbt: ['#FFF6ED', '#A9371D', '#631E17', '#7F2914', '#FEB687', '#B76238', '#E4905C'],
  terraform: ['#F7F5FD', '#6344B8', '#3D287F', '#503996', '#CCBAFA', '#8D71CC', '#A68AE4'],
  openapi: ['#F2F8F6', '#146052', '#15413D', '#17564C', '#9FCEAC', '#59875D', '#78A489'],
  langgraph: ['#F2F6F7', '#193944', '#0A2026', '#12313A', '#99C8C3', '#39716B', '#619E97'],
  otel: ['#FAF6F0', '#334661', '#152A46', '#243652', '#FFD186', '#A36E1C', '#E29E34'],
}
export function draw(graph, adapter) {
  const [background, a, b, c, d, e, f] = palettes[adapter]
  const { nodes, edges } = graph
  const positions = {}
  const levels = new Map()
  // Visit a component once. Cycles are retained without unbounded ranking.
  const visit = (initial) => {
    const queue = [initial]
    levels.set(initial, 0)
    for (const id of queue)
      for (const edge of edges) {
        if (edge.from !== id || levels.has(edge.to)) continue
        levels.set(edge.to, levels.get(id) + 1)
        queue.push(edge.to)
      }
  }
  for (const n of nodes) if (!edges.some((e) => e.to === n.id)) visit(n.id)
  for (const n of nodes) if (!levels.has(n.id)) visit(n.id)
  const columns = new Map()
  for (const n of nodes) {
    const key = levels.get(n.id)
    if (!columns.has(key)) columns.set(key, [])
    columns.get(key).push(n.id)
  }

  const parts = nodes.map((n) => {
    const x = levels.get(n.id),
      column = columns.get(x)
    const wx = 720 * x,
      wy = 480 * column.indexOf(n.id)
    const geom = { w: 360, d: 208, h: 64 }
    positions[n.id] = { x: wx, y: wy, z: 0, ...geom }
    const focal =
      ['service', 'Service', 'model', 'review'].includes(n.kind) ||
      (n.kind === 'resource' && x === 0)
    return {
      id: n.id,
      label: n.label,
      offset: { wx, wy, wz: 0 },
      geom,
      shape: ['source', 'volume'].includes(n.kind) ? 'cylinder' : 'rectangle',
      style: {
        text: { size: 40, weight: '600', orient: 'iso', color: focal ? '#F5FCFD' : '#132F4B' },
        palette: focal ? { top: a, left: b, right: c } : { top: d, left: e, right: f },
      },
    }
  })
  const connectors = edges.map((e) => {
    const src = positions[e.from],
      dst = positions[e.to]
    const backward = src.x > dst.x && src.y === dst.y
    const lower = dst.y > src.y
    const waypoints = [
      { wx: src.x + src.w / 2, wy: src.y + src.d + 175 },
      { wx: dst.x + dst.w / 2, wy: src.y + src.d + 175 },
    ]
    return {
      from: e.from + (backward || lower ? '.port-front' : ''),
      to: e.to + (backward ? '.port-front' : lower && src.x === dst.x ? '.port-back' : ''),
      ...(backward ? { waypoints, planWaypoints: waypoints } : {}),
      routing: 'orthogonal2',
      arrow: 'triangle',
      label: e.label ?? e.kind.replaceAll('_', ' '),
      labelFontSize: 32,
      labelColor: '#132F4B',
      labelBg: background,
      labelFontFamily: 'Source Sans Pro',
      stroke: {
        width: 6,
        color: backward ? '#AF4D23' : a,
        ...(['depends_on', 'reference', 'conditional'].includes(e.kind) ? { dash: '14 8' } : {}),
      },
    }
  })
  const source = {
    canvas: { padding: 56, background, aspectRatio: -1 },
    nodes: { scene: { shape: 'composite', parts, connectors } },
  }
  return {
    version: 1,
    format: 'json',
    source: JSON.stringify(source, null, 2),
    layout_state: {
      version: 1,
      presentation: 'compact',
      purpose: 'overview',
      display_width: 1600,
      positions,
    },
  }
}
