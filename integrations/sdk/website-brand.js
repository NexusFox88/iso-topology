// A resolved brand is data. Neither CSS expressions nor DOM layout are
// prerequisites for reproducing a published snapshot outside a browser.
const defaults = {
  light: {
    paper: '#ffffff',
    ink: '#13213b',
    quiet: '#465574',
    line: '#7384a1',
    edge: '#405d97',
    accent: '#2154cb',
    signal: '#0344bb',
    face: '#eff4ff',
    side: '#c7d6ef',
    shade: '#adbee1',
    focus: '#104abf',
    alert: '#924300',
  },
  dark: {
    paper: '#080b12',
    ink: '#edf2ff',
    quiet: '#abb8d1',
    line: '#687da4',
    edge: '#8dace5',
    accent: '#9988ff',
    signal: '#86e3ff',
    face: '#182236',
    side: '#111a31',
    shade: '#10172a',
    focus: '#95caff',
    alert: '#ffc899',
  },
}
const type = {
  font: 'system-ui, sans-serif',
  mono: 'ui-monospace, monospace',
  size: 16,
  weight: 540,
  gap: 12,
  stroke: 1.5,
  duration: 150,
}
const ranges = {
  size: [12, 64],
  weight: [100, 950],
  gap: [0, 64],
  stroke: [0.5, 8],
  duration: [0, 500],
}
export function resolveBrand(pack, mode, options = {}) {
  if (pack?.version !== 1 || !Object.hasOwn(defaults, mode))
    throw Error('Unsupported brand or mode')
  const values = Object.create(null),
    sources = Object.create(null)
  const base = { ...defaults[mode], ...type }
  const host = {}
  for (const [token, variable] of Object.entries(pack.host ?? {})) {
    if (!Object.hasOwn(base, token) || !/^--[a-zA-Z][\w-]*$/.test(variable))
      throw Error('Invalid host token ' + token)
    const v = options.variables?.[variable]
    if (v != null && v !== '')
      host[token] = Object.hasOwn(ranges, token) ? Number(v) : v
  }
  for (const [name, layer] of [
    ['default', base],
    ['brand', pack.base],
    [mode, pack.modes?.[mode]],
    ['host', host],
    ['scene', options.scene],
    ['node', options.node],
  ]) {
    for (const [k, v] of Object.entries(layer ?? {})) {
      if (!Object.hasOwn(base, k)) throw Error('Unknown token ' + k)
      values[k] = v
      sources[k] = name
    }
  }
  const stack = new Set()
  function get(k) {
    if (!Object.hasOwn(values, k)) throw Error('Unknown token ' + k)
    if (stack.has(k)) throw Error('Cyclic token ' + k)
    let v = values[k]
    if (typeof v === 'string' && v.startsWith('$')) {
      stack.add(k)
      v = get(v.slice(1))
      stack.delete(k)
    }
    const r = ranges[k]
    const valid = r
      ? Number.isFinite(v) && v >= r[0] && v <= r[1]
      : typeof v === 'string' &&
        (k === 'font' || k === 'mono'
          ? /^[\w -]+(?:,\s*[\w -]+)*$/.test(v) && v.trim().length
          : /^#[0-9a-f]{6}$/i.test(v))
    if (!valid) throw Error('Invalid value for token ' + k)
    return v
  }
  const tokens = Object.fromEntries(Object.keys(values).map((k) => [k, get(k)]))
  return {
    version: 1,
    mode,
    tokens,
    sources,
    fonts: { body: tokens.font.split(/, */), mono: tokens.mono.split(/, */) },
  }
}
export function brandStyle({ tokens: t }) {
  const css = Object.fromEntries(
    Object.entries(t).map(([k, v]) => [
      '--iso-' + k,
      String(v) +
        (['gap', 'size', 'stroke'].includes(k)
          ? 'px'
          : k === 'duration'
            ? 'ms'
            : ''),
    ]),
  )
  return {
    ...css,
    '--iso-web-muted': t.quiet,
    '--iso-web-line': t.line,
    '--iso-web-accent': t.signal,
    '--iso-web-mono': t.mono,
  }
}
export function hostValues(pack, element) {
  const style = element.ownerDocument.defaultView.getComputedStyle(element)
  return Object.fromEntries(
    Object.values(pack.host ?? {}).map((key) => [
      key,
      style.getPropertyValue(key).trim(),
    ]),
  )
}
