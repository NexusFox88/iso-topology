import { text, json, pretty, publish, fail } from '../plates/io.mjs'
import { sheets } from '../plates/rows.mjs'
import { page } from '../plates/html.mjs'
import { analyze } from './formats.mjs'
import { replay } from './report.mjs'
const [format, input, out, namespace] = process.argv.slice(2)
try {
  if (!out) throw Error('Use FORMAT INPUT NEW_DIRECTORY [namespace].')
  let source
  if (format === 'hubble') {
    try {
      source = {
        namespace,
        flows: (await text(input))
          .trimEnd()
          .split('\n')
          .map((s) => JSON.parse(s)),
      }
    } catch {
      throw Error('Select Hubble JSON lines, one envelope per line.')
    }
  } else source = await json(input)
  const result = analyze(format, source)
  const files = new Map([['evidence.json', pretty(result)]])
  const rows = result.events
    .filter((e) => e.from)
    .map((e) => ({
      id: e.key,
      from: e.from,
      to: e.to,
      note: e.ref + ' · ' + e.status,
      tag: e.kind,
      status: ['failed', 'dropped'].includes(e.status)
        ? 'removed'
        : e.kind === 'contains'
          ? 'active'
          : 'added',
    }))
  const pages = await sheets(
    [
      {
        slug: 'record',
        title: 'Evidence by instance',
        hint: 'Repeated names can refer to different observations. Match by ID.',
        rows,
      },
    ],
    files,
  )
  const html = page({
    title: result.title,
    intro: result.hint,
    summary: [result.events.length + ' records · ' + rows.length + ' documented relationships'],
    pages,
    warnings: result.warnings,
  })
  files.set('index.html', replay(html, result))
  await publish(out, files)
} catch (err) {
  fail(err)
}
