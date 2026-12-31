import { cableDrawing, verifyMove } from './handoff.js'
import { rackSource } from './racks.js'
import { reportPage } from './report.js'
import { readFile, writeFile, mkdir, stat } from 'node:fs/promises'
import { join } from 'node:path'
import { parseArgs } from 'node:util'
import { createNativeEngine } from '../sdk/node.js'
import { inventory, changes } from './inventory.js'
import { project } from './project.js'
import { collect } from './snapshot.js'

const { values: args, positionals } = parseArgs({
  allowPositionals: true,
  options: Object.fromEntries(
    ['file', 'api', 'previous', 'site', 'rack', 'root', 'ticket'].map((k) => [k, { type: 'string' }]),
  ),
})
const json = (value) => JSON.stringify(value, null, 2) + '\n'
async function read(file) {
  if ((await stat(file)).size > 16 * 1024 * 1024) throw Error('Snapshot exceeds 16 MiB.')
  return JSON.parse(await readFile(file, 'utf8'))
}
async function run() {
  if (Boolean(args.file) === Boolean(args.api) || positionals.length !== 1)
    throw Error('Use --file SNAPSHOT or --api HTTPS_URL, followed by a new output directory.')
  const token = process.env.NETBOX_TOKEN
  delete process.env.NETBOX_TOKEN
  const source = args.file ? await read(args.file) : await collect(args.api, token)
  const selected = inventory(source, {
    site: args.site ? Number(args.site) : undefined,
    rack: args.rack ? Number(args.rack) : undefined,
  })
  const loadPrevious = (name) => (args.previous ? read(join(args.previous, name)) : undefined)
  const prior = await loadPrevious('inventory.json')
  const updates = prior ? changes(prior, selected) : []
  if (updates.some((edit) => edit.change === 'missing'))
    throw Error(
      'Objects disappeared. Verify permissions and terminations before starting a separate baseline.',
    )
  const files = { 'inventory.json': json(selected), 'changes.json': json(updates) }
  const ticket = args.ticket ? verifyMove(prior, selected, updates, await read(args.ticket)) : null
  if (ticket) files['ticket.json'] = json(ticket)
  files['cables.drawio'] = cableDrawing(selected)
  const report = {}
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  try {
    if (args.root !== undefined) {
      const input = rackSource(source, selected, args.root)
      const packet = await engine.network(input)
      for (const [file, body] of Object.entries(packet))
        files[file === 'index.html' ? 'racks.html' : file] = body
    }
    for (const layer of ['physical', 'logical']) {
      const file = layer + '.isotopo.json'
      files[file] = json(project(selected, layer, await loadPrevious(file)))
      for (const projection of ['top', 'iso']) {
        const name = layer + '-' + projection + '.svg'
        const result = await engine.render(engine.open(files[file]), { projection })
        files[name] = result.svg
        report[name] = {
          file,
          layer,
          projection,
          nodes: result.nodes,
          links: selected[layer].map((item) => item.key),
          issues: result.issues ?? [],
        }
      }
    }
  } finally {
    engine.dispose()
  }
  files['index.html'] = reportPage(selected, updates, report, ticket)
  files['views.json'] = json(report)
  await mkdir(positionals[0], { mode: 0o700 })
  for (const [name, text] of Object.entries(files))
    await writeFile(join(positionals[0], name), text, { flag: 'wx', mode: 0o600 })
  console.log(
    selected.devices.length +
      ' devices, ' +
      selected.physical.length +
      ' cables, ' +
      selected.logical.length +
      ' memberships, ' +
      updates.length +
      ' changes.',
  )
  for (const message of selected.warnings) console.warn(message)
}
run().catch((error) => {
  console.error(error.message)
  process.exitCode = 1
})
