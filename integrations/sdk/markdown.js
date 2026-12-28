import { createHash } from 'node:crypto'
import MarkdownIt from 'markdown-it'
import { loadFence } from './fence.js'
export { loadFence }
const markdown = new MarkdownIt()
const hash = (s) => createHash('sha256').update(s).digest('hex')
const escape = (s) =>
  s.replace(
    /[&<>"']/g,
    (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c],
  )

export function createCompiler({
  engine,
  root,
  base = './',
  strict = true,
  cache = new Map(),
  fingerprint = engine.version,
}) {
  if (!fingerprint) throw Error('Provide a renderer build fingerprint.')
  if (!/^(?!\/\/)[A-Za-z0-9_./-]*\/$/.test(base))
    throw Error('Use a local asset prefix ending in a slash.')
  async function block(input) {
    const loaded = await loadFence({ ...input, root })
    const { source, format, alt, dependencies } = loaded
    const projection =
      input.projection === 'other'
        ? loaded.projection === 'top'
          ? 'iso'
          : 'top'
        : loaded.projection
    const key = hash(JSON.stringify([fingerprint, format, projection, source]))
    let result = cache.get(key)
    const hit = !!result
    if (!result) {
      const doc = engine.open(source, { origin: 'reference', format })
      const { svg, labels, nodes } = await engine.render(doc, { projection })
      result = { svg, description: nodes.map((id) => labels?.[id] || id).join(', ') }
      cache.set(key, result)
    }
    const name = 'diagram-' + key + '.svg'
    const description = alt.trim() || result.description
    const html =
      '<figure><a href="' +
      base +
      name +
      '"><img loading="lazy" src="' +
      base +
      name +
      '" alt="' +
      escape(description) +
      '"></a>' +
      (alt.trim()
        ? '<figcaption>' +
          escape(alt).replaceAll('{', '&#123;').replaceAll('}', '&#125;') +
          '</figcaption>'
        : '') +
      '</figure>'
    return { html, name, svg: result.svg, dependencies, hit, description, projection }
  }
  async function compile(file, text) {
    const tokens = markdown.parse(text, {})
    const assets = new Map(),
      dependencies = new Set(),
      issues = []
    const lines = text.split(/\r?\n/)
    const edits = []
    let hits = 0
    for (const node of tokens) {
      if (node.type !== 'fence' || !/^isotopo(?:\s|$)/.test(node.info.trim())) continue
      const [first, end] = node.map
      try {
        const r = await block({
          file,
          content: node.content,
          caption: node.info.trim().slice(7).trim(),
        })
        if (r.hit) hits++
        assets.set(r.name, r.svg)
        r.dependencies.forEach((d) => dependencies.add(d))
        const indent = lines[first].slice(0, lines[first].indexOf(node.markup))
        edits.push({ first, end, html: indent + r.html })
      } catch (e) {
        const line = first + 1 + Number(/line (\d+)/.exec(e.message)?.[1] ?? 0)
        const message = file + ':' + line + ': ' + e.message
        if (strict) throw Error(message, { cause: e })
        issues.push({ file, line, message })
      }
    }
    for (const e of edits.reverse()) lines.splice(e.first, e.end - e.first, e.html)
    return {
      markdown: lines.join(text.includes('\r\n') ? '\r\n' : '\n'),
      assets,
      dependencies: [...dependencies],
      issues,
      hits,
    }
  }
  return { block, compile }
}
