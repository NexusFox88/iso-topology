// Stable IDs keep a rack move separate from a change in connectivity.
const colors = {
  physical: ['#142F46', '#081D2D', '#184663', '#F4FBFF'],
  access: ['#8FD3CF', '#23736F', '#41958F', '#103234'],
  server: ['#FED49D', '#BC572D', '#EE8E46', '#46220C'],
  logical: ['#DBE8FC', '#6582AD', '#9BB6DF', '#132943'],
  vlan: ['#554291', '#332262', '#463884', '#FBF9FF'],
}
function style(kind) {
  const [top, left, right, color] = colors[kind]
  return {
    palette: { top, left, right },
    stroke: { color: left, width: 2.5 },
    text: { color, size: 36, weight: '600', orient: 'iso' },
  }
}
export function project(data, layer, previous) {
  if (!['physical', 'logical'].includes(layer)) throw Error('Select physical or logical.')
  const physical = layer === 'physical'
  if (data.devices.length + (physical ? 0 : data.vlans.length) > 40)
    throw Error('Filter to a smaller site or rack for the 40-node renderer.')
  const parts = [],
    positions = {}
  const old = previous ? JSON.parse(previous.source) : undefined
  const saved = new Map(old?.nodes.scene.parts.map((n) => [n.id, n]))
  const links = data[layer]
  const all = physical ? data.devices : [...data.devices, ...data.vlans]
  const degrees = new Map(
    all.map((n) => [n.key, links.filter((l) => l.from === n.key || l.to === n.key).length]),
  )
  const connected = all.filter((n) => degrees.get(n.key))
  const occupied = new Set()
  for (const item of all) {
    const pos = saved.get(item.key)?.offset
    if (pos) occupied.add(pos.wx + ',' + pos.wy)
  }
  const coords = new Map()
  function place(key, x, y) {
    while (occupied.has(x + ',' + y)) y += 400
    occupied.add(x + ',' + y)
    coords.set(key, { wx: x, wy: y, wz: 0 })
  }
  // Keep the rows independent of cable order. Devices without a link remain visible.
  const racks = [...new Set(data.devices.map((n) => n.rack?.id))].sort(
    (a, b) => (a ?? Infinity) - (b ?? Infinity),
  )
  const row = new Map()
  // Group single-membership devices on opposite sides of their VLAN.
  // Multi-membership devices share a separate column and are never duplicated.
  const groups = new Map(data.vlans.map((v) => [v.key, []]))
  for (const link of data.logical)
    if (degrees.get(link.from) === 1) groups.get(link.to)?.push(link.from)
  // A single small switch or VLAN has four clear approach axes. Give each
  // leaf its own direction instead of bending several links around one row.
  // Preserve rack columns, explicit positions and all previous snapshots.
  const hub = all.find((n) => degrees.get(n.key) === all.length - 1)
  const leaves = all.filter((n) => n !== hub)
  if (
    !old && hub && (!physical || racks.length === 1) &&
    leaves.length >= 2 && leaves.length <= 4 &&
    leaves.every((n) => degrees.get(n.key) === 1)
  ) {
    place(hub.key, 560, 440)
    const axes = [[0, 440], [1120, 440], [560, 0], [560, 880]]
    leaves.forEach((leaf, i) => place(leaf.key, ...axes[i]))
  } else if (!physical) {
    let y = 0
    for (const [v, members] of groups) {
      const rows = Math.max(1, Math.ceil(members.length / 2))
      if (!saved.has(v)) place(v, 540, y + 190 * (rows - 1))
      for (const [i, id] of members.entries())
        if (!saved.has(id)) place(id, (i % 2) * 1080, y + 380 * Math.floor(i / 2))
      y += rows * 380 + 80
    }
    let shared = 0,
      isolated = 0
    for (const d of data.devices)
      if (!saved.has(d.key) && !coords.has(d.key)) {
        if (degrees.get(d.key)) place(d.key, 1620, shared++ * 380)
        else {
          place(d.key, 540 * (isolated % 3), y + 380 * Math.floor(isolated / 3))
          isolated++
        }
      }
  }
  for (const item of all) {
    const id = item.key
    const device = id.startsWith('d')
    const previousPart = saved.get(id)
    const isolated = !degrees.get(id)
    const kind = physical
      ? item.role === 'access-switch'
        ? 'access'
        : item.role === 'server'
          ? 'server'
          : 'physical'
      : device
        ? 'logical'
        : 'vlan'
    if (!previousPart && physical && !coords.has(id)) {
      const x = racks.indexOf(item.rack?.id)
      const i = row.get(x) ?? 0
      row.set(x, i + 1)
      const count = data.devices.filter((n) => n.rack?.id === item.rack?.id).length
      const max = Math.max(...racks.map((r) => data.devices.filter((n) => n.rack?.id === r).length))
      place(id, x * 660, i * 480 + 240 * (max - count))
    }
    const offset = previousPart?.offset ?? coords.get(id)
    const geom = previousPart?.geom ?? { w: 300, d: 198, h: device ? 70 : 112 }
    const part = {
      id,
      label: item.label,
      shape: device ? 'rectangle' : 'cylinder',
      offset,
      geom,
      style: style(kind),
    }
    if (previousPart) {
      for (const field of ['style', 'icon', 'shape', 'geom', 'ports', 'anchors'])
        if (field in previousPart) part[field] = previousPart[field]
    } else if (isolated && connected.length) part.style = style('logical')
    parts.push(part)
    positions[id] = previous?.layout_state?.positions?.[id] ?? {
      x: offset.wx,
      y: offset.wy,
      z: offset.wz ?? 0,
      ...geom,
    }
  }
  const connectors = links.map((link) => ({
    from:
      link.from +
      (physical && positions[link.from].y !== positions[link.to].y
        ? positions[link.to].y > positions[link.from].y
          ? '.port-front'
          : '.port-back'
        : ''),
    to:
      link.to +
      (physical && Math.abs(positions[link.to].y - positions[link.from].y) >= 400
        ? positions[link.to].y > positions[link.from].y
          ? '.port-back'
          : '.port-front'
        : ''),
    routing: 'orthogonal2',
    arrow: 'none',
    stroke: {
      color: physical ? '#186C6D' : '#6047A0',
      width: 6,
      ...(!physical ? { dash: '12 8' } : {}),
    },
    ...(physical
      ? {
          label: link.label,
          labelColor: '#0D4747',
          labelBg: '#F4F6F5',
          labelFontSize: 36,
          labelFontWeight: '700',
          labelFontFamily: 'Source Sans Pro',
        }
      : {}),
  }))
  const source = {
    canvas: old?.canvas ?? {
      padding: 60,
      background: physical ? '#F4F6F5' : '#F6F5FB',
      aspectRatio: -1,
    },
    theme: old?.theme ?? { text: { family: 'Source Sans Pro', size: 30 } },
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
