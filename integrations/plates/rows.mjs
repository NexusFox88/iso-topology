import { join } from 'node:path'
import { json, render, pretty } from './io.mjs'

// Keep existing slots across refreshes. The index only contains stable IDs.
// Reading geometry from saved Studio projects never imports source or scripts.
const capacity = 5
function geometry(previous, part) {
  const found = previous?.scene.parts.find((n) => n.id === part.id)
  if (!found) return
  const { wx, wy, wz = 0 } = found.offset
  if (![wx, wy, wz].every((n) => Number.isFinite(n) && Math.abs(n) <= 20000))
    throw Error('Bad saved position.')
  part.offset = { wx, wy, wz }
}
function compact(value) {
  return String(value)
    .split('\n')
    .map((s) =>
      Array.from(s).length > 22
        ? Array.from(s).slice(0, 12).join('') + '…' + Array.from(s).slice(-7).join('')
        : s,
    )
    .join('\n')
}

export function drawing(rows, previous) {
  const parts = [],
    connectors = [],
    positions = {}
  for (const [slot, row] of rows) {
    const { id, status, tag } = row
    const [ink, top, left, right] = {
      added: ['#007761', '#C1EFE1', '#85D6C7', '#57BEAC'],
      removed: ['#B33735', '#FFD8CE', '#F6B6A7', '#E38D79'],
      warning: ['#8E5217', '#FFEAB4', '#FFCC74', '#DEA349'],
      active: ['#4545A2', '#E4DEFC', '#C1B6FB', '#A598EA'],
    }[status ?? 'active']
    for (const [side, value] of [
      ['a', row.from],
      ['b', row.to],
    ]) {
      const first = side === 'a'
      const part = {
        id: id + side,
        label: compact(value),
        shape: 'rectangle',
        geom: { w: 210, d: 67, h: 10 },
        offset: { wx: first ? 0 : 402, wy: slot * 110, wz: 0 },
        style: {
          palette: first ? { top: '#22344F', left: '#162B48', right: '#0E2134' } : { top, left, right },
          text: {
            family: 'sans-serif',
            size: 14,
            weight: '600',
            orient: 'iso',
            color: first ? '#FFFFFF' : '#102135',
          },
          stroke: { width: 1.2, color: first ? '#162B48' : ink },
          effects: { cornerRadius: 0, faceSplit: false },
        },
      }
      geometry(previous, part)
      parts.push(part)
      const { wx: x, wy: y, wz: z } = part.offset
      positions[part.id] = { x, y, z, ...part.geom }
    }
    connectors.push({
      from: id + 'a.port-right',
      to: id + 'b.port-left',
      arrow: 'triangle',
      routing: 'orthogonal2',
      stroke: {
        color: ink,
        width: 2,
        ...(status === 'removed' || status === 'warning' ? { dash: '7 5' } : {}),
      },
      label: tag,
      labelColor: ink,
      labelBg: '#FAFBFD',
      labelFontSize: 12,
      labelFontWeight: '600',
      labelFontFamily: 'sans-serif',
    })
  }
  return {
    version: 1,
    format: 'json',
    source: pretty({
      canvas: { background: '#FAFBFD', padding: 17, aspectRatio: -1 },
      nodes: { scene: { shape: 'composite', parts, connectors } },
    }),
    layout_state: { version: 1, positions },
  }
}
export async function sheets(groups, files, previous) {
  const old = previous ? await json(join(previous, 'layout.json')) : { version: 1, sections: {} }
  if (old.version !== 1 || !old.sections) throw Error('Expected layout index v1.')
  const sections = {},
    pages = []
  for (const { slug, rows, title, projection = 'top', hint } of groups) {
    if (!/^[a-z][a-z0-9-]{0,32}$/.test(slug) || Object.hasOwn(sections, slug))
      throw Error('Invalid section name.')
    if (rows.length > 256) throw Error('Limit the input to 256 links per section.')
    const before = Object.hasOwn(old.sections, slug) ? old.sections[slug] : {}
    const slots = {},
      taken = new Set()
    for (const row of rows) {
      if (!/^r[a-f0-9]{18}$/.test(row.id) || Object.hasOwn(slots, row.id))
        throw Error('Invalid or duplicate relation identity.')
      const n = before[row.id]
      if (n != null) {
        if (!Number.isInteger(n) || n < 0 || n > 255 || taken.has(n)) throw Error('Invalid saved slot.')
        taken.add(n)
      }
      slots[row.id] = n
    }
    let next = 0
    const bySheet = new Map()
    for (const row of rows) {
      while (taken.has(next)) next++
      const n = (slots[row.id] ??= next++)
      taken.add(n)
      const sheet = Math.floor(n / capacity)
      if (!bySheet.has(sheet)) bySheet.set(sheet, [])
      bySheet.get(sheet).push([n % capacity, row])
    }
    sections[slug] = slots
    for (const [index, items] of [...bySheet].sort(([a], [b]) => a - b)) {
      const key = slug + '-' + (index + 1)
      items.sort(([a], [b]) => a - b)
      let saved
      if (previous && items.some(([, r]) => Object.hasOwn(before, r.id))) {
        const prior = await json(join(previous, key + '.isotopo.json'))
        if (prior.version !== 1 || prior.format !== 'json')
          throw Error('Use the previous JSON project v1.')
        saved = JSON.parse(prior.source).nodes
      }
      await render(files, key, drawing(items, saved))
      pages.push({ title, hint, projection, key, rows: items.map(([, r]) => r) })
    }
  }
  files.set('layout.json', pretty({ version: 1, sections }))
  return pages
}
