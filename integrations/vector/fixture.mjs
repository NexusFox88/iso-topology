const nodes = Array.from({ length: 120 }, (_, i) => ({
  id: 'n' + i,
  label: 'Service ' + (i + 1),
  x: (i % 12) * 195 - 450,
  y: Math.floor(i / 12) * 105 - 320,
  width: 130,
  height: 48,
}))
const edges = nodes.slice(12).map((b, i) => {
  const a = nodes[i]
  return {
    id: 'edge' + i,
    from: a.id,
    to: b.id,
    d: `M${a.x + 65} ${a.y + 48} v22 h10 V${b.y - 10} h-10 V${b.y}`,
  }
})
edges.push({ id: 'return', from: 'n0', to: 'n119', d: 'M-450 -296 H-530 V710 H1760 V649' })
console.log(JSON.stringify({ filter: 'Production · region A', nodes, edges }))
