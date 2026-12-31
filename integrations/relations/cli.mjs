#!/usr/bin/env node
import { erDiagram } from './mermaid.mjs'
import { parseArgs } from 'node:util'
import { json, pretty, publish, fail, stable } from '../plates/io.mjs'
import { sheets } from '../plates/rows.mjs'
import { esc, page } from '../plates/html.mjs'
import { compare, snapshot, inventory } from './schema.mjs'
import { lineage } from './dbt.mjs'

const marker = (change) => (change === 'added' ? '+ ' : change === 'removed' ? '− ' : '')
const full = (t) => (t.kind ? t.id : [t.schema, t.name].filter(Boolean).join('.'))
function sections(data, prefix = '') {
  const tables = new Map(data.tables.map((t) => [t.id, t]))
  const title = prefix ? prefix + ' · ' : ''
  const groups = []
  const display = (id) => {
    const t = tables.get(id)
    return t.kind === 'model' ? t.name : t.kind ? t.kind + ' · ' + t.name : full(t)
  }
  const field = (id, column) => display(id) + (column ? '\n.' + column : '')
  const label = (id, column) => full(tables.get(id)) + (column ? '.' + column : '')
  const ordered = data.relations
    .slice()
    .sort((a, b) => [a.from, a.to, a.origin].join().localeCompare([b.from, b.to, b.origin].join(), 'en'))
  const columns = [],
    pairs = new Map(),
    feeds = [],
    tests = [],
    constraints = []
  for (const edge of ordered) {
    const { id, from, to, kind, left, right, origin, change } = edge
    if (kind === 'feeds') {
      feeds.push({ id, from: display(from), to: display(to), tag: 'feeds', note: from + ' → ' + to })
      continue
    }
    const target =
      kind === 'relationship test' ? tests : kind === 'declared constraint' ? constraints : columns
    const tag = target === tests ? 'test' : target === constraints ? 'declared' : 'FK'
    for (const [i, col] of left.entries()) {
      target.push({
        id: stable(prefix, id, i),
        from: field(from, col),
        to: field(to, right[i]),
        fullFrom: label(from, col),
        fullTo: label(to, right[i]),
        tag: marker(change) + tag + (left.length > 1 ? ' ' + (i + 1) + '/' + left.length : ''),
        status: change,
        note: origin + (edge.onDelete ? '\nDelete ' + edge.onDelete + ' · Update ' + edge.onUpdate : ''),
      })
    }
    if (target === columns) {
      const key = stable(prefix, from, to, 'pair')
      if (!pairs.has(key)) pairs.set(key, { id: key, from: display(from), to: display(to), edges: [] })
      pairs.get(key).edges.push(edge)
    }
  }
  function group(slug, name, hint, rows, projection) {
    if (rows.length)
      groups.push({ slug: prefix.toLowerCase() + slug, title: title + name, hint, rows, projection })
  }
  group(
    'columns',
    'Foreign key columns',
    'Each arrow pairs one referencing column with its target, in constraint order.',
    columns,
  )
  group(
    'pairs',
    'Table impact',
    'Each directed pair appears once. Open the column view for individual keys.',
    [...pairs.values()].map(({ edges, ...pair }) => {
      const counts = ['added', 'removed'].map(
        (change) => edges.filter((e) => e.change === change).length,
      )
      return {
        ...pair,
        status: counts[1] ? (counts[0] ? 'warning' : 'removed') : counts[0] ? 'added' : 'active',
        tag: counts.some(Boolean)
          ? counts
              .map((n, i) => (n ? ['+', '−'][i] + n : ''))
              .filter(Boolean)
              .join('  ')
          : edges.length + ' FK',
        note: edges
          .map((e) => marker(e.change) + e.left.join(', ') + ' → ' + e.right.join(', '))
          .join('\n'),
      }
    }),
    'iso',
  )
  group(
    'tests',
    'Relationship tests',
    'Follow each field to the tested column. The test ID appears below each mapping.',
    tests,
  )
  group(
    'declared',
    'Declared constraints',
    'These references come from manifest constraints. Check enforcement in the target warehouse.',
    constraints,
  )
  group(
    'lineage',
    'Model lineage',
    'Arrows point from an input to the model that consumes it. Repeated names share the ID listed beside the diagram.',
    feeds,
  )
  return groups
}
function appendix(data) {
  if (data.kind === 'independent')
    return '<h2>Before</h2>' + appendix(data.before) + '<h2>After</h2>' + appendix(data.after)

  const columns = data.columns ?? []
  return (
    (columns.length
      ? `<details><summary>Column changes (${columns.length})</summary>${columns.map((c) => `<div>${esc(marker(c.change) + full({ schema: c.schema, name: c.table }) + '.' + c.column)}</div>`).join('')}</details>`
      : '') +
    (data.tables
      ? `<details><summary>Resource index (${data.tables.length})</summary>${data.tables.map((t) => `<p>${esc(full(t))}<small>${esc(t.columns?.join(', ') ?? t.kind)}</small></p>`).join('')}</details>`
      : '')
  )
}
async function run() {
  const { values, positionals } = parseArgs({
    allowPositionals: true,
    options: { previous: { type: 'string' } },
  })
  const [mode, first, second, destination] = positionals
  if (
    !['drizzle', 'dbt', 'catalog'].includes(mode) ||
    positionals.length !== (mode === 'catalog' ? 3 : 4)
  )
    throw Error(
      'Usage: node cli.mjs drizzle before.json after.json out | dbt manifest.json output.json out | catalog snapshot.json out [--previous old-report]',
    )
  const a = await json(first),
    b = mode === 'catalog' ? null : await json(second)
  const data =
    mode !== 'catalog'
      ? mode === 'dbt'
        ? lineage(a, b)
        : compare(a, b)
      : { version: 1, kind: 'catalog', ...inventory(snapshot(a)) }
  const count = (n, s) => n + ' ' + s + (n === 1 ? '' : 's')
  const summary = [],
    warnings = (data.warnings ?? []).map((w) => w.id + ' · ' + w.reason)
  const groups =
    data.kind === 'independent'
      ? [...sections(data.before, 'Before'), ...sections(data.after, 'After')]
      : sections(data)
  const files = new Map()
  let title, intro
  if (data.kind === 'independent') {
    title = 'Independent schema exports'
    intro = data.reason
    summary.push(
      'Before · ' + data.before.counts.tables + ' tables',
      'After · ' + data.after.counts.tables + ' tables',
    )
  } else if (data.kind === 'migration') {
    title = 'Foreign key review'
    intro =
      'Follow a column to its target, then check which tables share more than one relationship. Plus and minus mark additions and removals.'
    summary.push(
      `${data.before.tables} → ${data.after.tables} tables · ${data.tablesAdded.length} added · ${data.tablesRemoved.length} removed · ${data.netColumns} net columns`,
      `${data.foreignKeysAdded} keys added · ${data.foreignKeysRemoved} removed · ${data.tables.length} endpoints · ${data.pairs} directed pairs`,
    )
    if (!data.relations.length)
      summary.push('No foreign key changes. Review columns and table names in the evidence file.')
  } else if (data.kind === 'catalog') {
    const er = erDiagram(data.tables, data.relations)
    files.set('schema.mmd', er.text)
    files.set('identifiers.json', pretty(er.index))
    title = 'Schema inventory'
    intro = 'Check references against the saved database catalog.'
    summary.push(data.tables.length + ' tables · ' + data.relations.length + ' foreign keys')
  } else {
    title = 'Which joins are tested?'
    intro =
      'Inspect field checks and model inputs separately. A passing relationship test alone cannot establish database enforcement.'
    summary.push(
      ['model', 'source', 'seed']
        .map((k) => count(data.tables.filter((t) => t.kind === k).length, k))
        .join(' · '),
      ['relationship test', 'feeds', 'declared constraint']
        .map((k) =>
          count(data.relations.filter((e) => e.kind === k).length, k === 'feeds' ? 'input' : k),
        )
        .join(' · '),
    )
  }
  const pages = await sheets(groups, files, values.previous)
  files.set('evidence.json', pretty(data))
  files.set('index.html', page({ title, intro, summary, pages, warnings, more: appendix(data) }))
  await publish(destination ?? second, files)
  console.log([title, ...summary, pages.length + ' sheets', warnings.length + ' unresolved'].join('\n'))
}
run().catch(fail)
