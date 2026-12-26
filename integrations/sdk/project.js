// Keep JSON.parse as the grammar. Index only outer value spans so editing a
// project never rounds unrelated numbers or rewrites whitespace and escapes.
export function projectFields(source) {
  const value = JSON.parse(source)
  if (!value || typeof value !== 'object' || Array.isArray(value))
    throw Error('Expected a project object.')
  const fields = new Map()
  let depth = 0,
    key,
    start,
    end
  for (const match of source.matchAll(/"(?:[^"\\]|\\.)*"|[{}\[\],:]|[^\s{}\[\],:"]+/gu)) {
    const token = match[0]
    if (depth === 1 && (token === ',' || token === '}')) {
      if (key !== undefined) {
        if (fields.has(key)) throw Error('Duplicate project field: ' + key)
        fields.set(key, { start, end })
        key = start = undefined
      }
    } else if (depth === 1 && key === undefined) key = JSON.parse(token)
    else if (depth === 1 && token !== ':' && start === undefined) start = match.index
    if (token === '{' || token === '[') depth++
    if (token === '}' || token === ']') depth--
    end = match.index + token.length
  }
  function replace(changes) {
    const edits = []
    for (const [name, next] of Object.entries(changes)) {
      if (JSON.stringify(value[name]) === JSON.stringify(next)) continue
      const span = fields.get(name)
      if (!span) throw Error('Cannot replace missing project field: ' + name)
      edits.push({ ...span, text: JSON.stringify(next) })
    }
    return edits
      .sort((a, b) => b.start - a.start)
      .reduce((s, e) => s.slice(0, e.start) + e.text + s.slice(e.end), source)
  }
  return { value, replace, range: (key) => fields.get(key) }
}
