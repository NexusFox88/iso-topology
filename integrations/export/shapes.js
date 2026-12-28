// All geometry comes from the engine's flat projection, in SVG coordinates.
import { createHash } from 'node:crypto'
const stable = (s) => createHash('sha256').update(s).digest('hex').slice(0, 20)
const xml = (s) =>
  String(s)
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
const attrs = (s) =>
  Object.fromEntries([...s.matchAll(/([\w-]+)="([^"]*)"/g)].map(([, k, v]) => [k, v]))
const color = (s, fallback) => (/^#[a-f0-9]{6}$/i.test(s) ? s : fallback)

// Both editors measure text with host fonts. Allow for wider glyphs than
// the embedded SVG face, while preserving the source's size hierarchy.
function lettering(tag, fallback, limit = Infinity) {
  const authored = Number(tag['font-size'])
  const size = Number.isFinite(authored) && authored > 0 ? authored : fallback
  return {
    fontSize: Math.max(1, Math.floor(Math.min(size, limit))),
    bold: Number(tag['font-weight']) >= 600,
  }
}

function lineWidth(lines, latinWidth) {
  return lines.reduce((max, line) => {
    let width = 0
    for (const char of line) width += char.codePointAt(0) > 255 ? 1 : latinWidth
    return Math.max(max, width)
  }, 1)
}

export function extract(view) {
  const svg = view.svg
  const shapes = new Map(),
    links = [],
    warnings = []
  const parents = new Map(view.model.map((n) => [n.id, n.parentId]))
  function groups(n) {
    const keys = n.container ? [n.id] : []
    for (let id = n.parentId; id; id = parents.get(id)) {
      if (keys.includes(id)) throw Error('Cyclic group ' + id)
      keys.push(id)
    }
    return keys.map((id) => 'g' + stable(id))
  }
  const paint = new Map()
  for (const [, id, part] of svg.matchAll(/<g data-part-id="([^"]+)">([\s\S]*?)<\/g>/g))
    paint.set(id, part)
  for (const n of view.model) {
    const group = paint.get(xml(n.id)) ?? ''
    const rect = attrs(group.match(/<rect [^>]+>/)?.[0] ?? '')
    const tag = attrs(group.match(/<text [^>]+>/)?.[0] ?? '')
    const root = attrs(svg.slice(0, svg.indexOf('>')))
    const shape = {
      groups: groups(n),
      key: 'n' + stable(n.id),
      id: n.id,
      label: view.labels?.[n.id] || n.id,
      x: Number(rect.x ?? n.x + Number(root['data-scene-tx'] ?? 0)),
      y: Number(rect.y ?? n.y + Number(root['data-scene-ty'] ?? 0)),
      w: Number(rect.width ?? n.w),
      h: Number(rect.height ?? n.d),
      fill: color(rect.fill, '#bddcec'),
      ink: color(tag.fill, '#152B42'),
      stroke: color(rect.stroke, '#28405B'),
    }
    const lines = shape.label.split('\n')
    const units = lineWidth(lines, 0.6)
    shape.text = lettering(tag, 24, Math.min((0.9 * shape.w) / units, (0.75 * shape.h) / lines.length))
    if (!rect.width) warnings.push('Bounding box substitution for ' + n.id)
    shapes.set(n.id, shape)
  }
  const paths = new Map(
    [...svg.matchAll(/<path [^>]*data-connector="(\d+)"[^>]*>/g)].map(([s, i]) => [
      Number(i),
      attrs(s),
    ]),
  )
  const labels = new Map()
  for (const [, index, box, text] of svg.matchAll(
    /<g data-connector-label="(\d+)"[^>]*>(<rect [^>]*>)(<text [^>]*>)/g,
  )) {
    const tag = attrs(text)
    const background = color(attrs(box).fill, null)
    labels.set(Number(index), {
      ...lettering(tag, 22),
      background: background ?? '#ffffff',
      ink: background ? color(tag.fill, '#152B42') : '#152B42',
    })
  }
  const counts = new Map()
  for (const e of view.connections ?? []) {
    const from = shapes.get(e.from),
      to = shapes.get(e.to)
    if (!from || !to) {
      warnings.push('Unmapped connection ' + e.index)
      continue
    }
    const path = paths.get(e.index)
    const points = Array.from(
      (path?.d ?? '').matchAll(/[ML]\s*(-?[\d.]+)[ ,]+(-?[\d.]+)/g),
      ([, x, y]) => [+x, +y],
    )
    if (points.length < 2 || /[a-zA-KN-Z]/.test(path?.d ?? '')) {
      points.length = 0
      warnings.push('Straight line substituted for ' + e.index)
      for (const n of [from, to]) points.push([n.x + n.w / 2, n.y + n.h / 2])
    }
    const pair = JSON.stringify([e.fromRef, e.toRef])
    const index = counts.get(pair) ?? 0
    counts.set(pair, index + 1)
    links.push({
      key: 'e' + stable(pair + ':' + index),
      from,
      to,
      points,
      label: e.label ?? '',
      text: labels.get(e.index),
      arrow: !!path?.['marker-end'],
      stroke: color(path?.stroke, '#294864'),
      dashed: !!path?.['stroke-dasharray'],
    })
  }
  return { nodes: [...shapes.values()], links, warnings }
}

export function drawio({ nodes, links }, sourceHash) {
  const cells = nodes.map(
    (n) =>
      `<mxCell id="${n.key}" value="${xml(n.label)}" style="rounded=0;html=0;whiteSpace=wrap;fillColor=${n.fill};strokeColor=${n.stroke};fontColor=${n.ink};fontSize=${n.text.fontSize};fontStyle=${Number(n.text.bold)};" vertex="1" parent="1"><mxGeometry x="${n.x}" y="${n.y}" width="${n.w}" height="${n.h}" as="geometry"/></mxCell>`,
  )
  for (const e of links) {
    const corners = e.points
      .slice(1, -1)
      .map(([x, y]) => `<mxPoint x="${x}" y="${y}"/>`)
      .join('')
    cells.push(
      `<mxCell id="${e.key}" parent="1" value="${xml(e.label)}" edge="1" source="${e.from.key}" target="${e.to.key}" style="html=0;edgeStyle=orthogonalEdgeStyle;strokeWidth=4;strokeColor=${e.stroke};dashed=${Number(e.dashed)};fontSize=${e.text?.fontSize ?? 22};fontStyle=${Number(!!e.text?.bold)};fontColor=${e.text?.ink ?? '#152B42'};labelBackgroundColor=${e.text?.background ?? '#ffffff'};endArrow=${e.arrow ? 'block' : 'none'};"><mxGeometry relative="1" as="geometry"><Array as="points">${corners}</Array></mxGeometry></mxCell>`,
    )
  }
  // draw.io drops custom graph model attributes on save. The root cell's
  // data survives and does not add a visible object to the canvas.
  return `<mxfile compressed="false"><diagram name="Wiring plan" id="top"><mxGraphModel page="0" isoSource="project.isotopo.json" isoSha256="${sourceHash}"><root><object id="0" label="" isoSource="project.isotopo.json" isoSha256="${sourceHash}"><mxCell/></object><mxCell id="1" parent="0"/>${cells.join('')}</root></mxGraphModel></diagram></mxfile>`
}
// Excalidraw masks an arrow behind its text with the white page color.
// A light caption from a dark badge would disappear on that surface.
function arrowInk(edge) {
  for (const hex of [edge.text?.ink, edge.text?.background, edge.stroke]) {
    if (!hex) continue
    const [r, g, b] = hex.slice(1).match(/../g).map((pair) => {
      const x = parseInt(pair, 16) / 255
      return x <= 0.04045 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4
    })
    if (0.2126 * r + 0.7152 * g + 0.0722 * b <= 1.05 / 4.5 - 0.05) return hex
  }
  return '#152B42'
}

export function excalidraw({ nodes, links }, sourceHash) {
  const elements = []
  function base(type, id, x, y, width, height, strokeColor, extra = {}) {
    const seed = parseInt(stable(id).slice(0, 7), 16)
    return {
      id,
      type,
      x,
      y,
      width,
      height,
      angle: 0,
      strokeColor,
      backgroundColor: 'transparent',
      strokeStyle: 'solid',
      strokeWidth: 2,
      fillStyle: 'solid',
      roughness: 0,
      opacity: 100,
      groupIds: [],
      frameId: null,
      roundness: null,
      seed,
      version: 1,
      versionNonce: seed,
      isDeleted: false,
      boundElements: [],
      updated: 1,
      link: null,
      locked: false,
      customData: { source: 'project.isotopo.json', sha256: sourceHash },
      ...extra,
    }
  }
  function label(obj, value, ink, size) {
    const lines = value.split('\n')
    const width = lineWidth(lines, 0.6) * size
    const height = size * 1.25 * lines.length
    elements.push(
      base(
        'text',
        obj.id + 't',
        obj.x + (obj.width - width) / 2,
        obj.y + (obj.height - height) / 2,
        width,
        height,
        ink,
        {
          groupIds: obj.groupIds,
          text: value,
          originalText: value,
          fontSize: size,
          fontFamily: 2,
          lineHeight: 1.25,
          textAlign: 'center',
          verticalAlign: 'middle',
          containerId: obj.id,
          autoResize: true,
        },
      ),
    )
    obj.boundElements.push({ type: 'text', id: obj.id + 't' })
  }
  const boxes = new Map()
  for (const n of nodes) {
    const box = base('rectangle', n.key, n.x, n.y, n.w, n.h, n.stroke, {
      groupIds: n.groups,
      backgroundColor: n.fill,
    })
    boxes.set(n.key, box)
    elements.push(box)
    label(box, n.label, n.ink, n.text.fontSize)
  }
  for (const e of links) {
    const [x, y] = e.points[0]
    const extent = (axis) =>
      Math.max(...e.points.map((p) => p[axis])) - Math.min(...e.points.map((p) => p[axis]))
    const bind = (n) => ({ elementId: n.key, focus: 0, gap: 1 })
    const link = base('arrow', e.key, x, y, extent(0), extent(1), e.stroke, {
      groupIds: e.from.groups.filter((id) => e.to.groups.includes(id)),
      strokeStyle: e.dashed ? 'dashed' : 'solid',
      points: e.points.map(([px, py]) => [px - x, py - y]),
      startBinding: bind(e.from),
      endBinding: bind(e.to),
      startArrowhead: null,
      endArrowhead: e.arrow ? 'arrow' : null,
      elbowed: false,
      lastCommittedPoint: null,
    })
    elements.push(link)
    for (const n of [e.from, e.to])
      boxes.get(n.key).boundElements.push({ type: 'arrow', id: e.key })
    if (e.label) label(link, e.label, arrowInk(e), e.text?.fontSize ?? 21)
  }
  return {
    type: 'excalidraw',
    version: 2,
    source: 'https://iso-topology.beauty',
    elements,
    appState: { viewBackgroundColor: '#ffffff' },
    files: {},
  }
}
