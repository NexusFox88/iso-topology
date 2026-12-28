// Build the installer inventory only when explicitly requested. A partial
// termination list is useful for exploration, but unsafe for an outage drill.
const kinds = new Map([
  ['access-switch', 'switch'], ['switch', 'switch'], ['router', 'router'],
  ['server', 'server'], ['storage', 'storage'], ['appliance', 'appliance'],
])
function number(value, key) {
  if (typeof value === 'string' && /^\d+(\.0+)?$/.test(value)) value = Number(value)
  if (!Number.isSafeInteger(value) || value <= 0) throw Error('Missing or unsupported ' + key)
  return value
}
export function rackSource(snapshot, selected, root) {
  if (selected.warnings.length) throw Error('Resolve inventory warnings before exporting racks. ' + selected.warnings[0])
  const racks = new Map(), ports = new Map()
  const devices = selected.devices.map((d) => {
    const row = snapshot.devices.find((r) => r.id === d.id)
    const rack = snapshot.racks.find((r) => r.id === d.rack?.id)
    const kind = kinds.get(d.role)
    if (!kind || !rack || rack.desc_units !== false || (row.face?.value ?? row.face) !== 'front')
      throw Error(d.key + ': supply a supported role, front face and a bottom-up rack.')
    const id = 'r' + rack.id
    racks.set(id, { id, name: rack.name, units: number(rack.u_height, id + ' height') })
    return { id: d.key, name: d.label, rack: id, kind,
      u: number(row.position, d.key + ' position'),
      height: number(row.device_type?.u_height, d.key + ' device_type.u_height'),
      ports: d.interfaces.map((p) => {
        ports.set(p.id, d.key + ':' + p.name)
        return p.name
      }),
    }
  })
  const cables = selected.physical.map((link) => {
    const row = snapshot.cables.find((r) => r.id === link.id)
    const medium = row.type?.value ?? row.type
    if (typeof medium !== 'string' || !medium.trim()) throw Error('Supply cable type for ' + link.key)
    const [a, b] = link.interfaces.map((i) => ports.get(i))
    return { id: link.label, a, b, medium }
  })
  return JSON.stringify({ version: 1, root, racks: [...racks.values()], devices, cables }, null, 2) + '\n'
}
