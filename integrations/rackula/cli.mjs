#!/usr/bin/env node
import { parseArgs } from 'node:util'
import { json, text, render, publish, fail, pretty, stable } from '../plates/io.mjs'
import { page, esc } from '../plates/html.mjs'
import { equipment, readRackula, crossCheck } from './rack.mjs'
import { annotate } from './sheet.mjs'
async function run() {
  const { positionals, values } = parseArgs({
    allowPositionals: true,
    options: { mapping: { type: 'string' }, inventory: { type: 'string' } },
  })
  if (positionals.length !== 2 || Boolean(values.mapping) !== Boolean(values.inventory))
    throw Error('node cli.mjs layout.yaml new-folder [--mapping map.json --inventory inventory.json]')
  const [file, out] = positionals,
    model = readRackula(await text(file)),
    files = new Map()
  if (values.mapping)
    model.comparison = crossCheck(model, await json(values.mapping), await json(values.inventory))
  const pages = []
  for (const [i, rack] of model.racks.entries()) {
    for (const view of ['front', 'rear']) {
      const key = 'rack-' + (i + 1) + '-' + view
      await render(files, key, equipment(rack, view), ['iso'])
      const name = key + '-iso.svg'
      files.set(name, annotate(files.get(name), rack, view))
      pages.push({
        key,
        title: rack.name + ' · ' + (view === 'front' ? 'Front' : 'Rear'),
        projection: 'iso',
        isoOnly: true,
        hint: 'Check the rail labels against the rack. Half-depth devices on the opposite face appear recessed.',
        rows: rack.devices
          .filter((d) => d.depth !== 'half' || d.face === view)
          .map((d) => ({
            id: stable(rack.id, d.id, view),
            tag: d.range,
            from: d.name,
            to: d.depth + ' depth',
            undirected: true,
            note: d.id + ' · ' + d.face + ' mount',
          })),
      })
    }
  }
  const links = model.links
    .map(
      (l, i) =>
        `<li>${esc(l.name)} · ${esc(l.a.device + ' / ' + l.a.name)} — ${esc(l.b.device + ' / ' + l.b.name)} ${esc(model.comparison?.[i].status ?? '')}</li>`,
    )
    .join('')
  files.set('evidence.json', pretty(model))
  files.set(
    'index.html',
    page({
      title: 'Rack handoff',
      intro:
        'Each view follows the same recorded rail positions. Depth is categorical. Port details come from the connection list.',
      warnings: model.warnings,
      pages,
      more: `<h2>Port schedule</h2><ol>${links}</ol>`,
    }),
  )
  await publish(out, files)
  console.log(
    model.racks.length +
      ' racks · ' +
      model.links.length +
      ' cables · ' +
      model.warnings.length +
      ' unknown depths',
  )
}
run().catch(fail)
