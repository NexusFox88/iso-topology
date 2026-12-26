import { projectFields } from '../sdk/project.js'
import { parseDocument, isMap, isSeq, isScalar } from 'yaml'

// Replace just the JSON string token. Fields outside the editable source
// (including future metadata and exact floating point spellings) stay verbatim.
export function envelope(raw) {
  const { value, replace } = projectFields(raw)
  if (
    value.version !== 1 ||
    !['yaml', 'json'].includes(value.format ?? 'yaml') ||
    typeof value.source !== 'string'
  )
    throw Error('Open a version 1 YAML or JSON project with one source field.')
  return {
    format: value.format ?? 'yaml',
    source: value.source,
    replace: (source) => replace({ source }),
  }
}

export function nodeLocations(source) {
  const result = []
  const doc = parseDocument(source, { logLevel: 'silent', schema: 'core' })
  const nodes = doc.get('nodes', true)
  function visit(parts) {
    if (!isSeq(parts)) return
    for (const part of parts.items) {
      if (!isMap(part)) continue
      const id = part.get('id', true)
      const label = part.get('label', true)
      if (isScalar(id) && id.range && part.range)
        result.push({
          id: String(id.value),
          label: isScalar(label) ? String(label.value) : String(id.value),
          start: id.range[0],
          end: id.range[1],
          first: part.range[0],
          last: part.range[1],
        })
      visit(part.get('parts', true))
    }
  }
  if (isMap(nodes))
    for (const pair of nodes.items) if (isMap(pair.value)) visit(pair.value.get('parts', true))
  return result
}
