import { test } from 'node:test'
import assert from 'node:assert/strict'
import { createHash } from 'node:crypto'
import { mkdtemp, readFile, readdir, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { stageDesktop } from '../obsidian/installer.mjs'

async function fixture(t) {
  const path = await mkdtemp(join(tmpdir(), 'My Notes '))
  t.after(() => rm(path, { recursive: true, force: true }))
  const manifest = JSON.parse(await readFile(new URL('../obsidian/manifest.json', import.meta.url)))
  await writeFile(join(path, 'manifest.json'), JSON.stringify(manifest))
  await writeFile(join(path, 'main.js'), 'module.exports = {}')
  await writeFile(join(path, 'styles.css'), '/* local styles */')
  await writeFile(join(path, 'data.json'), '{"private":true}')
  return { path, manifest, output: join(path, 'install') }
}

test('The desktop install has one folder, three checked files and no settings', async (t) => {
  const { path, manifest, output } = await fixture(t)
  const versions = JSON.parse(await readFile(new URL('../obsidian/versions.json', import.meta.url)))
  assert.match(manifest.version, /^\d+\.\d+\.\d+$/)
  assert.equal(versions[manifest.version], manifest.minAppVersion)
  await stageDesktop(path, output)
  const names = ['main.js', 'manifest.json', 'styles.css']
  assert.deepEqual((await readdir(output)).sort(), ['SHA256SUMS', 'iso-topology'])
  assert.deepEqual((await readdir(join(output, 'iso-topology'))).sort(), names)
  const sums = await readFile(join(output, 'SHA256SUMS'), 'utf8')
  for (const name of names) {
    const bytes = await readFile(join(path, name))
    assert.deepEqual(await readFile(join(output, 'iso-topology', name)), bytes)
    assert.ok(sums.includes(createHash('sha256').update(bytes).digest('hex') + '  iso-topology/' + name + '\n'))
  }
  await writeFile(join(output, 'iso-topology/main.js'), 'existing')
  await assert.rejects(stageDesktop(path, output), { code: 'EEXIST' })
  assert.equal(await readFile(join(output, 'iso-topology/main.js'), 'utf8'), 'existing')
})

test('A reader, incomplete script or unexpected plugin ID cannot produce a desktop install', async (t) => {
  const { path, manifest, output } = await fixture(t)
  for (const changed of [{ isDesktopOnly: false }, { id: '../other' }]) {
    await writeFile(join(path, 'manifest.json'), JSON.stringify({ ...manifest, ...changed }))
    await assert.rejects(stageDesktop(path, output), /desktop plugin/)
  }
  await writeFile(join(path, 'main.js'), '')
  await assert.rejects(stageDesktop(path, output), /Empty file/)
  await assert.rejects(readdir(output), { code: 'ENOENT' })
})
