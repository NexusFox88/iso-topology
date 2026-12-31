export function routes(result, mapping) {
  const paths = [...result.svg.matchAll(/<path [^>]*data-connector="(\d+)"[^>]*>/g)]
  const used = new Set()
  return Object.entries(mapping).map(([id, [a, b]]) => {
    const edges = result.connections.filter((e) => e.from === a && e.to === b)
    const matching = paths.filter(([, i]) => Number(i) === edges[0]?.index)
    const d = matching[0]?.[0].match(/ d="([^"]+)"/)?.[1]
    if (
      edges.length !== 1 ||
      matching.length !== 1 ||
      !d ||
      !/^[MmLlCcSsQqTtAaVvHhZzEe0-9., +\-]+$/.test(d) ||
      used.has(d)
    )
      throw Error('Choose one distinct, unbroken connector for ' + id)
    used.add(d)
    return { id, from: result.labels?.[a] || a, to: result.labels?.[b] || b, d }
  })
}
export function observePower(lines, frames, now, { age = 60000, since = 0, deadband = 0 } = {}) {
  const latest = new Map()
  for (const frame of frames ?? []) {
    const fields = ['edge', 'time', 'power', 'unit'].map((name) =>
      frame.fields.filter((f) => f.name === name),
    )
    if (fields.some((fs) => fs.length !== 1)) continue
    const [ids, times, powers, units] = fields.map((fs) => fs[0].values)
    for (let i = 0; i < ids.length; i++) {
      const id = ids[i],
        stamp = times[i],
        old = latest.get(id)
      if (!Number.isSafeInteger(stamp) || stamp < since || stamp > now || old?.stamp > stamp) continue
      const factor = units[i] === 'W' ? 1 : units[i] === 'kW' ? 1000 : 0
      let watts =
        factor && Number.isFinite(powers[i]) && Number.isFinite(powers[i] * factor)
          ? powers[i] * factor
          : null
      if (old?.stamp === stamp && old.watts !== watts) watts = null
      latest.set(id, { stamp, watts })
    }
  }
  return lines.map((line) => {
    const sample = latest.get(line.id)
    const watts = !sample || now - sample.stamp >= age ? null : sample.watts
    const direction = watts === null || Math.abs(watts) <= deadband ? 0 : Math.sign(watts)
    const [a, b] = direction < 0 ? [line.to, line.from] : [line.from, line.to]
    const label = a + (direction ? ' → ' : ' · ') + b
    return {
      ...line,
      watts,
      direction,
      label,
      value: watts === null ? 'Unknown' : Number(Math.abs(watts).toFixed(2)) + ' W',
    }
  })
}
export const motion = `@keyframes iso-power-stream{from{stroke-dashoffset:0}to{stroke-dashoffset:-36}}
@media (prefers-reduced-motion:no-preference){.iso-power-moving{animation:iso-power-stream 1s linear infinite}.iso-power-moving.back{animation-direction:reverse}}`
export function rail(row) {
  return {
    d: row.d,
    fill: 'none',
    stroke: row.direction < 0 ? '#6a39bb' : '#007467',
    'stroke-width': 7,
    'stroke-linecap': 'round',
    'stroke-dasharray': '9 27',
    class: 'iso-power-moving' + (row.direction < 0 ? ' back' : ''),
  }
}
