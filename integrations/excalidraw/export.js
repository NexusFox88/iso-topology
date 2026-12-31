import { exportToSvg, restore } from '@excalidraw/excalidraw'
import { schedule, overlay } from './flow.js'

const ns = 'http://www.w3.org/2000/svg'
const distance = (a, b) => Math.hypot(a[0] - b[0], a[1] - b[1])
const xy = (p) => [p.x, p.y]
const round = (p) => p.map((x) => Math.round(x * 100) / 100)
const accepted = ['rectangle', 'ellipse', 'diamond', 'text', 'arrow', 'line', 'freedraw']

function validate(board) {
  if (board?.type !== 'excalidraw' || !Array.isArray(board.elements) || board.elements.length > 2048)
    throw Error('Open a .excalidraw board with up to 2048 elements.')
  const elements = board.elements.filter((e) => !e.isDeleted)
  if (!elements.length) throw Error('Empty board.')
  const ids = new Set()
  let points = 0
  for (const e of elements) {
    if (!accepted.includes(e.type))
      throw Error('Unsupported ' + e.type + '. Export a selection of shapes, strokes and text.')
    if (!/^[a-zA-Z0-9_-]{1,160}$/.test(e.id) || ids.has(e.id))
      throw Error('Missing, invalid or duplicate element ID.')
    ids.add(e.id)
    for (const key of ['x', 'y', 'width', 'height', 'angle']) {
      if (!Number.isFinite(e[key]) || Math.abs(e[key]) > 1e6) throw Error('Invalid geometry on ' + e.id)
    }
    for (const key of ['backgroundColor', 'strokeColor']) {
      if (!/^(?:#[\da-f]{3,8}|[a-z]{1,26}|rgba?\([0-9., %]+\))$/i.test(e[key]))
        throw Error('Invalid color on ' + e.id)
    }
    if (['arrow', 'line', 'freedraw'].includes(e.type)) {
      if (
        !Array.isArray(e.points) ||
        e.points.some(
          (p) =>
            !Array.isArray(p) ||
            p.length !== 2 ||
            p.some((n) => !Number.isFinite(n) || Math.abs(n) > 1e6),
        )
      )
        throw Error('Invalid points on ' + e.id)
      points += e.points.length
    }
  }
  if (points > 50000) throw Error('Export a smaller selection of strokes.')
  return elements
}

// Match the actual strokes in one tagged arrow, never a document-wide path index.
// RoughJS may draw the shaft twice or as a pair of strokes per segment.
function shaft(group, arrow) {
  const points = arrow.points
  if (points.length < 2 || points.length > 256 || arrow.opacity === 0)
    throw Error('Empty, hidden or oversized arrow')
  const start = points[0],
    end = points.at(-1)
  if (distance(start, end) < 24) throw Error('Arrow too short for reliable matching')
  const candidates = []
  for (const shape of group.querySelectorAll('path')) {
    const d = shape.getAttribute('d') || ''
    const strokes = []
    for (const chunk of d.split(/(?=M)/).filter((s) => s.trim())) {
      const el = document.createElementNS(ns, 'path')
      el.setAttribute('d', chunk)
      const len = el.getTotalLength()
      if (len > 0)
        strokes.push({ el, len, a: xy(el.getPointAtLength(0)), b: xy(el.getPointAtLength(len)) })
    }
    const match = (a, b) => strokes.filter((s) => distance(s.a, a) <= 9 && distance(s.b, b) <= 9)
    const full = match(start, end)
    let samples
    if (full.length) {
      const count = Math.min(2048, Math.max(12, Math.ceil(full[0].len / 3)))
      samples = Array.from({ length: count + 1 }, (_, i) => {
        const pts = full.map((s) => s.el.getPointAtLength((s.len * i) / count))
        return ['x', 'y'].map((k) => pts.reduce((sum, p) => sum + p[k], 0) / pts.length)
      })
      // Correct only the pen jitter near the two anchors.
      for (const [index, anchor, sign] of [
        [0, start, 1],
        [count, end, -1],
      ]) {
        const delta = anchor.map((v, k) => v - samples[index][k])
        for (let i = 0; i < 6; i++)
          samples[index + sign * i] = samples[index + sign * i].map((v, k) => v + delta[k] * (1 - i / 6))
      }
    } else if (!arrow.roundness && points.slice(1).every((p, i) => match(points[i], p).length)) {
      samples = points
    }
    if (samples) {
      const transform = shape.closest('g[transform]')?.getAttribute('transform')
      if (!transform || !/^translate\([-+\deE., ]+\) rotate\([-+\deE., ]+\)$/.test(transform)) continue
      candidates.push({
        transform,
        strokes: strokes.length,
        d: 'M' + samples.map((p) => round(p).join(' ')).join(' L'),
        anchorError: Math.max(distance(start, round(samples[0])), distance(end, round(samples.at(-1)))),
      })
    }
  }
  if (candidates.length !== 1)
    throw Error(candidates.length ? 'Ambiguous shaft' : 'Unverified stroke geometry')
  return candidates[0]
}

export async function exportReplay(board, config) {
  const original = validate(board)
  const appState = {
    exportBackground: true,
    exportEmbedScene: false,
    viewBackgroundColor: board.appState?.viewBackgroundColor || '#ffffff',
  }
  if (!/^#[0-9a-f]{3,8}$/i.test(appState.viewBackgroundColor)) throw Error('Invalid canvas color.')
  const { elements } = restore({ elements: structuredClone(original), appState, files: {} }, null, null)
  // Use a reserved, non-resolving marker only on a temporary copy. The SVG is
  // detached. Every anchor is unwrapped before serialization or image display.
  const tags = new Map()
  const tagged = elements.map((e) => {
    const link = 'https://isotopo.invalid/' + e.id
    tags.set(link, e)
    return { ...e, link }
  })
  const svg = await exportToSvg({
    elements: tagged,
    files: {},
    appState,
    exportPadding: 32,
    skipInliningFonts: true,
  })
  const groups = new Map(),
    ambiguous = new Set()
  for (const a of svg.querySelectorAll('a')) {
    const e = tags.get(a.getAttribute('href'))
    if (!e) throw Error('Unexpected link in SVG.')
    if (groups.has(e.id)) ambiguous.add(e.id)
    groups.set(e.id, a)
  }
  const outlines = new Map()
  for (const e of elements) {
    if (!['rectangle', 'ellipse', 'diamond'].includes(e.type) || ambiguous.has(e.id) || e.opacity === 0)
      continue
    const outline = groups.get(e.id)?.querySelector('g[transform]')
    if (outline) outlines.set(e.id, { id: e.id, outline })
  }
  const paths = new Map()
  for (const e of elements.filter((e) => e.type === 'arrow')) {
    try {
      const group = groups.get(e.id)
      if (!group || ambiguous.has(e.id)) throw Error('Missing or duplicate arrow marker')
      const path = shaft(group, e)
      if (group.querySelector('[mask]'))
        throw Error('Arrow has an inline label. Keep its text clear with a separate label.')
      path.start = outlines.get(e.startBinding?.elementId)
      path.end = outlines.get(e.endBinding?.elementId)
      paths.set(e.id, path)
    } catch (err) {
      paths.set(e.id, { reason: err.message })
    }
  }
  for (const a of svg.querySelectorAll('a')) a.replaceWith(...a.childNodes)
  const timeline = schedule(config, paths)
  const serialize = () => new XMLSerializer().serializeToString(svg)
  const still = serialize()
  overlay(svg, paths, timeline)
  const arrows = [...paths].map(([id, p]) => ({
    id,
    source: p.start?.id ?? null,
    target: p.end?.id ?? null,
    strokes: p.strokes,
    maxAnchorErrorPx: p.anchorError,
    status: p.d ? 'matched' : 'static',
    reason: p.reason,
  }))
  return { still, animated: serialize(), report: { version: 1, arrows, ...timeline } }
}
