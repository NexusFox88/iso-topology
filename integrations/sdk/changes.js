// Match exact endpoint pairs before comparing labels. A multiset keeps
// parallel wires distinct. Never infer a cable identity from list position.
export function compareViews(before, after, previous = {}, proposed = {}) {
  const changes = []
  const name = (r, id) => r.labels?.[id] || id
  const nodes = (r) => new Map(r.model.map((n) => [n.id, n]))
  const left = nodes(before),
    right = nodes(after)
  for (const id of new Set([...before.nodes, ...after.nodes])) {
    const a = left.get(id),
      b = right.get(id)
    const old = name(before, id),
      next = name(after, id)
    if (!a || !b) {
      if (a || b)
        changes.push({
          kind: 'structure',
          title: a ? 'Removed node' : 'Added node',
          detail: a ? old : next,
          from: a ? id : '',
          to: b ? id : '',
        })
      continue
    }
    if (old !== next)
      changes.push({
        kind: 'labels',
        title: 'Renamed node',
        detail: old + ' → ' + next,
        from: id,
        to: id,
      })
    const prior = Object.hasOwn(previous, id) ? previous[id] : null
    const now = Object.hasOwn(proposed, id) ? proposed[id] : null
    const point = (node) => [node.x, node.y, node.z ?? 0]
    const size = (node) => [node.w, node.d, node.h ?? 0]
    for (const [attr, title] of [
      [point, 'Moved'],
      [size, 'Resized'],
    ]) {
      const x = attr(a),
        y = attr(b)
      if (prior && now && attr(prior).some((v, i) => v !== attr(now)[i])) {
        changes.push({
          kind: 'layout',
          title: 'Saved ' + (attr === size ? 'size' : 'position') + ' · ' + next,
          detail: attr(prior).join(', ') + ' → ' + attr(now).join(', '),
          from: id,
          to: id,
        })
        continue
      }
      if (x.some((v, i) => v !== y[i]))
        changes.push({
          kind: 'layout',
          title: title + ' · ' + next,
          detail: x.join(', ') + ' → ' + y.join(', '),
          from: id,
          to: id,
        })
    }
  }
  const key = (e) => JSON.stringify([e.fromRef, e.toRef])
  const buckets = new Map()
  for (const edge of after.connections ?? []) {
    if (!buckets.has(key(edge))) buckets.set(key(edge), [])
    buckets.get(key(edge)).push(edge)
  }
  const removed = []
  for (const edge of before.connections ?? []) {
    const group = buckets.get(key(edge))
    const ix = group?.findIndex((e) => e.label === edge.label) ?? -1
    if (ix >= 0) group.splice(ix, 1)
    else removed.push(edge)
  }
  const added = [...buckets.values()].flat()
  const describe = (r, e) =>
    name(r, e.from) + ' → ' + name(r, e.to) + (e.label ? ' · ' + e.label : '')
  const link = (e) => e.fromRef + ' → ' + e.toRef
  for (const old of removed) {
    const i = added.findIndex((e) => key(e) === key(old))
    if (i !== -1) {
      const [next] = added.splice(i, 1)
      changes.push({
        kind: 'labels',
        title: 'Cable label · ' + link(next),
        detail: (old.label || 'Unlabelled') + ' → ' + (next.label || 'Unlabelled'),
        from: old.to,
        to: next.to,
      })
      continue
    }
    changes.push({
      kind: 'structure',
      title: 'Removed · ' + describe(before, old),
      detail: link(old),
      from: old.from,
      to: '',
    })
  }
  for (const e of added)
    changes.push({
      kind: 'structure',
      title: 'Added · ' + describe(after, e),
      detail: link(e),
      from: '',
      to: e.from,
    })
  return changes
}

const dataURL = (svg) => {
  const bytes = new TextEncoder().encode(svg)
  let value = ''
  for (let i = 0; i < bytes.length; i += 8192)
    value += String.fromCharCode(...bytes.subarray(i, i + 8192))
  return 'data:image/svg+xml;base64,' + btoa(value)
}

// Embed only inert images. Labels are fixed and no host text or SVG markup
// is interpolated into the outer document.
export function exportViews(before, after, animated = false) {
  const w = animated ? 1200 : 1920
  const h = animated ? 800 : 720
  const pane = animated ? w : w / 2
  const image = (svg, x, label, cls) =>
    '<g class="' +
    cls +
    '"><rect x="' +
    x +
    '" width="' +
    pane +
    '" height="' +
    h +
    '" fill="#f6f7f7"/><text x="' +
    (x + 32) +
    '" y="42" font-family="system-ui,sans-serif" font-size="22" fill="#192334">' +
    label +
    '</text><image x="' +
    (x + 18) +
    '" y="65" width="' +
    (pane - 36) +
    '" height="' +
    (h - 84) +
    '" href="' +
    dataURL(svg) +
    '"/></g>'
  const style = animated
    ? '<style>@media(prefers-reduced-motion:no-preference){.next{animation:reveal 6s infinite}@keyframes reveal{0%,43%,100%{opacity:0}50%,93%{opacity:1}}}</style>'
    : ''
  return (
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ' +
    w +
    ' ' +
    h +
    '" width="' +
    w +
    '" height="' +
    h +
    '"><title>Diagram revision comparison</title>' +
    style +
    image(before.svg, 0, 'Before', 'old') +
    image(after.svg, animated ? 0 : pane, 'Proposed', 'next') +
    '</svg>'
  )
}
