#!/usr/bin/env node
import { json, pretty, publish, fail } from '../plates/io.mjs'
import { sheets } from '../plates/rows.mjs'
import { page } from '../plates/html.mjs'
import { load, compare, buildReport, namesFor } from './check.mjs'
import { parseArgs } from 'node:util'
async function run() {
  const { values, positionals } = parseArgs({
    allowPositionals: true,
    options: { aliases: { type: 'string' }, previous: { type: 'string' }, instance: { type: 'string' } },
  })
  if (positionals.length !== 4 || !values.instance)
    throw Error(
      'node cli.mjs before/ after/ child-id report/ --instance staging [--aliases names.json] [--previous old-report/]',
    )
  const [base, head, target, out] = positionals
  const d = compare(
    await load(base, values.instance),
    await load(head, values.instance),
    values.instance,
    target,
  )
  const names = namesFor(d, values.instance, values.aliases ? await json(values.aliases) : {})
  const review = buildReport(d, names),
    files = new Map()
  const pages = await sheets(review.groups, files, values.previous)
  files.set('index.html', page({ ...review, pages }))
  files.set('evidence.json', pretty({ ...d, aliases: names }))
  await publish(out, files)
  console.log([...review.summary, 'Unresolved observations: ' + review.warnings.length].join('\n'))
}
run().catch(fail)
