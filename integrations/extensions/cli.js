import { readFile, stat, writeFile } from 'node:fs/promises'
import { catalog, digest, validate, descriptor } from './catalog.js'
import { convert } from './adapter.js'

const [command, ...args] = process.argv.slice(2)
async function read(file, limit = 65536) {
  if ((await stat(file)).size > limit) throw Error('File too large')
  return readFile(file, 'utf8')
}
async function main() {
  if (command === 'example') return process.stdout.write(descriptor(args[0]))
  if (command === 'check') {
    const data = await read(args[0])
    const { id, version, license, permissions, input, output } = validate(data)
    console.log(
      JSON.stringify(
        { id, version, license, permissions, input, output, pin: digest(data) },
        null,
        2,
      ),
    )
    return
  }
  if (command === 'run' || command === 'convert') {
    let data
    if (command === 'run') {
      const local = catalog(args.shift(), JSON.parse(await read(args.shift())))
      data = JSON.stringify(await local.load(JSON.parse(await read(args.shift()))))
    } else data = await read(args.shift())
    const [file, output, layer] = args
    const raw = await read(file, 16777216)
    let input
    if (/\.ya?ml$/i.test(file)) {
      const { parseAllDocuments } = await import('yaml')
      const docs = parseAllDocuments(raw, { schema: 'core', logLevel: 'silent' })
      if (docs.some((doc) => doc.errors.length || doc.warnings.length))
        throw Error('Invalid or unsupported YAML.')
      const parsed = docs.map((doc) => doc.toJS({ maxAliasCount: 20 })).filter(Boolean)
      input = parsed.length === 1 ? parsed[0] : parsed
    } else {
      try {
        input = JSON.parse(raw)
      } catch {
        throw Error('Invalid snapshot JSON.')
      }
    }
    const graph = convert(data, input, { layer })
    await writeFile(output, JSON.stringify(graph.project, null, 2) + '\n', {
      flag: 'wx',
      mode: 0o600,
    })
    const { project, ...evidence } = graph
    console.log(JSON.stringify(evidence, null, 2))
    return
  }
  if (['install', 'inspect', 'remove', 'preview'].includes(command)) {
    const [root, trust, approval, target, next] = args
    const local = catalog(root, JSON.parse(await read(trust)))
    const record = JSON.parse(await read(approval))
    if (command === 'install') console.log(await local.install(await read(target), record))
    if (command === 'inspect') console.log(await local.load(record))
    if (command === 'remove') await local.uninstall(record.pin)
    if (command === 'preview')
      console.log(await local.preview(record, JSON.parse(await read(next)), await read(target)))
    return
  }
  throw Error('Choose example, check, convert, run, install, inspect, preview or remove.')
}
main().catch((e) => {
  console.error(e.message)
  process.exitCode = 1
})
