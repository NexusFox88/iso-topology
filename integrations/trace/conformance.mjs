// Takes an existing checkout of the public fixture directory. Never downloads
// inputs or emits service names, endpoints, span IDs or attributes.
import { readFile, mkdtemp, rm } from 'node:fs/promises'
import { execFileSync } from 'node:child_process'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import assert from 'node:assert/strict'
import { fileURLToPath } from 'node:url'
import { analyze, mergeBy } from './hops.js'
const dir = process.argv[2]
if (!dir) throw Error('Supply the Jaeger synced/fixtures directory.')
const load = async (f) => JSON.parse(await readFile(join(dir, f), 'utf8'))
const tmp = await mkdtemp(join(tmpdir(), 'isotopo-jaeger-'))
try {
  for (const id of [
    'F01-chain',
    'F02-boundaries',
    'F03-synthetic-nodes',
    'F04-synthetic-names',
    'F05-merging',
    'F06-statistics',
  ]) {
    const expected = await load(id + '.expected.json')
    const data = await load(id + '.otlp.json')
    const got = analyze(data, { mode: 'jaeger' })
    assert.equal(got.nodes.length, expected.nodes.length)
    if (expected.links)
      assert.deepEqual(
        got.links,
        expected.links.map((l) => ({ from: l.caller[0], to: l.callee[0], hops: l.hops })),
      )
    for (const [name, rows] of Object.entries(expected.graphs || {})) {
      const fields = ['service']
      if (name.includes('instance')) fields.push('instance')
      if (name.includes('endpoint')) fields.push('endpoint')
      assert.deepEqual(mergeBy(got.nodes, fields), rows)
    }
    console.log(
      id,
      '· verified',
      got.links.length,
      'pairs and',
      Object.keys(expected.graphs || {}).length,
      'graphs',
    )
    for (const mode of ['observed', 'jaeger']) {
      const result = execFileSync(process.execPath, [
        fileURLToPath(new URL('./cli.mjs', import.meta.url)),
        join(dir, id + '.otlp.json'),
        join(tmp, id + mode),
        '--mode',
        mode,
      ])
      console.log(result.toString().trim())
    }
  }
} finally {
  await rm(tmp, { recursive: true, force: true })
}
