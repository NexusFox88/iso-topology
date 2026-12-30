// A unique cable label shared across both versions can identify a changed
// endpoint. Parallel, ambiguous or unlabelled edges remain separate changes.
export function reviewSummary(before, after, changes) {
  const left = before.connections ?? [],
    right = after.connections ?? []
  const name = (d, id) => d.labels?.[id] || id
  const same = (a, b) => a.fromRef === b.fromRef && a.toRef === b.toRef
  const cable = (label) => label?.match(/^(C\d+) · [A-Z]\d+$/)?.[1] || label
  const remaining = right.slice()
  let unchanged = 0
  for (const edge of left) {
    const i = remaining.findIndex((b) => same(edge, b))
    if (i >= 0) {
      remaining.splice(i, 1)
      unchanged++
    }
  }
  const message = []
  for (const a of left) {
    if (!a.label || left.filter((e) => cable(e.label) === cable(a.label)).length !== 1) continue
    const matches = right.filter((e) => cable(e.label) === cable(a.label))
    if (matches.length !== 1 || same(a, matches[0])) continue
    const b = matches[0]
    // A named cable may also move to a different port at the retained end.
    // Only collapse two actual wiring changes with one stable device.
    if (left.length !== unchanged + 1 || right.length !== unchanged + 1) continue
    const changed =
      a.from === b.from && a.to !== b.to
        ? 'to'
        : a.to === b.to && a.from !== b.from
          ? 'from'
          : a.fromRef === b.fromRef
            ? 'to'
            : a.toRef === b.toRef
              ? 'from'
              : null
    if (!changed) continue
    const format = (doc, edge) =>
      name(doc, edge[changed]) +
      (a[changed] === b[changed] ? edge[changed + 'Ref'].slice(edge[changed].length) : '')
    message.push(cable(a.label) + ' moved from ' + format(before, a) + ' to ' + format(after, b))
  }
  const first = changes[0]
  const headline = !first
    ? 'No node, label or connection changes'
    : changes.length === 1
      ? first.title === 'Renamed node'
        ? 'Renamed ' + first.detail
        : first.title
      : changes.length + ' changes to review'
  if (message.length === 1 && changes.length === 2 && changes.every((c) => c.kind === 'structure'))
    return { headline: message[0], wiring: '1 connection changed · ' + unchanged + ' unchanged' }
  const count = unchanged + (unchanged === 1 ? ' connection' : ' connections')
  const wiring =
    unchanged === left.length && unchanged === right.length
      ? unchanged
        ? count + ' unchanged'
        : 'No connections in either version'
      : count +
        ' unchanged · ' +
        (left.length - unchanged) +
        ' removed · ' +
        (right.length - unchanged) +
        ' added'
  return { headline, wiring }
}
