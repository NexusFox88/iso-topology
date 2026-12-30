import { layoutTopology, project } from './website-layout.js'
import { tracePath } from './website-topology.js'

const esc = (x) =>
  String(x ?? '').replace(
    /[&<>"']/g,
    (c) =>
      ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[
        c
      ],
  )
const tr = (x, y) => 'translate(' + x + ' ' + y + ')'
const poly = (pts, fill, line = 'none', w = 1) =>
  '<polygon points="' +
  pts.join(' ') +
  '" fill="' +
  fill +
  '" stroke="' +
  line +
  '" stroke-width="' +
  w +
  '" stroke-linejoin="round"/>'
const circle = (x, y, r, c) =>
  '<circle cx="' + x + '" cy="' + y + '" r="' + r + '" fill="' + c + '"/>'
const slope = Math.tan(Math.PI / 6)
function plate(r, h, top, left, right, line, w = 1) {
  const a = [0, -r * slope],
    b = [r, 0],
    c = [0, r * slope],
    d = [-r, 0]
  const down = ([x, y]) => [x, y + h]
  return (
    poly([d, c, down(c), down(d)], left, line, w) +
    poly([c, b, down(b), down(c)], right, line, w) +
    poly([a, b, c, d], top, line, w)
  )
}
// Every ID used for selection is a data attribute. Pass a distinct prefix
// when embedding multiple inline projections in one document.
export function renderTopology(graph, options) {
  const { mode, brand, icons = {}, nodes = {}, selection, proof } = options
  const scope = options.prefix ?? 'topology'
  if (!/^[a-zA-Z][a-zA-Z0-9-]*$/.test(scope))
    throw Error('Expected a safe SVG prefix')
  const scene = layoutTopology(graph, mode)
  const t = brand.tokens,
    iso = mode === 'iso'
  const trace = tracePath(graph, selection, proof)
  if (options.edge != null) {
    const edge = graph.edges.find((e) => e.id === options.edge)
    if (!edge) throw Error('Unknown edge ' + options.edge)
    trace.nodes = [edge.from, edge.to]
    trace.edges = [edge.id]
  }
  const active = (id) => trace.nodes.includes(id)
  const paint = (name) => 'url(#' + scope + '-' + name + ')'
  const gradient = (id, a, b) =>
    '<linearGradient id="' +
    scope +
    '-' +
    id +
    '" x2=".8" y2="1"><stop stop-color="' +
    esc(a) +
    '"/><stop offset="1" stop-color="' +
    esc(b) +
    '"/></linearGradient>'
  const defs =
    '<defs>' +
    gradient('deck', t.face, t.paper) +
    gradient('core', t.accent, t.shade) +
    gradient('chip', t.side, t.shade) +
    '</defs>'
  const label = (
    x,
    y,
    text,
    color = t.ink,
    size = t.size,
    weight = t.weight,
    anchor = 'middle',
    mono = false,
  ) =>
    '<text x="' +
    x +
    '" y="' +
    y +
    '" text-anchor="' +
    anchor +
    '" font-family="' +
    esc(mono ? t.mono : t.font) +
    '" font-size="' +
    size +
    '" font-weight="' +
    weight +
    '" fill="' +
    esc(color) +
    '">' +
    esc(text) +
    '</text>'
  const rect = (x, y, w, h, fill, stroke = 'none', r = 0, sw = 1) =>
    '<rect x="' +
    x +
    '" y="' +
    y +
    '" width="' +
    w +
    '" height="' +
    h +
    '" fill="' +
    esc(fill) +
    '" stroke="' +
    esc(stroke) +
    '" stroke-width="' +
    sw +
    '" rx="' +
    r +
    '"/>'
  function icon(s, x, y, size, tilt = false) {
    const asset = Object.hasOwn(icons, s.id) ? icons[s.id] : null
    if (!asset) return ''
    if (
      !/^data:image\/(svg\+xml|png|webp);base64,[a-z0-9+/]+=*$/i.test(
        asset.data,
      )
    )
      throw Error('Local image required for ' + s.id)
    const matrix =
      tilt && asset.project === true ? ' matrix(.866 .5 -.866 .5 0 0)' : ''
    return (
      '<image transform="' +
      tr(x, y) +
      matrix +
      '" x="' +
      -size / 2 +
      '" y="' +
      -size / 2 +
      '" width="' +
      size +
      '" height="' +
      size +
      '" preserveAspectRatio="xMidYMid meet" href="' +
      asset.data +
      '"/>'
    )
  }
  const part = (id, body) =>
    '<g data-object="' +
    esc(id) +
    '"' +
    (active(id) ? ' data-active="true"' : '') +
    '>' +
    body +
    '</g>'
  function core(s) {
    const ct = nodes[s.id]?.tokens ?? t
    if (!iso)
      return (
        rect(-s.rx, -s.ry, s.rx * 2, s.ry * 2, ct.face, ct.accent, 9, 2) +
        (Object.hasOwn(icons, s.id)
          ? rect(-27, -65, 54, 54, ct.accent, 'none', 12)
          : '') +
        icon(s, 0, -38, 38) +
        label(0, Object.hasOwn(icons, s.id) ? 22 : 0, s.name, ct.ink, 19, 650) +
        label(0, 53, s.note, ct.signal, 15, 540, 'middle', true)
      )
    let body = ''
    for (const [y, h, fill, side, shade, line] of [
      [18, 13, ct.face, ct.side, ct.shade, ct.line],
      [6, 8, ct.accent, ct.accent, ct.signal, ct.signal],
      [-19, 18, ct.face, ct.side, ct.shade, ct.accent],
    ]) {
      body +=
        '<g transform="' +
        tr(0, y) +
        '">' +
        plate(2 * s.rx, h, fill, side, shade, line, 1.7) +
        '</g>'
    }
    for (let i = 0; i < 3; i++)
      body += circle(
        -2 * s.rx + 18 + i * 10,
        -0.5 + (18 + i * 10) * slope - 10,
        2.25,
        ct.signal,
      )
    body +=
      '<g transform="translate(0 -20)">' +
      plate(
        s.rx * 1.64,
        2,
        ct.accent === t.accent ? paint('core') : ct.accent,
        ct.accent,
        ct.accent,
        ct.accent,
      ) +
      '</g>' +
      icon(s, 0, -22, 74, true)
    return (
      body +
      label(0, -132, s.name, ct.ink, 24, 680) +
      label(0, -109, s.note, ct.signal, 16, 540, 'middle', true)
    )
  }
  function tray(s) {
    const r = s.rx * 2,
      lower = s.col > 0 && s.row > 0
    const layer = nodes[s.id]?.tokens ?? t
    const line = active(s.id) ? layer.signal : layer.line
    const title = iso
      ? label(
          0,
          lower ? r * slope + 49 : -r * slope - 22,
          s.name,
          active(s.id) ? t.signal : t.ink,
          19,
          640,
        )
      : label(-s.rx + 17, -s.ry + 33, s.name, t.ink, 17, 640, 'start')
    let body = iso
      ? plate(
          r,
          15,
          layer === t ? paint('deck') : layer.face,
          layer.side,
          layer.shade,
          line,
          1.25,
        )
      : rect(-s.rx, -s.ry, s.rx * 2, s.ry * 2, layer.face, line, 7, 1.4)
    if (iso) {
      body += plate(r - 10, 0, 'none', 'none', 'none', t.side, 1)
      for (let x = -2; x <= 2; x++)
        for (let y = -2; y <= 2; y++) {
          const [px, py] = project(x * s.pitch, y * s.pitch)
          if (
            Math.abs(x * s.pitch) < s.rx - 12 &&
            Math.abs(y * s.pitch) < s.ry - 12
          )
            body += circle(px, py, 1.35, t.line)
        }
      for (const dir of [-1, 1])
        for (let i = 0; i < 5; i++)
          body += circle(
            dir * (r - 16 - i * 7),
            (16 + i * 7) * slope + 7,
            1.7,
            i === 0 && active(s.id) ? t.signal : t.line,
          )
    }
    let yplan = -s.ry + 51
    const children = s.children.map((n, i) => {
      const nt = nodes[n.id]?.tokens ?? t
      const selected = active(n.id),
        color = selected ? nt.signal : nt.ink
      let chip = ''
      if (iso) {
        const j = i % s.cols,
          k = Math.floor(i / s.cols)
        const rowLength = Math.min(s.cols, s.children.length - k * s.cols)
        const [x, y] = project(
          (j - (rowLength - 1) / 2) * s.pitch,
          (k - (s.rows - 1) / 2) * s.pitch,
        )
        const baseColor = selected ? nt.accent : nt.side
        const cap = selected ? nt.signal : nt.line
        chip = '<g transform="' + tr(x, y - 18) + '">'
        if (s.shape === 'storage') {
          chip +=
            '<path d="M-28 -4v15a28 11 0 0 0 56 0v-15" stroke="' +
            cap +
            '" fill="' +
            baseColor +
            '"/><ellipse cy="-4" rx="28" ry="11" stroke="' +
            cap +
            '" fill="' +
            nt.shade +
            '"/>'
        } else {
          chip += plate(
            32,
            7,
            selected ? nt.shade : nt === t ? paint('chip') : nt.face,
            baseColor,
            nt.shade,
            cap,
            selected ? 2 : 1,
          )
        }
        if (selected)
          chip += poly(
            [
              [0, -29],
              [4, -25],
              [0, -21],
              [-4, -25],
            ],
            nt.signal,
          )
        chip +=
          icon(n, 0, s.shape === 'storage' ? -5 : -1, 26, true) +
          label(0, 44, n.name, color, 18, selected ? 700 : 540) +
          '</g>'
        return { y, body: part(n.id, chip) }
      }
      const h = n.operation ? 52 : 49,
        x = -s.rx + 16,
        y = yplan
      yplan += h
      if (selected)
        chip += rect(x - 6, y + 2, 2 * s.rx - 20, h - 4, t.shade, t.signal, 5)
      else chip += rect(x, y, s.rx * 2 - 32, 1, t.side)
      chip +=
        icon(n, x + 12, y + h / 2, 21) +
        label(
          x + 34,
          y + (n.operation ? 21 : 30),
          n.name,
          color,
          t.size,
          590,
          'start',
        )
      if (n.operation)
        chip += label(
          x + 34,
          y + 40,
          n.operation,
          selected ? nt.signal : nt.quiet,
          13,
          450,
          'start',
          true,
        )
      return { y, body: part(n.id, chip) }
    })
    return (
      body +
      title +
      children
        .sort((a, b) => a.y - b.y)
        .map((n) => n.body)
        .join('')
    )
  }
  function connection(e) {
    const hot = trace.edges.includes(e.id),
      c = hot ? t.signal : t.edge
    const pts = e.points,
      [x, y] = pts.at(-1),
      [u, v] = pts.at(-2)
    const angle = (Math.atan2(y - v, x - u) * 180) / Math.PI
    const mid = pts[Math.floor((pts.length - 1) / 2)],
      other = pts[Math.floor((pts.length - 1) / 2) + 1]
    const tx = (mid[0] + other[0]) / 2,
      ty = (mid[1] + other[1]) / 2
    const text = e.label ?? options.labels?.[e.id]
    let g =
      '<g data-edge="' +
      esc(e.id) +
      '" data-from="' +
      esc(e.from) +
      '" data-to="' +
      esc(e.to) +
      '"' +
      (hot ? ' data-active="true"' : '') +
      '>'
    g +=
      '<path ' +
      (e.kind === 'physical' ? '' : 'pathLength="1" ') +
      'd="M' +
      pts.join(' L') +
      '" fill="none" stroke="' +
      c +
      '" stroke-width="' +
      (t.stroke + (hot ? 1.6 : 0.5)) +
      '" stroke-linejoin="round"' +
      (e.kind === 'physical' ? ' stroke-dasharray="6 4"' : '') +
      '/>'
    g += circle(...pts[0], 4.4, c) + circle(...pts[0], 1.7, t.paper)
    g +=
      e.kind === 'call'
        ? '<path d="M0 0L-12 -5L-10 0L-12 5Z" transform="' +
          tr(x, y) +
          ' rotate(' +
          angle +
          ')" stroke="' +
          t.paper +
          '" stroke-width="0.9" paint-order="stroke" fill="' +
          c +
          '"/>'
        : circle(x, y, 4, c)
    if (text) g += label(tx, ty - 26, text, c, 15, 580, 'middle', true)
    return g + '</g>'
  }
  const body = scene.stages
    .map((s) =>
      part(
        s.id,
        '<g transform="' +
          tr(...s.center) +
          '">' +
          (s.main ? core(s) : tray(s)) +
          '</g>',
      ),
    )
    .join('')
  const vb = scene.viewBox
  const svg =
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="' +
    vb.join(' ') +
    '" role="img" aria-label="' +
    esc(options.title ?? 'Architecture') +
    '" data-projection="' +
    mode +
    '">' +
    defs +
    rect(...vb, t.paper) +
    body +
    scene.edges.map(connection).join('') +
    '</svg>'
  return { svg, layout: scene, trace }
}
