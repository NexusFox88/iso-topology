import { stable } from '../plates/io.mjs'
const title = (addr) => addr.replace(/^\[root\] /, '').replace(/ \(expand\)$/, '')
const scope = (addr) => (title(addr).match(/^(?:module\.[\w-]+\.?)+/)?.[0] || 'root').replace(/\.$/, '')
export function tofu(src) {
  const nodes = new Map(),
    edges = new Map()
  const add = (s, label) => {
    const prior = nodes.get(s)
    if (prior && label && prior.declared) throw Error('Repeated DOT declaration.')
    if (!prior || label)
      nodes.set(s, { id: s, name: label || title(s), module: scope(s), declared: !!label })
  }
  let level = 0,
    closed = false
  const str = '"(?:[^"\\\\]|\\\\.)*"'
  const link = new RegExp('^(' + str + ')\\s*->\\s*(' + str + ')$')
  const node = new RegExp(
    '^(' +
      str +
      ')\\s*\\[label\\s*=\\s*(' +
      str +
      '),\\s*shape\\s*=\\s*"(box|diamond|ellipse|note)"\\]$',
  )
  for (const [i, row] of src.split('\n').entries()) {
    const line = row.trim().replace(/;$/, '')
    if (!line) continue
    try {
      if (!closed && !level && /^digraph(?: "\w+")?\s*\{$/.test(line)) {
        level = 1
        continue
      }
      if (level === 1 && /^subgraph "root"\s*\{$/.test(line)) {
        level++
        continue
      }
      if (level && /^\}$/.test(line)) {
        if (!--level) closed = true
        continue
      }
      if (!level) throw Error()
      if (/^(compound|newrank)\s*=\s*"true"$/.test(line)) continue
      let m = link.exec(line)
      if (m) {
        const from = JSON.parse(m[1]),
          to = JSON.parse(m[2])
        add(from)
        add(to)
        const id = stable(from, to)
        if (edges.has(id)) throw Error()
        edges.set(id, { from, to, kind: 'depends on' })
      } else if ((m = node.exec(line))) add(JSON.parse(m[1]), JSON.parse(m[2]))
      else throw Error()
    } catch {
      throw Error('Unsupported DOT at line ' + (i + 1) + '. Use plain tofu graph output.')
    }
  }
  if (!closed || !nodes.size) throw Error('Incomplete DOT at line ' + src.split('\n').length)
  return { nodes: [...nodes.values()], edges: [...edges.values()], warnings: [] }
}
export function plan(raw) {
  const nodes = new Map(),
    edges = new Map(),
    warnings = new Set(),
    resources = new Map(),
    outputs = new Map()
  function put(id, kind = 'declaration') {
    if (!nodes.has(id)) nodes.set(id, { id, name: id, module: scope(id), kind })
  }
  function instance(addr) {
    if (typeof addr !== 'string' || !addr || addr.length > 512) throw Error('Missing resource address.')
    if (resources.has(addr)) throw Error('Duplicate planned resource.')
    resources.set(addr, { address: addr, action: [], unknown: null, sensitive: null })
  }
  function declared(m) {
    for (const r of m?.resources ?? []) instance(r.address)
    for (const sub of m?.child_modules ?? []) declared(sub)
  }
  declared(raw.planned_values?.root_module)
  const changes = new Set()
  for (const r of raw.resource_changes || []) {
    if (changes.has(r.address)) throw Error('Duplicate resource change.')
    changes.add(r.address)
    if (!resources.has(r.address)) instance(r.address)
    const flag = (o) => o === true || !!(o && typeof o === 'object' && Object.values(o).some(flag))
    const v = resources.get(r.address)
    v.action = (r.change?.actions || []).map((a) =>
      ['create', 'delete', 'read', 'update', 'no-op', 'forget'].includes(a) ? a : 'other',
    )
    v.unknown = flag(r.change?.after_unknown)
    v.sensitive = flag(r.change?.before_sensitive) || flag(r.change?.after_sensitive)
  }
  if (!resources.size) warnings.add('Missing resource inventory.')
  const todo = []
  function inspect(m, prefix = '') {
    if (!m) {
      warnings.add('Missing module configuration: ' + (prefix || 'root'))
      return
    }
    for (const r of m.resources || []) {
      const id = prefix + r.address
      put(id)
      todo.push([
        id,
        prefix,
        [
          ...Object.values(r.expressions || {}),
          { references: r.depends_on || [] },
          r.count_expression,
          r.for_each_expression,
        ],
      ])
    }
    for (const [k, o] of Object.entries(m.outputs || {})) {
      const id = prefix + 'output.' + k
      put(id, 'module output')
      outputs.set(prefix + k, id)
      todo.push([id, prefix, [o.expression]])
    }
    for (const [k, call] of Object.entries(m.module_calls || {})) {
      const id = prefix + 'module.' + k
      put(id, 'module')
      todo.push([id, prefix, Object.values(call.expressions || {})])
      inspect(call.module, id + '.')
    }
  }
  inspect(raw.configuration?.root_module)
  for (const [from, prefix, exprs] of todo) {
    const refs = new Set(exprs.flatMap((e) => e?.references || []))
    for (const ref of refs) {
      if (typeof ref !== 'string') throw Error('Invalid dependency reference.')
      if ([...refs].some((other) => other.startsWith(ref + '.'))) continue
      const parts = ref.split('.')
      let to = prefix + parts.slice(0, parts[0] === 'data' ? 3 : 2).join('.')
      if (parts[0] === 'module' && parts[2]) to = outputs.get(to + '.' + parts[2])
      if (!nodes.has(to) || ref.includes('[')) {
        warnings.add('Unresolved reference on ' + from + ': ' + ref)
        continue
      }
      edges.set(stable(from, to), { from, to, kind: 'depends on' })
    }
  }
  for (const r of resources.values()) {
    r.declaration = r.address.replace(/\[(?:\d+|"(?:[^"\\]|\\.)*")\]/g, '')
    if (!nodes.has(r.declaration)) warnings.add('Unresolved declaration: ' + r.address)
  }
  return {
    resources: [...resources.values()],
    nodes: [...nodes.values()],
    edges: [...edges.values()],
    warnings: [...warnings],
    omitted: [
      'variables',
      'provider configuration',
      'constant values',
      'resource attributes',
      'before and after values',
      'credentials',
      'unknown and sensitive field contents',
    ],
  }
}
