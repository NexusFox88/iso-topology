import { png } from '../export/png.mjs'
import MarkdownIt from 'markdown-it'
import { createHash, randomUUID } from 'node:crypto'
import { readFile, mkdir, writeFile, readdir, lstat } from 'node:fs/promises'
import { join, basename, dirname, resolve } from 'node:path'
import { createCompiler } from '../sdk/markdown.js'

const markdown = new MarkdownIt()
const graphMarkdown = new MarkdownIt({ html: true })
const indexPage = 'Diagram index.md'
const digest = (bytes) => createHash('sha256').update(bytes).digest('hex')
const escapeLabel = (text) => text.replace(/[\\[\]<>*_`!&]/g, '\\$&').replace(/[\n\r]+/g, ' ')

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
    references.push('- {{embed ((' + id + '))}}')
    entries.push({ id, name, sha256: digest(images.get(name)) })
  }
  for (const { start, end, name, label } of replacements.reverse())
    lines.splice(start, end - start, '![' + label + '](images/' + name + ')')
  await writeFile(
    join(notes, 'Architecture.md'),
    lines.join(source.includes('\r\n') ? '\r\n' : '\n'),
  )
  await writeFile(join(pages, 'Diagrams.md'), blocks.join('\n') + '\n')
  await writeFile(join(pages, indexPage), references.join('\n') + '\n')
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
    for (const token of graphMarkdown.parse(lines.join('\n'), {})) {
      if (token.type === 'fence' || token.type === 'html_block') lines.fill('', ...token.map)
    }
    for (const [i, line] of lines.entries()) {
      // Only the exported index proves a reader can reach each diagram.
      // Older snapshots used a bare block reference instead of an embed.
      if (page.name === indexPage) {
        const ref =
          /^\s*- \{\{embed\s+\(\(([0-9a-f-]+)\)\)\}\}\s*$/.exec(line) ||
          /^\s*- \(\(([0-9a-f-]+)\)\)\s*$/.exec(line)
        if (ref) refs.add(ref[1])
      }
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
    if (!refs.has(id)) throw Error(indexPage + ' is missing the diagram reference for ' + id)
    if (matches.length !== 1)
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
