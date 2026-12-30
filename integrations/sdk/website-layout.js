const slope = Math.tan(Math.PI / 6)
const measure = (s) =>
  Array.from(s ?? '').reduce(
    (n, c) => n + (/[^\x00-\x7F]/.test(c) ? 18 : 10),
    0,
  )
const round = (x) => Math.round(x * 1000) / 1000
const point = (x, y) => [round(x), round(y)]
export function project(x, y, z = 0) {
  return point(x - y, (x + y) * slope - z)
}
// World coordinates are retained for routing. Each projection computes its
// own spacing, label budget and attachment points from the same inventory.
export function layoutTopology(graph, mode = 'iso') {
  if (!['iso', 'plan'].includes(mode) || !graph.groups.length)
    throw Error('Expected iso or plan stages')
  const iso = mode === 'iso',
    ids = new Set(),
    slots = new Set(),
    issues = []
  const stages = graph.groups.map((g, i) => {
    const main = g.id === graph.hub
    const [col, row] = iso ? (g.slot ?? [i, 0]) : (g.planSlot ?? [i, 0])
    if (
      !Number.isSafeInteger(col) ||
      !Number.isSafeInteger(row) ||
      slots.has(col + ',' + row) ||
      ids.has(g.id)
    )
      throw Error('Overlapping or invalid grid stage ' + g.id)
    ids.add(g.id)
    slots.add(col + ',' + row)
    const count = g.children.length,
      cols = Math.max(1, Math.ceil(Math.sqrt(count))),
      rows = Math.max(1, Math.ceil(count / cols))
    const pitch = Math.max(
      84,
      ...g.children.map((n) => Math.ceil((measure(n.name) + 38) / 2)),
    )
    const radius = main ? 66 : Math.max(92, ((rows + cols) * pitch) / 4 + 22)
    const w = main
      ? Math.max(186, measure(g.name) + 36, measure(g.note) + 32)
      : Math.max(
          196,
          measure(g.name) + 54,
          ...g.children.map((n) =>
            Math.max(measure(n.name) + 70, (n.operation?.length ?? 0) * 9 + 62),
          ),
        )
    const h = main
      ? 182
      : 64 + g.children.reduce((sum, n) => sum + (n.operation ? 52 : 49), 0)
    return {
      ...g,
      main,
      col,
      row,
      cols,
      rows,
      pitch,
      rx: iso ? radius : w / 2,
      ry: iso ? radius : h / 2,
    }
  })
  const maxRadius = Math.max(...stages.map((s) => s.rx)),
    separation = 2 * maxRadius + 84
  const columns = new Map(),
    rows = new Map()
  for (const s of stages) {
    columns.set(s.col, Math.max(columns.get(s.col) ?? 0, s.rx))
    rows.set(s.row, Math.max(rows.get(s.row) ?? 0, s.ry))
  }
  const arrange = (entries, gap) => {
    let pos = 0
    for (const k of [...entries.keys()].sort((a, b) => a - b)) {
      const r = entries.get(k)
      entries.set(k, pos + r)
      pos += 2 * r + gap
    }
  }
  arrange(columns, 94)
  arrange(rows, 88)
  const tx = (x, y) => (iso ? project(x, y) : point(x, y))
  for (const s of stages) {
    s.x = iso ? s.col * separation : columns.get(s.col)
    s.y = iso ? s.row * separation : rows.get(s.row)
    s.center = tx(s.x, s.y)
    s.ports = []
  }
  const lookup = new Map(stages.map((s) => [s.id, s]))
  const port = (s, peer) => {
    const dx = peer.x - s.x,
      dy = peer.y - s.y
    const axis = dx === 0 ? 'y' : 'x'
    const sign = Math.sign(axis === 'y' ? dy : dx)
    const p = { axis, sign }
    s.ports.push(p)
    return p
  }
  const seen = new Set()
  const edges = graph.edges.map((e) => {
    if (
      !e.id ||
      seen.has(e.id) ||
      !['navigation', 'physical', 'call'].includes(e.kind)
    )
      throw Error('Invalid or duplicate route ' + e.id)
    seen.add(e.id)
    const a = lookup.get(e.from),
      b = lookup.get(e.to)
    if (!a || !b || a === b)
      throw Error('Expected distinct stage endpoints for ' + e.id)
    return { ...e, start: port(a, b), end: port(b, a) }
  })
  for (const s of stages) {
    for (const side of ['x', 'y'])
      for (const d of [-1, 1]) {
        const ports = s.ports.filter((p) => p.axis === side && p.sign === d)
        ports.forEach((p, i) => {
          const offset =
            (i - (ports.length - 1) / 2) *
            Math.min(25, ((side === 'x' ? s.ry : s.rx) * 1.45) / ports.length)
          p.world = [
            s.x + (side === 'x' ? s.rx * d : offset),
            s.y + (side === 'y' ? s.ry * d : offset),
          ]
          p.at = tx(...p.world)
        })
      }
  }
  // The shortest dogleg is preferred. When it crosses an intermediate
  // group, try the gutters alongside that row or column. A route that still
  // collides is returned with explicit diagnostics for the reading fallback.
  function overlaps(a, b, s) {
    return (
      Math.max(a[0], b[0]) > s.x - s.rx &&
      Math.min(a[0], b[0]) < s.x + s.rx &&
      Math.max(a[1], b[1]) > s.y - s.ry &&
      Math.min(a[1], b[1]) < s.y + s.ry
    )
  }
  function avoid(points, e) {
    const obstacles = stages.filter((s) =>
      points.slice(1).some((p, i) => overlaps(points[i], p, s)),
    )
    if (!obstacles.length) return points
    const along = e.start.axis === 'x' ? 0 : 1,
      across = 1 - along
    const a = points[0],
      b = points.at(-1),
      step = e.start.sign * 28
    if ((b[along] - a[along]) * Math.sign(step) <= 56) return points
    const pos = (s) => (across ? s.y : s.x),
      half = (s) => (across ? s.ry : s.rx)
    const channels = [
      Math.min(...obstacles.map((s) => pos(s) - half(s))) - 30,
      Math.max(...obstacles.map((s) => pos(s) + half(s))) + 30,
    ]
    const cost = (v) => Math.abs(a[across] - v) + Math.abs(b[across] - v)
    const xy = (u, v) => (along ? [v, u] : [u, v])
    for (const c of channels.sort((u, v) => cost(u) - cost(v))) {
      const p = a[along] + step,
        q = b[along] - step
      const route = [
        a,
        xy(p, a[across]),
        xy(p, c),
        xy(q, c),
        xy(q, b[across]),
        b,
      ]
      if (
        route
          .slice(1)
          .every((pt, i) => !stages.some((s) => overlaps(route[i], pt, s)))
      )
        return route
    }
    return points
  }
  const previous = []
  for (const e of edges) {
    const [x, y] = e.start.world,
      [u, v] = e.end.world
    const mid =
      e.start.axis === 'x'
        ? [
            [(x + u) / 2, y],
            [(x + u) / 2, v],
          ]
        : [
            [x, (y + v) / 2],
            [u, (y + v) / 2],
          ]
    const points = avoid(
      [e.start.world, ...(x === u || y === v ? [] : mid), e.end.world],
      e,
    )
    e.points = points.map((p) => tx(...p))
    for (let i = 1; i < points.length; i++) {
      const [a, b] = points[i - 1],
        [c, d] = points[i]
      const x1 = Math.min(a, c),
        x2 = Math.max(a, c),
        y1 = Math.min(b, d),
        y2 = Math.max(b, d)
      for (const s of stages)
        if (overlaps(points[i - 1], points[i], s))
          issues.push({ id: e.id, obstacle: s.id })
      for (const r of previous) {
        if (r.id === e.id) continue
        if (
          (x1 === x2 &&
            r.y1 === r.y2 &&
            r.x1 < x1 &&
            x1 < r.x2 &&
            y1 < r.y1 &&
            r.y1 < y2) ||
          (y1 === y2 &&
            r.x1 === r.x2 &&
            r.y1 < y1 &&
            y1 < r.y2 &&
            x1 < r.x1 &&
            r.x1 < x2) ||
          (x1 === x2 &&
            r.x1 === r.x2 &&
            x1 === r.x1 &&
            Math.min(y2, r.y2) > Math.max(y1, r.y1)) ||
          (y1 === y2 &&
            r.y1 === r.y2 &&
            y1 === r.y1 &&
            Math.min(x2, r.x2) > Math.max(x1, r.x1))
        )
          issues.push({ id: e.id, crossing: r.id })
      }
      previous.push({ id: e.id, x1, y1, x2, y2 })
    }
  }
  const rects = stages.map((s) => {
    const [x, y] = s.center
    const dx = iso ? Math.max(s.rx * 2, measure(s.name) / 2) : s.rx
    const dy = iso ? s.rx * 2 * slope : s.ry
    return [
      x - dx,
      y - dy - (iso ? (s.main ? 91 : 52) : 0),
      x + dx,
      y + dy + (iso ? 62 : 0),
    ]
  })
  for (const e of edges)
    for (const [x, y] of e.points) rects.push([x - 8, y - 8, x + 8, y + 8])
  const min = (j) => Math.floor(Math.min(...rects.map((r) => r[j]))) - 16,
    max = (j) => Math.ceil(Math.max(...rects.map((r) => r[j]))) + 16
  return {
    mode,
    stages,
    edges,
    issues,
    viewBox: [min(0), min(1), max(2) - min(0), max(3) - min(1)],
  }
}
