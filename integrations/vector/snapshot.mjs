// Pass the already filtered, authorized model for this view. No host queries.
export function capture(graph, filter, route, labelPoint) {
  const nodes = graph.getNodes().map((n) => {
    const { x, y, width, height } = n.getBounds()
    if (n.isGroup?.() || n.isVisible?.() === false) throw Error('Use a visible, flat projection.')
    return { id: n.getId(), label: n.getLabel(), x, y, width, height }
  })
  const edges = graph.getEdges().map((e) => {
    if (e.isVisible?.() === false) throw Error('Remove hidden edges before exporting.')
    const d = route?.(e)
    if (!d) throw Error('Supply the actual edge path in graph coordinates.')
    const point = e.getLabel() ? labelPoint?.(e) : null
    if (e.getLabel() && !point) throw Error('Supply the exact label position.')
    return {
      labelX: point?.x,
      labelY: point?.y,
      id: e.getId(),
      from: e.getSource().getId(),
      to: e.getTarget().getId(),
      label: e.getLabel(),
      d,
    }
  })
  return { filter, nodes, edges }
}
// Use only for a host drawing straight segments through its bendpoints.
export function polyline(e) {
  const points = [e.getStartPoint(), ...e.getBendpoints(), e.getEndPoint()]
  return points.map(({ x, y }, i) => (i ? 'L' : 'M') + x + ' ' + y).join(' ')
}
