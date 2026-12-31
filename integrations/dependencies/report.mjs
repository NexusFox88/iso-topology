import { page, esc } from '../plates/html.mjs'
import { sheets } from '../plates/rows.mjs'
import { stable, pretty, publish } from '../plates/io.mjs'
const ident = (e) => stable(e.from, e.to, e.kind)
export function compare(before, next) {
  const previous = new Map(before.edges.map((e) => [ident(e), e]))
  const current = new Map(next.edges.map((e) => [ident(e), e]))
  const delta = []
  for (const [id, e] of current) if (!previous.has(id)) delta.push({ ...e, id, status: 'added' })
  for (const [id, e] of previous) if (!current.has(id)) delta.push({ ...e, id, status: 'removed' })
  const direct = new Set(delta.flatMap((e) => [e.from, e.to]))
  const affected = new Set(direct)
  for (let n = -1; n !== affected.size; ) {
    n = affected.size
    for (const e of [...before.edges, ...next.edges])
      if (affected.has(e.to) && e.kind !== 'calls') affected.add(e.from)
  }
  const byId = (graph) => new Map((graph.resources || graph.nodes).map((v) => [v.address || v.id, v]))
  const a = byId(before),
    b = byId(next)
  const inventoryChanges = []
  for (const id of new Set([...a.keys(), ...b.keys()]))
    if (!a.has(id) || !b.has(id) || JSON.stringify(a.get(id)) !== JSON.stringify(b.get(id)))
      inventoryChanges.push({ id, status: a.has(id) ? (b.has(id) ? 'changed' : 'removed') : 'added' })
  return { delta, affected: [...affected], inventoryChanges }
}
export function mermaid(data) {
  const label = (s) =>
    Array.from(s, (c) => (/[a-z0-9 ._-]/i.test(c) ? c : '#' + c.codePointAt(0) + ';')).join('')
  const text = ['flowchart LR']
  const groups = Map.groupBy(data.nodes, (n) => n.module)
  for (const [module, nodes] of groups) {
    text.push(`  subgraph g${stable(module)}["${label(module)}"]`)
    for (const n of nodes) text.push(`    ${stable(n.id)}["${label(n.name)}"]`)
    text.push('  end')
  }
  for (const e of data.edges) text.push(`  ${stable(e.from)} -->|${e.kind}| ${stable(e.to)}`)
  return text.join('\n') + '\n'
}
export async function report(target, title, intro, data, previous = null, extra = new Map()) {
  const files = new Map(extra)
  const findings = previous ? compare(previous, data) : null
  const lookup = new Map([...(previous?.nodes || []), ...data.nodes].map((n) => [n.id, n]))
  const rows = (findings?.delta || data.edges).map((e) => ({
    id: ident(e),
    from: lookup.get(e.from).name,
    to: lookup.get(e.to).name,
    tag: e.kind,
    status: e.status ?? 'active',
    note: (e.status || '') + ' ' + e.from + ' → ' + e.to,
  }))
  const warnings = [...data.warnings, ...(previous?.warnings ?? []).map((s) => 'Baseline · ' + s)]
  const groups = []
  for (let i = 0; i < rows.length; i += 200)
    groups.push({
      slug: 'set-' + i,
      title: previous ? 'Changed dependencies' : 'Dependencies',
      hint: 'Read from left to right. Check full addresses beside each drawing.',
      rows: rows.slice(i, i + 200),
    })
  const pages = await sheets(groups, files)
  const items = data.resources ?? data.nodes
  const sections = [
    ['Inventory', items.map((x) => x.address || x.id)],
    [
      'Matrix axes',
      data.nodes.flatMap((x) =>
        (x.axes ?? []).map((a) => x.id + ' · ' + a.axis + ' × ' + (a.size ?? '?')),
      ),
    ],
    [
      'Execution',
      data.execution?.states.map(
        (s) =>
          s.path +
          ' · ' +
          s.conclusion +
          ' · job ' +
          s.id +
          ' / run ' +
          data.execution.run +
          ' attempt ' +
          data.execution.attempt,
      ),
    ],
    ['Review these declarations', findings?.affected],
    ['Inventory changes', findings?.inventoryChanges.map((x) => x.status + ' · ' + x.id)],
  ]
  const more =
    '<nav><a href="dependencies.mmd">Mermaid source</a></nav>' +
    sections
      .filter(([, a]) => a?.length)
      .map(
        ([k, a]) =>
          `<details><summary>${k} · ${a.length}</summary>${a.map((v) => '<small>' + esc(v) + '</small>').join('')}</details>`,
      )
      .join('')
  files.set('dependencies.mmd', mermaid(data))
  files.set('evidence.json', pretty({ ...data, findings }))
  files.set(
    'index.html',
    page({
      title,
      intro,
      pages,
      summary: [
        items.length + ' inventory entries · ' + data.edges.length + ' dependencies',
        ...(findings
          ? [rows.length + ' changed links · ' + findings.inventoryChanges.length + ' inventory changes']
          : []),
      ],
      warnings,
      more,
    }),
  )
  await publish(target, files)
}
