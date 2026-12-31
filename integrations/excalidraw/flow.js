// Clock for SVG overlays. An unavailable parent never causes its children to fire early.
export function schedule(config, paths) {
  if (config?.version !== 1 || !Array.isArray(config.flows) || config.flows.length > 256)
    throw Error('Expected a v1 replay with up to 256 flows.')
  const flows = new Map()
  for (const f of config.flows) {
    if (typeof f?.id !== 'string' || !f.id || flows.has(f.id))
      throw Error('Provide one flow per unique arrow ID.')
    if (f.after !== undefined && typeof f.after !== 'string') throw Error('Use an arrow ID for after.')
    const { durationMs = 1200, color = '#116AAB', direction = 'forward' } = f
    if (
      !Number.isInteger(durationMs) ||
      durationMs < 250 ||
      durationMs > 30000 ||
      !/^#[0-9a-f]{6}$/i.test(color) ||
      !['forward', 'reverse', 'both'].includes(direction)
    )
      throw Error('Invalid duration, color or direction for ' + f.id)
    flows.set(f.id, { id: f.id, after: f.after, durationMs, color, direction })
  }
  const pending = new Set()
  function resolve(f) {
    if (f.status) return
    if (pending.has(f)) throw Error('Circular replay dependency at ' + f.id)
    pending.add(f)
    const parent = flows.get(f.after)
    if (parent) resolve(parent)
    pending.delete(f)
    if (f.after !== undefined && parent?.status !== 'ready') {
      f.status = 'static'
      f.reason = 'Unavailable trigger'
      return
    }
    const path = paths.get(f.id)
    if (!path?.d) {
      f.status = 'static'
      f.reason = path?.reason || 'Arrow not found'
      return
    }
    f.startMs = parent?.endMs ?? 0
    f.endMs = f.startMs + f.durationMs
    f.status = 'ready'
  }
  for (const f of flows.values()) resolve(f)
  const events = [...flows.values()]
  const period = Math.max(0, ...events.map((f) => f.endMs || 0)) + 1000
  if (period > 300000) throw Error('Use a replay shorter than five minutes.')
  return { events, period }
}

const svgNS = 'http://www.w3.org/2000/svg'
function element(tag, attrs) {
  const el = document.createElementNS(svgNS, tag)
  for (const [key, value] of Object.entries(attrs)) el.setAttribute(key, String(value))
  return el
}

export function overlay(svg, paths, timeline) {
  const layer = element('g', {
    'data-isotopo-replay': '1',
    'pointer-events': 'none',
    'aria-hidden': true,
  })
  const style = element('style', {})
  style.textContent = '@media (prefers-reduced-motion: reduce){[data-isotopo-replay]{display:none}}'
  layer.append(style)
  const { period, events } = timeline
  const clock = { dur: period + 'ms', repeatCount: 'indefinite' }
  function tween(group, attr, values, times) {
    group.append(
      element('animate', {
        ...clock,
        attributeName: attr,
        values: values.join(';'),
        keyTimes: times.map((t) => t / period).join(';'),
      }),
    )
  }
  for (const e of events) {
    if (e.status !== 'ready') continue
    const path = paths.get(e.id)
    const { startMs: a, endMs: b, color } = e
    for (const reverse of e.direction === 'both' ? [false, true] : [e.direction === 'reverse']) {
      const wrap = element('g', { transform: path.transform, opacity: 0, 'data-flow': e.id })
      if (path.mask) wrap.setAttribute('mask', path.mask)
      const packet = element('g', {})
      const [s, t] = reverse ? [1, 0] : [0, 1]
      packet.append(
        element('animateMotion', {
          ...clock,
          path: path.d,
          calcMode: 'linear',
          keyPoints: [...(a ? [s] : []), s, t, t].join(';'),
          keyTimes: [...(a ? [0] : []), a / period, b / period, 1].join(';'),
        }),
      )
      packet.append(
        element('circle', { r: 11, fill: color, opacity: 0.16 }),
        element('circle', { r: 5.5, fill: color, stroke: '#ffffff', 'stroke-width': 1.6 }),
      )
      wrap.append(packet)
      tween(
        wrap,
        'opacity',
        [0, ...(a ? [0] : []), 1, 1, 0, 0],
        [0, ...(a ? [a] : []), a + 40, b - 40, b, period],
      )
      layer.append(wrap)
      const target = reverse ? path.start : path.end
      if (!target) continue
      const pulse = element('g', { opacity: 0, 'data-arrival': target.id })
      const outline = target.outline.cloneNode(true)
      outline.removeAttribute('id')
      for (const stroke of outline.querySelectorAll('path')) {
        stroke.removeAttribute('id')
        stroke.setAttribute('stroke', color)
        stroke.setAttribute('fill', 'none')
        stroke.setAttribute('stroke-width', '4')
      }
      pulse.append(outline)
      tween(pulse, 'opacity', [0, 0, 0.97, 0, 0], [0, b, b + 80, b + 580, period])
      layer.append(pulse)
    }
  }
  if (layer.childElementCount > 1) svg.append(layer)
}
