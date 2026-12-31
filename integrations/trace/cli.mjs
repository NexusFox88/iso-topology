#!/usr/bin/env node
import { readFile, stat, mkdir, writeFile, rm, mkdtemp } from 'node:fs/promises'
import { join } from 'node:path'
import { tmpdir } from 'node:os'
import { execFileSync } from 'node:child_process'
import { parseArgs } from 'node:util'
import { traceChoices, selectTrace } from './input.js'
import { analyze } from './hops.js'
import { laneProject, projectEvidence } from './share.js'
import { page } from './report.js'

async function json(file) {
  if ((await stat(file)).size > 16777216) throw Error('Limit each file to 16 MiB.')
  try {
    return JSON.parse(await readFile(file, 'utf8'))
  } catch {
    throw Error('Invalid JSON file. Use a single OTLP export or a Jaeger v3 result.')
  }
}
async function run() {
  const { values, positionals } = parseArgs({
    allowPositionals: true,
    options: {
      out: { type: 'string' },
      list: { type: 'boolean' },
      trace: { type: 'string' },
      mode: { type: 'string', default: 'observed' },
      aliases: { type: 'string' },
    },
  })
  if (Number(process.versions.node.split('.')[0]) < 22) throw Error('Install Node.js 22 or newer.')
  if (values.list && (values.out != null || values.trace != null || values.aliases != null))
    throw Error('Use --list alone, then select a request with --trace N.')
  if (values.out != null) positionals.push(values.out)
  if (positionals.length !== (values.list ? 1 : 2))
    throw Error('Supply one trace file and --out <new-directory>, or use --list.')
  const [input, out] = positionals
  const raw = await json(input)
  const choices = traceChoices(raw)
  if (values.list) {
    console.log(JSON.stringify(choices.map(({ spans, errors }, i) => ({ trace: i + 1, spans, errors }))))
    return
  }
  const selected = selectTrace(choices, values.trace)
  const data = projectEvidence(
    analyze(raw, { mode: values.mode, trace: values.trace ?? 1 }),
    values.aliases ? await json(values.aliases) : {},
  )
  if (choices.length > 1) {
    data.trace = Number(values.trace)
    if (Array.isArray(raw.data)) data.entry = selected.entry
  }
  const tmp = await mkdtemp(join(tmpdir(), 'iso-trace-'))
  const files = new Map(),
    pages = []
  try {
    for (let i = 0; i < data.links.length; i += 4) {
      const name = 'sheet-' + String(1 + i / 4).padStart(2, '0')
      const project = JSON.stringify(laneProject(data.links.slice(i, i + 4)), null, 2) + '\n'
      const source = join(tmp, name + '.isotopo.json')
      await writeFile(source, project)
      files.set(name + '.isotopo.json', project)
      const sheet = { name }
      for (const projection of ['top', 'iso']) {
        const dir = join(tmp, name + '-' + projection)
        try {
          execFileSync(
            process.env.ISOTOPO || 'isotopo',
            ['render', '--report', '--no-repair', '--projection', projection, source, dir],
            { stdio: 'pipe', timeout: 45000 },
          )
        } catch (error) {
          if (error.code === 'ENOENT')
            throw Error('Install isotopo or set ISOTOPO to its executable path.')
          throw Error(
            'Could not render ' + name + ' in ' + projection + ' view. Check the local isotopo version.',
          )
        }
        const report = await json(join(dir, 'report.json'))
        if (report.defects?.length)
          throw Error(
            name +
              ' ' +
              projection +
              ' failed inspection: ' +
              report.defects.map((d) => d.kind).join(', '),
          )
        const svg = await readFile(join(dir, 'topology.svg'), 'utf8')
        sheet[projection] = svg.slice(svg.indexOf('<svg'))
        files.set(name + '-' + projection + '.svg', svg)
      }
      pages.push(sheet)
    }
    files.set('evidence.json', JSON.stringify(data, null, 2) + '\n')
    files.set('index.html', page(data, pages))
    await mkdir(out, { mode: 0o700 })
    for (const [name, text] of files) await writeFile(join(out, name), text, { flag: 'wx', mode: 0o600 })
    console.log(
      JSON.stringify({
        mode: data.mode,
        spans: data.spanCount,
        pairs: new Set(data.links.map((l) => JSON.stringify([l.from, l.to]))).size,
        groups: data.links.length,
        issues: data.issues.length,
        services: data.serviceCount,
        customLabels: data.customAliases,
        sheets: pages.length,
      }),
    )
  } finally {
    await rm(tmp, { force: true, recursive: true })
  }
}
run().catch((error) => {
  console.error(
    error.code === 'EEXIST'
      ? 'Choose a new output directory.'
      : error.code?.startsWith('ERR_PARSE_ARGS')
        ? 'Check the import options. Use --list or --out <new-directory> [--trace N].'
        : error instanceof TypeError
          ? 'Malformed trace. Check resource and span fields.'
          : error.message,
  )
  process.exitCode = 1
})
