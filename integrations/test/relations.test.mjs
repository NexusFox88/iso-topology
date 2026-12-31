import test from 'node:test'
import assert from 'node:assert/strict'
import { join } from 'node:path'
import { mkdtemp, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { execFileSync } from 'node:child_process'
import { compare, snapshot } from '../relations/schema.mjs'
import { lineage } from '../relations/dbt.mjs'
import { json } from '../plates/io.mjs'
import { erDiagram } from '../relations/mermaid.mjs'
const read = (key) => json(new URL('../relations/examples/' + key + '.json', import.meta.url))
const [a, b, m, j] = await Promise.all(['base', 'next', 'manifest', 'output'].map(read))
const fixture = () => ({ ...structuredClone(a), id: b.id, prevId: a.id })
const fk = (d) => Object.values(d.tables.payments.foreignKeys)[0]
test('different action, target or column order replaces exactly one key', () => {
  for (const d of [b, fixture(), fixture()]) {
    if (d !== b) {
      assert.equal(compare(a, d).relations.length, 0)
      fk(d).columnsFrom.reverse()
      assert.equal(compare(a, d).relations.length, 2)
      fk(d).columnsFrom.reverse()
      fk(d).onDelete = 'SET NULL'
    }
    const impact = compare(a, d)
    assert.equal(impact.netColumns, 0)
    assert.deepEqual(
      impact.relations.map((r) => r.change),
      ['removed', 'added'],
    )
  }
  const d = fixture()
  fk(d).columnsTo.pop()
  assert.throws(() => compare(a, d), /counts/)
})
test('no causal claim for chain gaps or unknown versions. Schemas distinguish identical names', () => {
  const d = fixture()
  d.prevId = 'missing'
  assert.equal(compare(a, d).kind, 'independent')
  d.version = '100'
  assert.equal(compare(a, d).after.unknownVersion, true)
  assert.throws(() => snapshot(d), /Cannot infer/)
  d.version = '7'
  d.dialect = 'postgresql'
  d.tables.copy = { ...d.tables.tenants, schema: 'billing' }
  fk(d).schemaTo = 'billing'
  const pg = snapshot(d)
  assert.equal(pg.tables.size, 4)
  assert.equal(pg.tables.get([...pg.edges.values()][0].to).schema, 'billing')
})
test('dbterd results must match the build, fields and relationship tests', () => {
  const x = lineage(m, j)
  assert.deepEqual(
    x.relations.map((e) => e.kind),
    ['feeds', 'relationship test'],
  )
  const changed = structuredClone(j)
  changed.edges[0].to_columns = ['bogus']
  assert.throws(() => lineage(m, changed), /does not match/)
  changed.metadata.generated_at = 'old'
  assert.throws(() => lineage(m, changed), /mismatch/)
  const missing = lineage(m, { ...j, edges: [] })
  assert.deepEqual(missing.relations, x.relations.slice(0, 1))
  assert.equal(missing.warnings.length, 1)
})
test('Mermaid ER identifiers cannot inject diagram actions', () => {
  const input = 'x\nclick bad "link"'
  const { text, index } = erDiagram([{ id: '1', name: input, columns: [input] }], [])
  assert.doesNotMatch(text, /click/)
  assert.equal(index.T1.table, input)
})
test(
  'rendered schema review keeps Studio positions, preserves inputs and refuses an existing output',
  { skip: !process.env.ISOTOPO_BINARY },
  async () => {
    const dir = await mkdtemp(join(tmpdir(), 'fk-test-'))
    try {
      const flags = {
        cwd: join(import.meta.dirname, '../relations'),
        env: { ...process.env, ISOTOPO: process.env.ISOTOPO_BINARY },
        stdio: 'pipe',
      }
      const cli = (...args) =>
        execFileSync(
          process.execPath,
          ['cli.mjs', 'drizzle', 'examples/base.json', 'examples/next.json', ...args],
          flags,
        )
      const first = join(dir, 'a'),
        second = join(dir, 'b')
      cli(first)
      const path = 'columns-1.isotopo.json'
      const proj = await json(join(first, path))
      const src = JSON.parse(proj.source)
      const x = (src.nodes.scene.parts[0].offset.wx += 9)
      proj.source = JSON.stringify(src)
      await writeFile(join(first, path), JSON.stringify(proj))
      cli(second, '--previous', first)
      assert.equal(JSON.parse((await json(join(second, path))).source).nodes.scene.parts[0].offset.wx, x)
      assert.deepEqual(
        await json(join(first, 'evidence.json')),
        await json(join(second, 'evidence.json')),
      )
      assert.throws(() => cli(second))
      assert.deepEqual(await read('next'), b)
    } finally {
      await rm(dir, { recursive: true, force: true })
    }
  },
)
