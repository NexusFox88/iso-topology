import { createHash } from 'node:crypto'
import { readFile, writeFile } from 'node:fs/promises'
import { createNativeEngine } from '../sdk/node.js'

// Run as part of the publication job, never from an HTTP request.
const [ref, uid, before, after, output] = process.argv.slice(2)
if (!output || !ref.includes(':') || !uid) {
  throw Error('Expected entity-ref uid before.isotopo.json after.isotopo.json new-snapshot.json')
}
const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
try {
  const project = await readFile(after, 'utf8')
  const current = engine.open(project)
  const previous = engine.open(await readFile(before, 'utf8'))
  const review = await engine.review(previous, current)
  const plan = await engine.render(current, { projection: 'top' })
  const iso = await engine.render(current, { projection: 'iso' })
  const old = await engine.render(previous, { projection: 'top' })
  function describe(view, field, action) {
    const name = id => view.labels?.[id] || id
    const lines = (review.nodes?.[field] ?? []).map(id => ({ action, title: name(id), detail: id }))
    for (const { from, to } of review.connections?.[field] ?? []) {
      const edge = view.connections.find(e => e.fromRef === from && e.toRef === to)
      const title = edge ? name(edge.from) + ' → ' + name(edge.to) : from + ' → ' + to
      const label = edge?.label ? edge.label + ' · ' : ''
      lines.push({ action, title: label + title, detail: from + ' → ' + to })
    }
    return lines
  }
  const snapshot = {
    ref, uid, project,
    revision: createHash('sha256').update(project).digest('hex'),
    plan: Buffer.from(plan.svg).toString('base64'),
    iso: Buffer.from(iso.svg).toString('base64'),
    changes: [...describe(old, 'removed', 'Removed'), ...describe(plan, 'added', 'Added')],
  }
  await writeFile(output, JSON.stringify(snapshot), { mode: 0o600, flag: 'wx' })
} finally {
  engine.dispose()
}
