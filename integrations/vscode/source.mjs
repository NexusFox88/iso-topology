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

// VS Code and the YAML parser both count UTF-16 units. A project string
// stores some units as escape sequences. Index that one token once.
function sourceMap(raw, span) {
  const offsets = []
  for (let i = span.start + 1; i < span.end - 1; i++) {
    offsets.push(i)
    if (raw[i] === '\\') i += raw[i + 1] === 'u' ? 5 : 1
  }
  offsets.push(span.end - 1)
  return offsets
}

export function problemRanges(raw, issues, project = false) {
  if (!issues?.length) return []
  let text = raw,
    offsets
  if (project) {
    try {
      const shell = projectFields(raw)
      if (typeof shell.value.source === 'string') {
        text = shell.value.source
        offsets = sourceMap(raw, shell.range('source'))
      }
    } catch {
      // Malformed outer JSON is diagnosed in the actual file.
    }
  }
  const doc = parseDocument(text, { logLevel: 'silent', schema: 'core' })
  const lines = [0]
  for (const match of text.matchAll(/\r\n?|\n/g)) lines.push(match.index + match[0].length)
  return issues.map((issue) => {
    const path = issue.path ?? ''
    const name = /unknown key "([^"]+)"/.exec(issue.message)?.[1]
    const line = Number(/line (\d+)/i.exec(path + ' ' + issue.message)?.[1])
    const tokens = path
      .replace(/^\$\.?/, '')
      .replace(/\[(\d+)\]/g, '.$1')
      .split('.')
    let span
    if (!line && tokens[0] && tokens.length < 100) {
      const field = doc.getIn(tokens, true)
      if (isScalar(field)) span = field.range
    }
    if (!span && line > 0 && line <= lines.length) {
      const start = lines[line - 1]
      const content = text.slice(start, lines[line] ?? text.length).replace(/[\r\n]+$/, '')
      const pos = name ? content.indexOf(name) : -1
      span =
        pos < 0
          ? [start + content.length - content.trimStart().length, start + content.length]
          : [start + pos, start + pos + name.length]
    }
    const [start, end] = span ?? doc.errors[0]?.pos ?? [0, Math.min(text.length, 1)]
    return { ...issue, start: offsets?.[start] ?? start, end: offsets?.[end] ?? end }
  })
}
