import { test } from 'node:test'
import assert from 'node:assert/strict'
import { mkdtemp, mkdir, readFile, readdir, realpath, rm, symlink, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { tmpdir } from 'node:os'
import { createNativeEngine } from '../sdk/node.js'
import { compareDraft, readSharedProject } from '../obsidian/recovery.mjs'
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

test('Reading the latest shared file refuses a stale identity before or during the read', async (t) => {
  const { root, project } = await office(t)
  const file = { path: project }
  let current = file
  let reads = 0
  const vault = {
    getFileByPath: () => current,
    async read(f) {
      reads++
      const source = await readFile(join(root, f.path), 'utf8')
      if (reads === 2) current = { path: project }
      return source
    },
  }
  const plugin = { root, app: { vault } }
  const latest = () => readSharedProject(plugin, file, project)
  assert.equal(await latest(), 'current')
  await assert.rejects(latest, /moved/)
  await assert.rejects(latest, /moved/)
  current = file
  await writeFile(join(root, project), 'x'.repeat(2097153))
  await assert.rejects(latest, /2 MiB/)
  await symlink(join(root, '机房'), join(root, 'alias'), 'junction')
  file.path = project.replace('机房', 'alias')
  await assert.rejects(readSharedProject(plugin, file, file.path), /moved/)
  assert.equal(reads, 2)
})

test('A two-writer comparison separates the draft rename from the shared cable move', async (t) => {
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  t.after(() => engine.dispose())
  const fixture = (name) => readFile(
    new URL('../../docs/assets/office-network/' + name + '.isotopo.json', import.meta.url), 'utf8',
  )
  const original = await fixture('before')
  const shared = await fixture('office-network')
  const draft = original.replace('Build 02', 'Build 03')
  const result = await compareDraft(engine, original, draft, shared, 'top')
  assert.deepEqual(result.draft.items.map((c) => c.detail), ['Build 02 → Build 03'])
  assert.deepEqual(result.shared.items.map((c) => c.kind), ['structure', 'structure'])
  assert.match(result.shared.items[0].title, /C17 · A08/)
  assert.match(result.shared.items[1].title, /C17 · B08/)
  const metadata = await compareDraft(engine, original, original, original + '\n', 'iso')
  assert.deepEqual(metadata.draft, { changed: false, items: [] })
  assert.deepEqual(metadata.shared, { changed: true, items: [] })
  await assert.rejects(compareDraft(engine, original, draft, shared, 'iso', AbortSignal.abort()), {
    code: 'cancelled',
  })
})
