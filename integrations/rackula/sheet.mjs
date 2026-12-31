import { esc } from '../plates/html.mjs'
const short = (v, n) => ([...v].length > n ? [...v].slice(0, n - 1).join('') + '…' : v)

// Derive callout points from the actual painted chassis, in SVG coordinates.
export function annotate(svg, rack, view) {
  const capture = svg.match(/viewBox="([-.\d ]+)"/)
  if (!capture) throw Error('Missing view box.')
  const [x, y, w, h] = capture[1].split(' ').map(Number)
  const left = x - 232,
    top = y - 48,
    width = w + 232,
    height = h + 76
  let extras = `<g font-family="system-ui, sans-serif" fill="#152B44"><text x="${left + 18}" y="${top + 33}" font-size="19" font-weight="650">${esc(short(rack.name, 20))} · ${view === 'front' ? 'Front' : 'Rear'}</text>
 <text x="${left + 18}" y="${top + height - 16}" font-size="13">${rack.height}U · ${rack.descending ? 'top down' : 'bottom up'} · Depth shown by class</text>`
  for (const device of rack.devices) {
    if (device.depth === 'half' && device.face !== view) continue
    const match = svg.match(
      new RegExp(
        'data-part-id="' +
          device.part +
          '" transform="translate\\(([-.0-9]+) ([-.0-9]+)\\)"[^>]*><g[^>]*><polygon data-face="left" points="([^"]+)"',
      ),
    )
    if (!match) throw Error('Cannot locate the near face. Use iso-topology 0.32.0.')
    const [, tx, ty, points] = match
    const [bl, tl, tr] = points.split(' ').map((p) => p.split(',').map(Number))
    const px = Number(tx) + tl[0],
      py = Number(ty) + tl[1]
    const mid = py + (bl[1] - tl[1]) / 2,
      span = tr[0] - tl[0]
    const edge = view === device.face || device.face === 'both' ? '#80E5D0' : '#B6C9D9'
    extras += `<g data-item="${device.part}"><title>${esc(device.name)} · ${device.range} · ${device.depth}</title>
      <g transform="matrix(1 0.57735 0 1 ${px} ${py})">
      <path d="M4 4h${span - 8}" stroke="${device.colour}" stroke-width="4"/>
      <rect x="7" y="13" width="${span - 14}" height="9" fill="#0E2035" rx="2"/>
      <path d="M10 17h${span - 36}" stroke="#4B657E" stroke-width="5" stroke-dasharray="2 3"/>
      <circle cx="${span - 14}" cy="17" r="2.7" fill="${edge}"/></g>
      <path d="M${x - 13} ${mid}H${px}" stroke="#526A7E" fill="none"/><circle cx="${px}" cy="${mid}" r="3.1" fill="#0B7175"/>
      <text x="${left + 18}" y="${mid + 5}" font-size="14" font-weight="600">${device.range}</text>
      <text x="${left + 87}" y="${mid + 5}" font-size="14">${esc(short(device.name, 14))}</text></g>`
  }
  return svg
    .replace(
      /viewBox="[^"]+" width="\d+" height="\d+"/,
      `viewBox="${left} ${top} ${width} ${height}" width="${width}" height="${height}"`,
    )
    .replace(
      /(<svg[^>]*>)/,
      `$1<rect x="${left}" y="${top}" width="${width}" height="${height}" fill="#F4F7FB"/>`,
    )
    .replace('</svg>', extras + '</g></svg>')
}
