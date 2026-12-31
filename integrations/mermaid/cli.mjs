#!/usr/bin/env node
import { parseArgs } from 'node:util'
import { createHash } from 'node:crypto'
import { parse, project, checkPorts } from './architecture.mjs'
import { json, text, pretty, stable, render, publish, fail } from '../plates/io.mjs'
import { page } from '../plates/html.mjs'
async function run() {
  const { values, positionals } = parseArgs({
    allowPositionals: true,
    options: { previous: { type: 'string' }, icons: { type: 'string' } },
  })
  if (positionals.length !== 2)
    throw Error(
      'node cli.mjs source.mmd new-report [--previous diagram.isotopo.json] [--icons icons.json]',
    )
  const [path, out] = positionals,
    input = await text(path),
    model = parse(input)
  const icons = await json(values.icons ?? new URL('icons.json', import.meta.url))
  const { warnings, project: copy } = project(
    model,
    icons,
    values.previous ? await json(values.previous) : null,
  )
  const files = new Map()
  await render(files, 'diagram', copy)
  for (const view of ['top', 'iso']) checkPorts(files.get('diagram-' + view + '.svg'), view, model)
  const ids = Object.fromEntries([...model.groups, ...model.services].map((n) => [n.id, stable(n.id)]))
  const sha256 = createHash('sha256').update(input).digest('hex')
  files.set('evidence.json', pretty({ version: 1, sha256, ids, ...model, warnings }))
  files.set(
    'index.html',
    page({
      title: 'Architecture review',
      intro:
        'Open the plan to check ports. Keep the Mermaid file as the source when you edit the layout.',
      warnings,
      summary: [
        model.groups.length +
          ' groups · ' +
          model.services.length +
          ' services and junctions · ' +
          model.edges.length +
          ' links',
      ],
      pages: [
        {
          key: 'diagram',
          title: 'Service connections',
          projection: 'iso',
          hint: 'Each entry refers to a source line. L and R map to left and right. T and B map to back and front.',
          rows: model.edges.map((e) => ({
            id: e.id,
            from: e.from + ':' + e.start,
            to: e.to + ':' + e.end,
            undirected: !e.directed, tag: e.directed ? 'Directed' : 'Undirected',
            note: 'Line ' + e.line,
          })),
        },
      ],
    }),
  )
  await publish(out, files)
  console.log(model.groups.length, model.services.length, model.edges.length, warnings.length)
}
run().catch(fail)
