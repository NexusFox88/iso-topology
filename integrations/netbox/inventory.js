import { validate, resources } from './snapshot.js'

const id = (ref) => (typeof ref === 'number' ? ref : ref?.id)
const clean = (name) =>
  typeof name === 'string' ? name.replace(/[\u0000-\u001f\u007f]/g, ' ').trim() : ''
const ordered = (items) => [...items].sort((a, b) => a.id - b.id)
export function inventory(snapshot, { site, rack } = {}) {
  validate(snapshot)
  const by = Object.fromEntries(
    Object.keys(resources).map((key) => [
      key,
      new Map(ordered(snapshot[key]).map((item) => [item.id, item])),
    ]),
  )
  const warnings = [],
    devices = [],
    physical = [],
    logical = [],
    vlans = new Map(),
    ports = new Map()
  const included = new Map()
  if ((site !== undefined && !by.sites.has(site)) || (rack !== undefined && !by.racks.has(rack)))
    throw Error('Unknown site or rack ID.')
  const names = new Map()
  for (const d of by.devices.values()) {
    if ((site !== undefined && site !== id(d.site)) || (rack !== undefined && rack !== id(d.rack)))
      continue
    const key = 'd' + d.id,
      name = clean(d.name)
    if (!name) warnings.push(key + ' has no device name.')
    if (!by.sites.has(id(d.site))) warnings.push(key + ' has no known site.')
    const device = {
      key,
      id: d.id,
      label: name || 'Device ' + d.id,
      role: clean(d.role?.slug),
      interfaces: [],
    }
    for (const kind of ['site', 'location', 'rack']) {
      const ref = id(d[kind])
      if (ref !== undefined) {
        const record = by[kind + 's'].get(ref)
        device[kind] = { id: ref, name: clean(record?.name) }
        if (!record) warnings.push(key + ' has an unresolved ' + kind + '.')
      }
    }
    included.set(d.id, device)
    devices.push(device)
    if (name) names.set(name, (names.get(name) ?? 0) + 1)
  }
  if (!devices.length) throw Error('No devices in this scope. Keep the previous project.')
  for (const d of devices)
    if (names.get(d.label) > 1) {
      warnings.push(d.key + ' shares the name ' + d.label + '.')
      d.label += ' #' + d.id
    }
  const memberships = new Map()
  for (const i of by.interfaces.values()) {
    const device = included.get(id(i.device))
    if (!device) continue
    const port = { id: i.id, name: clean(i.name), device: device.key, addresses: [] }
    ports.set(i.id, port)
    device.interfaces.push(port)
    const add = (v, mode) => {
      const vlan = by.vlans.get(id(v))
      if (!vlan) {
        warnings.push('Interface ' + i.id + ' references an unknown VLAN.')
        return
      }
      const to = 'v' + vlan.id
      vlans.set(to, {
        key: to,
        id: vlan.id,
        label: 'VLAN ' + (vlan.vid ?? '#' + vlan.id),
        name: clean(vlan.name),
      })
      const key = device.key + '-' + to
      if (!memberships.has(key)) memberships.set(key, { key, from: device.key, to, interfaces: [] })
      memberships.get(key).interfaces.push({ id: i.id, mode })
    }
    if (i.untagged_vlan) add(i.untagged_vlan, 'untagged')
    for (const v of i.tagged_vlans ?? []) add(v, 'tagged')
    if ((i.mode?.value ?? i.mode) === 'tagged-all')
      warnings.push(
        'Interface ' + i.id + ' carries all VLANs. Only explicit memberships are shown.',
      )
  }
  for (const a of by.addresses.values())
    if (a.assigned_object_type === 'dcim.interface') {
      const port = ports.get(a.assigned_object_id)
      if (port) port.addresses.push({ id: a.id, address: clean(a.address) })
    }
  for (const c of by.cables.values()) {
    const ends = [c.a_terminations, c.b_terminations]
    const resolve = (end) =>
      end?.object_type === 'dcim.interface' ? ports.get(end.object_id ?? id(end.object)) : undefined
    if ((site || rack) && !ends.some((side) => Array.isArray(side) && side.some(resolve))) continue
    if (ends.some((side) => !Array.isArray(side) || side.length !== 1)) {
      warnings.push('Cable ' + c.id + ' has missing or multiple terminations. Omitted.')
      continue
    }
    const [a, b] = ends.map((side) => resolve(side[0]))
    if (!a || !b || a.device === b.device) {
      warnings.push(
        'Cable ' + c.id + ' has an unresolved, out-of-scope or same-device end. Omitted.',
      )
      continue
    }
    physical.push({
      key: 'c' + c.id,
      id: c.id,
      from: a.device,
      to: b.device,
      interfaces: [a.id, b.id],
      label: clean(c.label) || 'C' + c.id,
    })
  }
  logical.push(...memberships.values())
  for (const d of devices)
    if (!physical.some((link) => link.from === d.key || link.to === d.key))
      warnings.push(d.key + ' has no resolved physical cable.')
  return {
    version: snapshot.version,
    scope: { site, rack },
    devices,
    vlans: ordered(vlans.values()),
    physical,
    logical,
    warnings,
  }
}

export function changes(previous, current) {
  if (JSON.stringify(previous.scope) !== JSON.stringify(current.scope))
    throw Error('Site or rack differs from previous import.')
  const result = []
  for (const kind of ['devices', 'vlans', 'physical', 'logical']) {
    const before = new Map(previous[kind].map((d) => [d.key, d]))
    for (const next of current[kind]) {
      const old = before.get(next.key)
      if (!old) result.push({ kind, change: 'added', after: next })
      else if (JSON.stringify(old) !== JSON.stringify(next))
        result.push({ kind, change: 'changed', before: old, after: next })
      before.delete(next.key)
    }
    for (const item of before.values()) result.push({ kind, change: 'missing', before: item })
  }
  return result
}
