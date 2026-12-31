import { parse } from 'yaml'
import { stable, pretty } from '../plates/io.mjs'
const id = (x) => {
  if (typeof x !== 'string' || !x.trim() || x.length > 120 || /[\u0000-\u001f]/.test(x))
    throw Error('Expected an explicit ID or label.')
  return x
}
function index(rows, key = 'id') {
  const map = new Map()
  for (const row of rows) {
    const value = id(row[key])
    if (map.has(value)) throw Error('Duplicate ' + key + '.')
    map.set(value, row)
  }
  return map
}
export function readRackula(text) {
  let data
  try {
    data = parse(text, { maxAliasCount: 0, schema: 'core', logLevel: 'error' })
  } catch {
    throw Error('Malformed Rackula YAML. Use a flat UTF-8 export without aliases.')
  }
  if (!/^\d+\.\d+\.\d+$/.test(data?.version) || parseInt(data.version) !== 26)
    throw Error('Export a current 26.x layout with internal rail positions.')
  if (data.rack && data.racks) throw Error('Choose a single rack or a racks list.')
  const types = index(data.device_types, 'slug'),
    devices = new Map(),
    ports = new Map(),
    racks = [],
    warnings = []
  const input = data.racks ?? [data.rack]
  if (!input.length || input.length > 8) throw Error('Choose one to eight racks.')
  const rackIds = new Set()
  for (const src of input) {
    const rid = id(src.id ?? (input.length === 1 ? 'single' : null)),
      height = src.height
    if (rackIds.has(rid)) throw Error('Duplicate rack ID.')
    rackIds.add(rid)
    if (
      !Number.isInteger(height) ||
      height < 1 ||
      height > 100 ||
      typeof src.desc_units !== 'boolean' ||
      !Number.isSafeInteger(src.starting_unit) ||
      src.starting_unit < 1 ||
      ![10, 19, 21, 23].includes(src.width)
    )
      throw Error('Invalid rail dimensions or numbering.')
    const local = [],
      taken = new Set()
    const display = (u) => src.starting_unit + (src.desc_units ? height - u : u - 1)
    const rack = {
      id: rid,
      name: id(src.name),
      height,
      width: src.width,
      depthMM: src.depth_mm ?? null,
      descending: src.desc_units,
      start: src.starting_unit,
      devices: local,
    }
    if (rack.depthMM !== null && !(Number.isFinite(rack.depthMM) && rack.depthMM > 0))
      throw Error('Invalid rack depth.')
    for (const d of src.devices) {
      const key = id(d.id),
        type = types.get(d.device_type)
      if (!type || devices.has(key)) throw Error('Unknown device type or repeated device ID.')
      if (
        !['front', 'rear', 'both'].includes(d.face) ||
        d.rotation ||
        d.container_id ||
        d.parent_device ||
        d.slot_id ||
        d.device_bay
      )
        throw Error('Only unrotated, whole-width rail equipment is supported.')
      const u = d.position / 6,
        h = type.u_height
      if (
        !Number.isSafeInteger(d.position) ||
        !Number.isInteger(u) ||
        !Number.isInteger(h) ||
        u < 1 ||
        h < 1 ||
        u + h - 1 > height
      )
        throw Error('Use whole-U devices inside the cabinet. Positions count six units per U.')
      if (
        (type.is_full_depth != null && typeof type.is_full_depth !== 'boolean') ||
        (type.is_full_depth === false && d.face === 'both')
      )
        throw Error('Ambiguous depth or mounting side.')
      if (type.is_full_depth == null)
        warnings.push('Depth unavailable for ' + key + '. Reserved the entire U range.')
      const depth = type.is_full_depth === false ? 'half' : type.is_full_depth ? 'full' : 'unknown'
      for (let j = u; j < u + h; j++)
        for (const face of ['front', 'rear']) {
          if (depth === 'half' && face !== d.face) continue
          const slot = face + j
          if (taken.has(slot)) throw Error('Overlapping equipment on the same rail.')
          taken.add(slot)
        }
      const colour = d.colour_override ?? type.colour
      if (!/^#[a-fA-F0-9]{6}$/.test(colour)) throw Error('Use six-digit device colours.')
      const device = {
        id: key,
        part: stable(rid, key),
        name: id(d.name || type.model || type.slug),
        type: id(d.device_type),
        colour,
        face: d.face,
        depth,
        u,
        h,
        range: 'U' + display(u) + (h > 1 ? '–' + display(u + h - 1) : ''),
        ports: [],
      }
      for (const port of d.ports ?? []) {
        const k = id(port.id)
        if (ports.has(k)) throw Error('Duplicate port ID.')
        const entry = { id: k, name: id(port.label || port.template_name), device: key, rack: rid }
        ports.set(k, entry)
        device.ports.push(entry)
      }
      devices.set(key, device)
      local.push(device)
    }
    local.sort((a, b) => b.u - a.u || a.id.localeCompare(b.id))
    racks.push(rack)
  }
  const links = []
  for (const [key, c] of index(data.connections ?? [])) {
    const a = ports.get(c.a_port_id),
      b = ports.get(c.b_port_id)
    if (!a || !b || a === b) throw Error('Missing or invalid port reference.')
    links.push({ id: key, name: id(c.label || key), a, b })
  }
  return { version: 1, racks, links, warnings }
}

export function crossCheck(model, mapping, inventory) {
  const out = []
  for (const l of model.links) {
    const ends = [l.a, l.b].map((p) => {
      const device = mapping.devices?.[p.device],
        port = mapping.ports?.[p.id]
      if (!Number.isSafeInteger(device) || !Number.isSafeInteger(port)) return null
      if (!inventory.devices.some((d) => d.id === device && d.interfaces.some((i) => i.id === port)))
        return null
      return port
    })
    const matches = inventory.physical.filter(
      (c) =>
        ends.every((e) => e !== null) &&
        ends[0] !== ends[1] &&
        ends.every((p) => c.interfaces.includes(p)),
    )
    out.push({
      id: l.id,
      status: ends.includes(null)
        ? 'unmapped'
        : matches.length === 1
          ? 'matched'
          : matches.length
            ? 'ambiguous'
            : 'different',
      cable: matches.length === 1 ? matches[0].id : null,
    })
  }
  return out
}
const unit = 34
const steel = ['#E2EDF7', '#A3B4CA', '#839BB7']
export function equipment(r, view) {
  const w = r.width * 12,
    d = Math.round(Math.max(135, Math.min(245, (r.depthMM ?? 800) * 0.225)))
  const parts = []
  function box(part, x, y, z, width, depth, h, [top, left, right]) {
    parts.push({
      id: part,
      shape: 'rectangle',
      offset: { wx: x, wy: y, wz: z },
      geom: { w: width, d: depth, h },
      style: {
        palette: { top, left, right },
        stroke: { color: '#37506A', width: 1 },
        effects: { cornerRadius: 0, faceSplit: false },
      },
    })
  }
  box('base', 0, 0, -8, w, d, 8, steel)
  for (let i = 0; i < 4; i++)
    box('post' + i, (i % 2) * (w - 8), i < 2 ? 0 : d - 8, 0, 8, 8, r.height * unit, steel)
  box('roof', 0, 0, r.height * unit, w, d, 5, steel)
  for (const item of [...r.devices].sort(
    (a, b) => a.u - b.u || Number(a.face === view) - Number(b.face === view),
  )) {
    const stub = item.depth === 'half'
    const far = stub && view !== item.face
    box(
      item.part,
      10,
      stub && !far ? d / 2 : 0,
      (item.u - 1) * unit,
      w - 20,
      stub ? d / 2 : d,
      item.h * unit - 2,
      [item.colour, far ? '#8295AB' : '#1B334B', far ? '#A2B4C4' : '#375E80'],
    )
  }
  return {
    version: 1,
    format: 'json',
    source: pretty({
      canvas: { background: '#F4F7FB', padding: 20, aspectRatio: -1 },
      nodes: { scene: { shape: 'composite', parts, connectors: [] } },
    }),
    layout_state: { version: 1, positions: {} },
  }
}
