import { execFileSync } from 'node:child_process'
import { stable, json, pretty, publish, fail } from '../plates/io.mjs'
import { sheets } from '../plates/rows.mjs'
import { page } from '../plates/html.mjs'
import { pathToFileURL } from 'node:url'
const key = (n) => `${n.catalog}/${n.kind}s/${n.resource}@${n.version}`
const valid = (s) => typeof s === 'string' && /^[a-zA-Z0-9][a-zA-Z0-9._-]{0,79}$/.test(s)

export function select(input, focus, depth) {
  if (!Number.isInteger(depth) || depth < 1 || depth > 8 || input.share !== 'approved-snapshot')
    throw Error('Supply an approved snapshot and depth 1–8.')
  const all = new Map()
  for (const n of input.nodes) {
    if (n.visible !== true || n.hidden || n.visualiser === false) continue
    if (![n.catalog, n.resource, n.version].every(valid) || !['event', 'service'].includes(n.kind))
      throw Error('Use explicit catalog, resource, version and event or service.')
    if (all.has(key(n))) throw Error('Duplicate resource identity.')
    all.set(key(n), {
      id: stable(key(n)),
      key: key(n),
      label: n.resource + ' v' + n.version,
      kind: n.kind,
      catalog: n.catalog,
    })
  }
  if (!all.has(focus)) throw Error('No approved exact match. Specify catalog/kind/ID@version.')
  const edges = new Map()
  for (const e of input.edges) {
    const a = all.get(e.from),
      b = all.get(e.to)
    if (!a || !b || a.catalog !== b.catalog || a.kind === b.kind) continue
    const id = stable(e.from, e.to)
    edges.set(id, { id, from: a.key, to: b.key })
  }
  const keep = new Set([focus])
  for (let i = 0; i < depth; i++) {
    const before = new Set(keep)
    for (const { from, to } of edges.values())
      if (before.has(from) || before.has(to)) {
        keep.add(from)
        keep.add(to)
      }
  }
  return {
    focus,
    depth,
    nodes: Array.from(keep, (k) => all.get(k)),
    edges: [...edges.values()].filter((e) => keep.has(e.from) && keep.has(e.to)),
  }
}
export async function build(input, focus, depth, png = false) {
  const graph = select(input, focus, depth),
    files = new Map(),
    byKey = new Map(graph.nodes.map((n) => [n.key, n]))
  const lines = ['flowchart LR', ...graph.nodes.map((n) => `  ${n.id}["${n.label}"]`)]
  const rows = graph.edges.map(({ id, from, to }) => {
    const a = byKey.get(from),
      b = byKey.get(to)
    lines.push(`  ${a.id} --> ${b.id}`)
    return {
      id,
      from: a.label,
      to: b.label,
      tag: a.kind === 'event' ? 'received by' : 'publishes',
      note: from + ' → ' + to,
      status: a.kind === 'event' ? 'added' : 'active',
    }
  })
  files.set('events.mmd', lines.join('\n') + '\n')
  files.set('evidence.json', pretty(graph))
  const pages = await sheets(
    [
      {
        slug: 'events',
        title: 'Publishers and consumers',
        hint: 'Publishers point to events. Events point to consumers.',
        rows,
      },
    ],
    files,
  )
  if (png)
    for (const { key } of pages) {
      try {
        files.set(
          key + '.png',
          execFileSync('resvg', ['--width', '1600', '-', '-c'], {
            input: files.get(key + '-top.svg'),
            maxBuffer: 8 * 1024 * 1024,
            timeout: 30000,
            stdio: 'pipe',
          }),
        )
      } catch {
        throw Error('Install resvg to export PNG, or omit --png.')
      }
    }
  files.set(
    'index.html',
    page({
      title: byKey.get(focus).label,
      intro: `${depth} hop${depth === 1 ? '' : 's'} · ${byKey.get(focus).catalog} · Only the explicitly shared snapshot is shown.`,
      summary: [graph.nodes.length + ' resources', rows.length + ' links'],
      pages,
      warnings: rows.length ? [] : ['No shared connections for this revision.'],
      more:
        '<nav><a href="events.mmd">Mermaid</a>' +
        (png ? pages.map((p) => `<a href="${p.key}.png">${p.key} PNG</a>`).join('') : '') +
        '</nav>',
    }),
  )
  return files
}
if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [file, focus, depth, out, flag] = process.argv.slice(2)
  try {
    if (!out || (flag && flag !== '--png'))
      throw Error('Use snapshot.json catalog/events/ID@version depth NEW_DIR [--png].')
    await publish(out, await build(await json(file), focus, Number(depth), flag === '--png'))
  } catch (e) {
    fail(e)
  }
}
