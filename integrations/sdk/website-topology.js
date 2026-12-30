// Port locations are normalized to each rail's own viewBox. Reversing a
// directed relation changes its travel direction, not its physical owner.
export function capabilityGraph(map) {
  const { items, hub, clients } = map
  const nodes = [
    ...items.map((n) => ({ ...n, side: 'left' })),
    { ...hub, side: 'hub' },
    ...clients.map((n) => ({ ...n, side: 'right' })),
  ]
  return {
    version: 1,
    hub: hub.id,
    nodes,
    edges: nodes
      .filter((n) => n.id !== hub.id)
      .map((n) => ({ id: n.id, from: n.id, to: hub.id, kind: 'navigation' })),
  }
}
export function hubPorts(graph) {
  const { nodes, edges, hub } = graph
  const order = new Map(nodes.map((n, i) => [n.id, i]))
  if (
    !order.has(hub) ||
    order.size !== nodes.length ||
    nodes.some(
      (n) =>
        typeof n.id !== 'string' ||
        !n.id ||
        (n.id !== hub && !['left', 'right'].includes(n.side)),
    )
  )
    throw Error('Invalid hub or duplicate node')
  const byNode = new Map(nodes.map((n) => [n.id, []])),
    seen = new Set()
  for (const e of edges) {
    const outer = e.from === hub ? e.to : e.to === hub ? e.from : null
    if (
      !outer ||
      !order.has(outer) ||
      outer === hub ||
      typeof e.id !== 'string' ||
      !e.id ||
      seen.has(e.id) ||
      !['physical', 'navigation', 'call'].includes(e.kind)
    )
      throw Error('Invalid hub relation ' + e.id)
    seen.add(e.id)
    byNode.get(outer).push(e)
  }
  const routes = []
  for (const side of ['left', 'right']) {
    const group = nodes.filter((n) => n.id !== hub && n.side === side)
    const x = side === 'left' ? 0 : 100
    group.forEach((n, i) => {
      const parallel = byNode.get(n.id)
      parallel.forEach((e, j) => {
        const y = ((i + (j + 1) / (parallel.length + 1)) * 100) / group.length
        const reverse = e.from === hub
        const a = [x, y],
          b = [100 - x, 50]
        const points = reverse
          ? [b, [50, 50], [50, y], a]
          : [a, [50, y], [50, 50], b]
        routes.push({
          ...e,
          side,
          node: n.id,
          port: j,
          points,
          d:
            'M ' +
            points[0].join(' ') +
            ' C ' +
            points.slice(1).flat().join(' '),
        })
      })
    })
  }
  return {
    version: 1,
    routes,
    collapsed: ['left', 'right'].map((side) => ({
      side,
      edges: routes.filter((r) => r.side === side).map((r) => r.id),
    })),
  }
}

// Named website views use the exact source edges, even when an edge has
// the same pair of endpoints as another one.
export function graphFromOutline(outline, map, stages) {
  if (outline.version !== 1 || outline.model_sha256 !== map.source)
    throw Error('Stale outline')
  const all = new Map(outline.nodes.map((n) => [n.id, n]))
  if (
    all.size !== outline.nodes.length ||
    !stages.some((s) => s.id === map.hub.id)
  )
    throw Error('Invalid group inventory')
  const excluded = new Set()
  const names = new Map(
    [...map.items, ...map.clients, map.hub].map((n) => [n.id, n]),
  )
  const groups = stages.map(({ id, ...rest }) => {
    if (!all.has(id) || excluded.has(id))
      throw Error('Unknown or duplicate stage ' + id)
    excluded.add(id)
    const children = outline.nodes
      .filter((n) => n.parent === id)
      .map((n) => {
        if (excluded.has(n.id)) throw Error('Repeated member ' + n.id)
        excluded.add(n.id)
        return { ...n, name: n.name || n.id, ...names.get(n.id) }
      })
    return { ...rest, ...all.get(id), name: all.get(id).name || id, children }
  })
  if (excluded.size !== all.size)
    throw Error(
      'Unmapped nodes: ' +
        [...all.keys()].filter((k) => !excluded.has(k)).join(', '),
    )
  const edges = outline.edges.map((e) => ({
    ...e,
    id: String(e.index),
    kind: e.arrow === 'none' ? 'physical' : 'call',
  }))
  if (new Set(edges.map((e) => e.id)).size !== edges.length)
    throw Error('Duplicate edge index')
  return { version: 1, source: map.source, groups, edges, hub: map.hub.id }
}
export function tracePath(graph, id, proof) {
  const { groups, edges, hub } = graph
  const owner = groups.find((g) => g.children.some((n) => n.id === id))
  if (!owner) return { nodes: [], edges: [] }
  const ingress = edges.filter((e) => e.kind === 'call' && e.to === hub)
  const exits = edges.filter(
    (e) => e.kind === 'call' && e.from === hub && e.to === owner.id,
  )
  if (!exits.length) return { nodes: [id, owner.id], edges: [] }
  const nodes = [...ingress.map((e) => e.from), hub, owner.id, id]
  const active = [...ingress, ...exits]
  if (
    proof?.model === graph.source &&
    proof.from === id &&
    typeof proof.source === 'string' &&
    proof.source.trim()
  ) {
    const dest = groups.find((g) => g.children.some((n) => n.id === proof.to))
    const edge = edges.find(
      (e) =>
        e.kind === 'call' &&
        e.from === owner.id &&
        e.to === dest?.id &&
        e.id === proof.edge,
    )
    if (edge) {
      nodes.push(dest.id, proof.to)
      active.push(edge)
    }
  }
  return { nodes: [...new Set(nodes)], edges: active.map((e) => e.id) }
}
