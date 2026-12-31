// Only encode topology here. The field ledger holds the exact ordered pairs.
// Synthetic identifiers avoid Mermaid keywords, quotes and delimiter injection.
export function erDiagram(tables, relations) {
  const single = /^[a-zA-Z][a-zA-Z0-9_]*$/
  const names = new Map(
    tables.map((t, i) => [t.id, 'T' + (i + 1) + (single.test(t.name) ? '_' + t.name : '')]),
  )
  const lines = ['erDiagram', '    %% Conservative bounds. See evidence.json for actual foreign keys.']
  const index = {}
  for (const t of tables) {
    const id = names.get(t.id)
    index[id] = { table: t.name, columns: {} }
    if (!t.columns.length) {
      lines.push('    ' + id)
      continue
    }
    lines.push('    ' + id + ' {')
    for (const [i, col] of t.columns.entries()) {
      const key = 'c' + (i + 1) + (single.test(col) ? '_' + col : '')
      index[id].columns[key] = col
      lines.push('        field ' + key)
    }
    lines.push('    }')
  }
  for (const r of relations)
    lines.push('    ' + names.get(r.from) + ' }o..o| ' + names.get(r.to) + ' : ' + r.id)
  return { text: lines.join('\n') + '\n', index }
}
