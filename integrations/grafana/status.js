// Grafana DataFrames. Only explicit device IDs are meaningful across renders.
export function observe(ids, frames, now, age = 60000) {
  const samples = new Map()
  const allowed = new Set(ids)
  for (const frame of frames ?? []) {
    const field = (name) => frame.fields.filter((f) => f.name === name)
    const fields = ['node', 'status', 'time'].map(field)
    if (!fields.every((values) => values.length === 1)) continue
    const [nodes, states, times] = fields.map(([x]) => x.values)
    for (let i = 0; i < nodes.length; i++) {
      const id = nodes[i],
        stamp = times[i],
        status = states[i]
      if (!allowed.has(id) || !Number.isSafeInteger(stamp) || stamp < 0 || stamp > now) continue
      const old = samples.get(id)
      if (old?.stamp > stamp) continue
      const conflict = old?.stamp === stamp && old.status !== status
      samples.set(id, { stamp, status: conflict ? null : status })
    }
  }
  return ids.map((id) => {
    const { stamp, status } = samples.get(id) ?? {}
    const stale = stamp !== undefined && now - stamp >= age
    const state = stale ? 'unknown' : status === 1 ? 'alarm' : status === 0 ? 'ok' : 'unknown'
    return { id, stamp, state, stale }
  })
}
