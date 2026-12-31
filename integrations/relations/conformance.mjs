import assert from 'node:assert/strict'
import { json } from '../plates/io.mjs'
import { snapshot, compare } from './schema.mjs'
import { lineage } from './dbt.mjs'

const [mode, ...inputs] = process.argv.slice(2)
const [a, b, c] = await Promise.all(inputs.map(json))
if (mode === 'drizzle') {
  const d = compare(a, b)
  assert.deepEqual(
    [
      d.before.tables,
      d.after.tables,
      d.tablesAdded.length,
      d.netColumns,
      d.foreignKeysAdded,
      d.foreignKeysRemoved,
      d.tables.length,
      d.pairs,
    ],
    [74, 77, 3, 47, 11, 0, 6, 8],
  )
  const byId = (id) => d.tables.find((t) => t.id === id).name
  const roles = d.relations.filter((e) => byId(e.from) === 'escalation_run' && byId(e.to) === 'user')
  assert.deepEqual(roles.map((r) => r.left[0]).sort(), ['acknowledged_by', 'canceled_by', 'resolved_by'])
  assert.ok(roles.every((r) => r.right[0] === 'id'))
  const pg = snapshot(c)
  assert.deepEqual([pg.tables.size, pg.edges.size], [43, 84])
  console.log(
    'OpenStatus +3 tables, +47 columns, +11 keys, 6 endpoints, 8 pairs. Midday 43 tables and 84 keys.',
  )
} else if (mode === 'dbt') {
  const observed = lineage(a, b)
  assert.deepEqual(observed, lineage(a, c))
  assert.deepEqual(
    ['model', 'source', 'seed'].map((k) => observed.tables.filter((t) => t.kind === k).length),
    [13, 6, 6],
  )
  assert.deepEqual(
    ['feeds', 'relationship test'].map((k) => observed.relations.filter((e) => e.kind === k).length),
    [17, 3],
  )
  assert.equal(observed.warnings.length, 0)
  const cut = b.edges.pop()
  delete a.nodes[cut.id]
  assert.deepEqual(
    lineage(a, b).relations,
    observed.relations.filter((r) => r.origin !== cut.id),
  )
  console.log(
    'Jaffle Shop 13 models, 6 sources, 6 seeds, 17 inputs and 3 checks. Removed one check in isolation.',
  )
} else
  throw Error('Pass drizzle and three snapshots or dbt and the manifest, result and upstream reference.')
