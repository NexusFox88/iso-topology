const escape = (value) =>
  String(value)
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
function endpoints(data, cable) {
  return cable.interfaces.map((id, i) => {
    const key = i ? cable.to : cable.from
    const device = data.devices.find((d) => d.key === key)
    const port = device?.interfaces.find((p) => p.id === id && p.device === key)
    if (!port) throw Error('Device and port disagree on cable ' + cable.id)
    return { device: device.id, interface: id, name: port.name, label: device.label }
  })
}
export function verifyMove(before, after, updates, ticket) {
  if (
    !before ||
    ticket.version !== 1 ||
    !Number.isSafeInteger(ticket.cable) ||
    !Array.isArray(ticket.before) ||
    !Array.isArray(ticket.after)
  )
    throw Error('Use --previous and a v1 cable ticket with two endpoint lists.')
  if (before.warnings.length || after.warnings.length)
    throw Error('Resolve inventory warnings before verifying a move.')
  if (
    updates.length !== 1 ||
    updates[0].kind !== 'physical' ||
    updates[0].change !== 'changed' ||
    updates[0].after.id !== ticket.cable
  )
    throw Error(
      'Expected exactly the requested physical cable to change. Check VLAN assignments and other changes.',
    )
  const pairs = []
  for (const [data, expected] of [
    [before, ticket.before],
    [after, ticket.after],
  ]) {
    const cable = data.physical.find((c) => c.id === ticket.cable)
    if (!cable || cable.label !== ticket.label || expected.length !== 2)
      throw Error('Cable or endpoint count mismatch.')
    const ends = endpoints(data, cable)
    for (const [i, p] of ends.entries()) {
      if (!p.name || ['interface', 'device', 'name'].some((k) => expected[i]?.[k] !== p[k]))
        throw Error('Unexpected endpoint on cable ' + ticket.cable + '. Inspect the two interface IDs.')
      if (data.physical.filter((e) => e.interfaces.includes(p.interface)).length !== 1)
        throw Error('Port has more than one cable.')
    }
    pairs.push(ends)
  }
  if (pairs[0].filter((p, i) => p.interface !== pairs[1][i].interface).length !== 1)
    throw Error('Move one endpoint at a time.')
  return {
    version: 1,
    cable: ticket.cable,
    label: ticket.label,
    before: pairs[0],
    after: pairs[1],
    status: 'inventory matches',
    onSite: 'unverified',
  }
}

// A cable card per row avoids overlapping port labels on parallel links.
// Copies carry the original device/interface IDs even when labels repeat.
export function cableDrawing(data) {
  let cells = '<mxCell id="0"/><mxCell id="1" parent="0"/>'
  for (const [i, c] of data.physical.entries()) {
    const ids = []
    for (const [j, p] of endpoints(data, c).entries()) {
      const id = 'c' + c.id + '-d' + p.device + '-i' + p.interface
      ids.push(id)
      const value =
        p.label + ' #' + p.device + '\n' + (p.name || 'Unnamed port') + ' (#' + p.interface + ')'
      cells += `<mxCell id="${id}" value="${escape(value).replaceAll('\n', '&#xa;')}" vertex="1" parent="1" style="html=0;whiteSpace=wrap;rounded=0;fillColor=${j ? '#dcf6ef' : '#e2ecfa'};fontColor=#132939;strokeColor=#51718a;fontSize=14"><mxGeometry x="${j ? 480 : 40}" y="${48 + 112 * i}" width="226" height="66" as="geometry"/></mxCell>`
    }
    cells += `<mxCell id="cable-${c.id}" parent="1" edge="1" source="${ids[0]}" target="${ids[1]}" value="${escape(c.label)}" style="html=0;endArrow=none;strokeColor=#216f74;strokeWidth=2;labelBackgroundColor=#ffffff;fontSize=14;fontColor=#19374b"><mxGeometry relative="1" as="geometry"/></mxCell>`
  }
  return `<mxfile><diagram id="inventory" name="Recorded endpoints"><mxGraphModel grid="0" page="0"><root>${cells}</root></mxGraphModel></diagram></mxfile>\n`
}
