import { mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import MarkdownIt from 'markdown-it'
import { createHash, randomUUID } from 'node:crypto'
import { readFile, mkdir, writeFile, readdir, lstat } from 'node:fs/promises'
import { join, basename, dirname, resolve } from 'node:path'
import { spawnSync } from 'node:child_process'
import { createCompiler } from '../sdk/markdown.js'

const markdown = new MarkdownIt()
const digest = (bytes) => createHash('sha256').update(bytes).digest('hex')
const escapeLabel = (text) => text.replace(/[\\[\]<>*_`!&]/g, '\\$&').replace(/[\n\r]+/g, ' ')

function png(svg) {
  // resvg does not resolve CSS @font-face data URIs. Load the fonts bound to
  // this locally rendered SVG so an absent desktop font cannot change labels.
  const dir = mkdtempSync(join(tmpdir(), 'isotopo-notes-'))
  try {
    const args = []
    for (const match of svg.matchAll(
      /<style data-isotopo-font="([a-f0-9]{64})">@font-face\{[^}]*?src:url\(data:font\/ttf;base64,([A-Za-z0-9+/=]+)\)/g,
    )) {
      const data = Buffer.from(match[2], 'base64')
      if (digest(data) !== match[1]) throw Error('Diagram font hash mismatch.')
      const path = join(dir, match[1] + '.ttf')
      writeFileSync(path, data, { mode: 0o600 })
      args.push('--use-font-file', path)
    }
    const [, width, height] = /^<svg [^>]*?width="([\d.]+)" height="([\d.]+)"/.exec(svg) ?? []
    const dimension = Number(height) > Number(width) ? '--height' : '--width'
    const result = spawnSync('resvg', [...args, dimension, '1920', '-', '-c'], {
      input: svg,
      maxBuffer: 24 * 1024 * 1024,
      timeout: 30000,
    })
    if (result.error) throw result.error
    if (result.status !== 0 || result.stdout.toString('ascii', 1, 4) !== 'PNG')
      throw Error('Could not rasterize this diagram with resvg.')
    return result.stdout
  } finally {
    rmSync(dir, { recursive: true, force: true })
  }
}
// Original notes stay outside the export. Each Logseq ID belongs to one block,
// even if several blocks share the same image.
export async function publish(file, output, engine, raster = png) {
  const source = await readFile(file, 'utf8')
  const compiler = createCompiler({ engine, root: dirname(resolve(file)) })
  const lines = source.split(/\r?\n/)
  const replacements = []
  const images = new Map()
  for (const token of markdown.parse(source, {})) {
    if (token.type !== 'fence' || !/^isotopo(?:\s|$)/.test(token.info.trim())) continue
    const [start, end] = token.map
    if (
      token.level ||
      !lines[start].startsWith(token.markup) ||
      !lines[end - 1].trim().startsWith(token.markup) ||
      end <= start + 1
    )
      throw Error('Use a complete top-level diagram fence at line ' + (start + 1))
    const block = await compiler.block({ file: basename(file), content: token.content })
    const name = block.name.replace(/\.svg$/, '.png')
    if (!images.has(name)) images.set(name, raster(block.svg))
    replacements.push({
      start,
      end,
      name,
      id: randomUUID(),
      label: escapeLabel(
        block.description || (block.projection === 'iso' ? 'Isometric view' : 'Plan'),
      ),
    })
  }
  if (!replacements.length) throw Error('No isotopo fences found.')
  const pages = join(output, 'logseq', 'pages')
  const assets = join(output, 'logseq', 'assets')
  const notes = join(output, 'joplin')
  await mkdir(output)
  for (const dir of [pages, assets, join(notes, 'images')]) await mkdir(dir, { recursive: true })
  for (const [name, bytes] of images) {
    await writeFile(join(assets, name), bytes)
    await writeFile(join(notes, 'images', name), bytes)
  }
  const blocks = [],
    references = [],
    entries = []
  for (const { id, label, name } of replacements) {
    blocks.push('- ![' + label + '](../assets/' + name + ')\n  id:: ' + id)
    references.push('- ((' + id + '))')
    entries.push({ id, name, sha256: digest(images.get(name)) })
  }
  for (const { start, end, name, label } of replacements.reverse())
    lines.splice(start, end - start, '![' + label + '](images/' + name + ')')
  await writeFile(
    join(notes, 'Architecture.md'),
    lines.join(source.includes('\r\n') ? '\r\n' : '\n'),
  )
  await writeFile(join(pages, 'Diagrams.md'), blocks.join('\n') + '\n')
  await writeFile(join(pages, 'Diagram index.md'), references.join('\n') + '\n')
  await writeFile(join(output, 'blocks.json'), JSON.stringify(entries, null, 2) + '\n')
}

// Read the graph afresh. A moved block is resolved by UUID, never by line or page.
export async function verifyGraph(output) {
  const graph = join(output, 'logseq')
  const entries = JSON.parse(await readFile(join(output, 'blocks.json'), 'utf8'))
  if (!Array.isArray(entries) || !entries.length) throw Error('Empty block index.')
  for (const dir of [graph, join(graph, 'assets'), join(graph, 'pages')])
    if (!(await lstat(dir)).isDirectory()) throw Error('Expected a local graph directory.')
  const owners = new Map(),
    refs = new Set()
  for (const page of await readdir(join(graph, 'pages'), { withFileTypes: true })) {
    if (!page.isFile() || !page.name.endsWith('.md')) continue
    const lines = (await readFile(join(graph, 'pages', page.name), 'utf8')).split(/\r?\n/)
    const fenced = markdown.parse(lines.join('\n'), {}).filter((t) => t.type === 'fence')
    for (const t of fenced) lines.fill('', ...t.map)
    for (const [i, line] of lines.entries()) {
      const ref = /^\s*- \(\(([0-9a-f-]+)\)\)\s*$/.exec(line)
      if (ref) refs.add(ref[1])
      const id = /^\s*id::\s*([0-9a-f-]+)\s*$/.exec(line)?.[1]
      if (!id) continue
      const matches = owners.get(id) || []
      matches.push({ page: page.name, line: lines[i - 1] || '' })
      owners.set(id, matches)
    }
  }
  const found = []
  for (const { id, name, sha256 } of entries) {
    const matches = owners.get(id) || []
    if (!refs.has(id) || matches.length !== 1)
      throw Error('Missing or ambiguous Logseq reference ' + id)
    const owner = matches[0]
    if (
      !/^diagram-[0-9a-f]{64}\.png$/.test(name) ||
      !/^\s*- !\[(?:\\.|[^\]\\])*\]\(\.\.\/assets\/diagram-[0-9a-f]{64}\.png\)$/.test(owner.line) ||
      !owner.line.endsWith('](../assets/' + name + ')')
    )
      throw Error('The image for block ' + id + ' changed in ' + owner.page)
    const path = join(graph, 'assets', name)
    if (!(await lstat(path)).isFile() || digest(await readFile(path)) !== sha256)
      throw Error('The attachment changed for block ' + id)
    found.push({ id, page: owner.page })
  }
  return found
}
