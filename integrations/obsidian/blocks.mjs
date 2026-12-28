// Only replace a whole, unique, top-level fence. Never use the renderer’s
// normalised text as the replacement for the entire Markdown file.
export function locateFence(note, content, line) {
  const matches = []
  const lines = note.split(/\r?\n/)
  const normalize = (s) => s.replace(/\r\n/g, '\n').replace(/\n$/, '')
  for (let i = 0; i < lines.length; i++) {
    const open = /^(`{3,}|~{3,})(.*)$/.exec(lines[i])
    if (!open) continue
    const [_, marker, language] = open
    let j = i + 1
    while (
      j < lines.length &&
      !(
        lines[j].trimEnd().startsWith(marker) &&
        [...lines[j].trimEnd()].every((c) => c === marker[0])
      )
    )
      j++
    if (
      j < lines.length &&
      language.trim() === 'isotopo' &&
      normalize(lines.slice(i + 1, j).join('\n')) === normalize(content)
    )
      matches.push({ from: i + 1, to: j })
    i = j
  }
  if (matches.length !== 1 || (line != null && matches[0].from !== line + 1))
    throw Error('The diagram was moved, duplicated or changed. Open its source to continue.')
  return matches[0]
}

export function updateFence(note, original, content, range, source) {
  if (note !== original) throw Error('The note changed. Your draft is still open.')
  const current = locateFence(note, content, range.from - 1)
  if (current.to !== range.to || /^(?:`{3,}|~{3,})/m.test(source))
    throw Error('Cannot safely replace this code block.')
  const eol = note.includes('\r\n') ? '\r\n' : '\n'
  const lines = note.split(eol)
  const body = source.replace(/\r\n/g, '\n').replace(/\n$/, '').split('\n')
  return {
    text: [...lines.slice(0, current.from), ...body, ...lines.slice(current.to)].join(eol),
    body: body.join(eol) + eol,
    next: { from: range.from, to: range.from + body.length },
  }
}

export function allowVaultFile(path) {
  return (
    path.split('/').every((segment) => segment && !segment.startsWith('.')) &&
    /\.(md|ya?ml|json|svg|png|mp4|vtt)$/i.test(path)
  )
}

export function editedProject(actual, expected, replacement) {
  if (actual !== expected) throw Error('The project changed on disk. Save a copy before reopening.')
  return replacement
}

// Keep reference changes local to the src token, including when the
// same path is also used in the diagram caption.
export function retarget(content, path) {
  const value = JSON.parse(content)
  const matches = [...content.matchAll(/("(?:[^"\\]|\\.)*")\s*:\s*("(?:[^"\\]|\\.)*")/g)].filter(
    (m) => JSON.parse(m[1]) === 'src',
  )
  if (matches.length !== 1 || JSON.parse(matches[0][2]) !== value.src)
    throw Error('Expected one project reference.')
  const [match, , old] = matches[0]
  const end = matches[0].index + match.length
  const next = content.slice(0, end - old.length) + JSON.stringify(path) + content.slice(end)
  if (JSON.parse(next).src !== path) throw Error('Check the project reference.')
  return next
}

// A Vault rename keeps the TFile object. A replacement with the same name
// must never inherit an old note's redirect or a pending Update action.
export class ProjectMoves {
  constructor(vault) {
    this.vault = vault
    this.files = new Map()
  }
  update(event, file, oldPath) {
    if (event === 'modify') return
    this.files.delete(file.path)
    const moved = event === 'rename' && allowVaultFile(oldPath) && allowVaultFile(file.path)
    if (moved) this.files.set(oldPath, file)
    else if (event !== 'create') {
      for (const [from, target] of this.files) {
        if (target === file) this.files.delete(from)
      }
    }
  }
  lookup(from) {
    const file = this.files.get(from)
    if (!file) return
    const link = { from, file, path: file.path }
    if (this.current(link)) return link
  }
  current({ from, file, path }) {
    return (
      this.files.get(from) === file &&
      file.path === path &&
      !this.vault.getFileByPath(from) &&
      this.vault.getFileByPath(path) === file
    )
  }
}
