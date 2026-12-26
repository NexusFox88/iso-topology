import { createHash } from 'node:crypto'
import { dirname, relative, resolve, sep, isAbsolute } from 'node:path'
import { realpath, stat, readFile } from 'node:fs/promises'
import MarkdownIt from 'markdown-it'
import { createAssetResolver } from './assets.js'
import { projectFields } from './project.js'

const markdown = new MarkdownIt()
const hash = (s) => createHash('sha256').update(s).digest('hex')
const escape = (s) =>
  s.replace(
    /[&<>"']/g,
    (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c],
  )

async function local(root, dir, ref) {
  if (typeof ref !== 'string' || !ref || isAbsolute(ref) || /[:\\\0]/.test(ref))
    throw Error('Use a local relative path.')
  const file = await realpath(resolve(dir, ref))
  const path = relative(root, file)
  if (isAbsolute(path) || path === '..' || path.startsWith('..' + sep))
    throw Error('Outside the documentation root.')
  const s = await stat(file)
  if (!s.isFile() || s.size > 2097152) throw Error('Expected a local file up to 2 MiB.')
  return file
}

// The fence body is either inline YAML or a JSON reference descriptor.
// Resolve only explicitly bound icon placeholders, never arbitrary diagram text.
export async function loadFence({ root, file, content, caption = '' }) {
  root = await realpath(root)
  const page = await local(root, root, file)
  let dir = dirname(page),
    source = content,
    projection = 'iso',
    format = 'yaml',
    alt = caption,
    icons = {}
  const dependencies = []
  if (content.trimStart().startsWith('{')) {
    const data = JSON.parse(content)
    if (Object.hasOwn(data, 'src')) {
      for (const key of Object.keys(data))
        if (!['src', 'projection', 'alt', 'icons'].includes(key))
          throw Error('Unknown option: ' + key)
      const path = await local(root, dir, data.src)
      dependencies.push(path)
      source = new TextDecoder('utf-8', { fatal: true }).decode(await readFile(path))
      dir = dirname(path)
      format = path.endsWith('.isotopo.json') ? 'project' : path.endsWith('.json') ? 'json' : 'yaml'
      projection = data.projection ?? projection
      alt = data.alt ?? alt
      icons = data.icons ?? icons
    } else format = data.version && data.source ? 'project' : 'json'
  }
  if (!['iso', 'top'].includes(projection)) throw Error('Expected iso or top.')
  if (typeof alt !== 'string' || /[\r\n]/.test(alt)) throw Error('Use a single line of alt text.')
  if (!icons || typeof icons !== 'object' || Array.isArray(icons))
    throw Error('Invalid icon table.')
  const paths = Object.create(null)
  for (const [id, ref] of Object.entries(icons)) {
    if (!/^[a-z0-9_-]{1,64}$/i.test(id)) throw Error('Invalid icon ID.')
    const path = await local(root, dir, ref)
    dependencies.push(path)
    paths[id] = { path: relative(root, path).split(sep).join('/') }
  }
  const resolver = await createAssetResolver(root, { icons: paths })
  const project = format === 'project' ? projectFields(source) : undefined
  let text = project ? project.value.source : source
  for (const id of Object.keys(paths)) {
    const token = '"asset:' + id + '"'
    if (!text.includes(token)) throw Error('Unused icon: ' + id)
    const { uri } = await resolver.icon(id)
    text = text.replaceAll(token, () => JSON.stringify(uri))
    if (Buffer.byteLength(text) > 2097152) throw Error('Embedded assets exceed 2 MiB.')
  }
  if (/"asset:[\w-]+"/.test(text)) throw Error('Missing icon binding.')
  return {
    source: project ? project.replace({ source: text }) : text,
    format,
    projection,
    alt,
    dependencies,
  }
}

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
    const { source, format, projection, alt, dependencies } = loaded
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
      '<figure><img loading="lazy" src="' +
      base +
      name +
      '" alt="' +
      escape(description) +
      '">' +
      (alt.trim()
        ? '<figcaption>' +
          escape(alt).replaceAll('{', '&#123;').replaceAll('}', '&#125;') +
          '</figcaption>'
        : '') +
      '</figure>'
    return { html, name, svg: result.svg, dependencies, hit, description }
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
