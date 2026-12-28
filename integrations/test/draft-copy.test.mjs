import { test } from 'node:test'
import assert from 'node:assert/strict'
import { mkdtemp, mkdir, readFile, readdir, realpath, rm, symlink, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { tmpdir } from 'node:os'
import { saveDraftCopy } from '../obsidian/draft-copy.mjs'

async function office(t) {
  const tmp = await realpath(await mkdtemp(join(tmpdir(), 'office-')))
  t.after(() => rm(tmp, { recursive: true, force: true }))
  const root = join(tmp, 'Vault')
  await mkdir(join(root, '机房'), { recursive: true })
  const project = '机房/Office A.isotopo.json'
  await writeFile(join(root, project), 'current')
  return { root, project }
}

test('Two overlapping recovery requests preserve the shared project and every earlier draft', async (t) => {
  const { root, project } = await office(t)
  const existing = '机房/Office A-draft.isotopo.json'
  await writeFile(join(root, existing), 'previous')
  const sources = ['{"label":"机房 A"}\r\n', '{"label":"机房 B"}\n']
  const copies = await Promise.all(sources.map((s) => saveDraftCopy(root, project, s)))
  assert.deepEqual([...copies].sort(), [
    '机房/Office A-draft-2.isotopo.json',
    '机房/Office A-draft-3.isotopo.json',
  ])
  for (const [i, copy] of copies.entries())
    assert.equal(await readFile(join(root, copy), 'utf8'), sources[i])
  assert.equal(await readFile(join(root, existing), 'utf8'), 'previous')
  assert.equal(await readFile(join(root, project), 'utf8'), 'current')
})

test('Recovery stays in the original vault directory', async (t) => {
  const { root, project } = await office(t)
  for (const name of [
    '../outside.isotopo.json', '.obsidian/settings.isotopo.json', 'other.md',
    'x\\outside.isotopo.json', 'C:/office.isotopo.json', '/office.isotopo.json', 'a/../' + project,
  ])
    await assert.rejects(saveDraftCopy(root, name, '{}'))
  await assert.rejects(saveDraftCopy(root, project, '测'.repeat(800000)), /2 MiB/)
  assert.deepEqual(await readdir(root), ['机房'])
  assert.deepEqual(await readdir(join(root, '机房')), ['Office A.isotopo.json'])
})

test('A replaced folder or linked output cannot redirect recovery', async (t) => {
  const { root, project } = await office(t)
  const other = join(root, '..', 'outside')
  await mkdir(other)
  await symlink(other, join(root, 'alias'), 'junction')
  await assert.rejects(saveDraftCopy(root, 'alias/Office.isotopo.json', '{}'))
  const occupied = join(root, '机房/Office A-draft.isotopo.json')
  if (process.platform === 'win32') await writeFile(occupied, 'occupied')
  else await symlink(join(other, 'missing'), occupied)
  const result = await saveDraftCopy(root, project, '{}')
  assert.equal(result, '机房/Office A-draft-2.isotopo.json')
  assert.deepEqual(await readdir(other), [])
})

test('When all names are taken, a retry after freeing one name saves the same draft', async (t) => {
  const { root, project } = await office(t)
  const paths = Array.from({ length: 100 }, (_, i) =>
    project.replace('.isotopo.json', '-draft' + (i ? '-' + (i + 1) : '') + '.isotopo.json')
  )
  await Promise.all(paths.map((p) => writeFile(join(root, p), 'previous')))
  await assert.rejects(saveDraftCopy(root, project, 'new'), /100 draft names/)
  for (const p of paths) assert.equal(await readFile(join(root, p), 'utf8'), 'previous')
  await rm(join(root, paths[73]))
  assert.equal(await saveDraftCopy(root, project, 'new'), paths[73])
  assert.equal(await readFile(join(root, paths[73]), 'utf8'), 'new')
  assert.equal(await readFile(join(root, project), 'utf8'), 'current')
})
