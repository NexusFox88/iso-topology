import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import test from 'node:test'
import assert from 'node:assert/strict'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { cp, mkdtemp, readFile, readdir, rm, writeFile } from 'node:fs/promises'
import { snapshot, check } from '../attachments/snapshot.mjs'

async function workspace(t) {
  const folder = await mkdtemp(join(tmpdir(), 'diagram-attachments-'))
  t.after(() => rm(folder, { recursive: true, force: true }))
  return (name) => join(folder, name)
}
const engine = {
  open: (source) => source,
  render: (source, { projection }) => ({ svg: projection + source.slice(0, 1) }),
}
const raster = (svg) => Buffer.from('pixels-' + svg)

test('the private receipt binds both attachments to one revision without sharing the project', async (t) => {
  const path = await workspace(t)
  const previous = path('original')
  const first = await snapshot(engine, 'A-private', previous, { raster })
  const next = await snapshot(engine, 'B-private', path('changed'), { previous, raster })
  assert.equal(first.key, next.key)
  assert.notEqual(first.revision, next.revision)
  const names = await readdir(path('changed/upload'))
  assert.deepEqual(
    names.sort(),
    ['isometric', 'plan'].map((v) => 'diagram-' + first.key + '-' + v + '.png'),
  )
  for (const name of names)
    assert.doesNotMatch(await readFile(path('changed/upload/' + name), 'utf8'), /private/)
  assert.deepEqual(await check(path('changed')), next)
  await cp(path('original/upload'), path('downloads'), { recursive: true })
  assert.deepEqual(await check(previous, path('downloads')), first)
  const cli = fileURLToPath(new URL('../attachments/run.mjs', import.meta.url))
  const compare = (...args) =>
    spawnSync(process.execPath, [cli, '--check', previous, ...args], { encoding: 'utf8' })
  assert.match(compare().stderr, /Usage/)
  assert.match(compare(path('downloads')).stdout, /Both PNGs match revision/)
  await cp(path('changed/upload/' + names[0]), path('downloads/' + names[0]))
  assert.match(compare(path('downloads')).stderr, /isometric attachment differs/)
  await assert.rejects(check(previous, path('downloads')), /isometric attachment differs/)
  await assert.rejects(check(path('changed'), path('downloads')), /plan attachment differs/)
})

test('no overwrite on stale receipts, existing destinations or a failed second render', async (t) => {
  const path = await workspace(t)
  const previous = path('first')
  const first = await snapshot(engine, 'a', previous, { raster })
  await assert.rejects(snapshot(engine, 'b', previous, { raster }), { code: 'EEXIST' })
  assert.deepEqual(await check(previous), first)
  await writeFile(path('first/receipt.json'), JSON.stringify({ ...first, key: '../elsewhere' }))
  await assert.rejects(
    snapshot(engine, 'b', path('next'), { previous, raster }),
    /Invalid attachment/,
  )
  await assert.rejects(
    snapshot(engine, 'b', path('next'), {
      raster(svg) {
        if (svg.startsWith('iso')) throw Error('second view failed')
        return raster(svg)
      },
    }),
    /second view/,
  )
  assert.deepEqual(await readdir(path('.')), ['first'])
})
