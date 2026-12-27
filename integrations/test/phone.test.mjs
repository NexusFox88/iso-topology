import { savePhoneViews } from '../obsidian/prepare.mjs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { mkdtemp, realpath, rm, writeFile } from 'node:fs/promises'
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { createHash } from 'node:crypto'
import { readFile } from 'node:fs/promises'
import { reference, makeViews, previewPath, readProject, readViews } from '../obsidian/phone.mjs'

test('Phone views stay in the visible vault and match a linked project', () => {
  const resolve = (src, extra) => reference('Notes/A.md', JSON.stringify({ src, ...extra }))
  const path = 'C17.isotopo.json'
  assert.equal(resolve('../' + path).project, path)
  assert.equal(resolve('./' + path).project, 'Notes/' + path)
  for (const prefix of [
    '../../',
    '../.obsidian/',
    'file://',
    '/',
    '\\\\',
    'https://a/',
    'C:/',
    '~/.././.private/',
  ])
    assert.throws(() => resolve(prefix + path))
  for (const options of [{ icons: {} }, { projection: 'flat' }, { focus: 'id' }, { extra: 1 }])
    assert.throws(() => resolve(path, options))
  assert.throws(() => reference('A.md', 'nodes: []'))
})

test('Only bounded, matching plan and isometric PNGs can be displayed together', async () => {
  const asset = (name) =>
    readFile(new URL('../../docs/assets/office-network/office-network' + name, import.meta.url))
  const project = 'Network/C17.isotopo.json'
  const bytes = await asset('.isotopo.json')
  const hash = createHash('sha256').update(bytes).digest('hex')
  const path = previewPath(project, hash)
  const file = { path, stat: {} }
  const vault = {
    getFileByPath: (p) => (p === path ? file : null),
    readBinary: async () => file.data,
  }
  const engine = {
    open: (text) => text,
    render: async (text, { projection }) => {
      assert.equal(text, bytes.toString())
      return { svg: projection }
    },
  }
  const snapshot = await makeViews(engine, bytes, async (key) =>
    (await asset(key === 'top' ? '-flat.png' : '.png')).toString('base64'),
  )
  const put = (text) => {
    file.data = new TextEncoder().encode(text).buffer
    file.stat.size = file.data.byteLength
  }
  put(snapshot)
  const views = await readViews(vault, project, hash)
  assert.equal(views.project, hash)
  assert.ok(!snapshot.includes('Build 02'))
  await assert.rejects(readViews(vault, project, hash.slice(1)), /No phone views/)
  for (const override of [
    { project: 'old' },
    { version: 2 },
    { top: views.iso },
    { isoHash: '' },
    { top: 'broken' },
  ]) {
    put(JSON.stringify({ ...views, ...override }))
    await assert.rejects(readViews(vault, project, hash), /incomplete/)
  }
  const image = await asset('.png')
  image.writeUInt32BE(65535, 16)
  await assert.rejects(
    makeViews(engine, bytes, () => image.toString('base64')),
    /incomplete/,
  )
  file.stat.size = 2097153
  vault.readBinary = async () => {
    throw Error('denied')
  }
  await assert.rejects(readProject(vault, path), /2 MiB/)
  file.stat.size = 9
  await assert.rejects(readProject(vault, path), /vault access/)
})

test('Desktop creates only new phone views, even across an edit or file collision', async (t) => {
  const root = await realpath(await mkdtemp(join(tmpdir(), 'phone-')))
  t.after(() => rm(root, { recursive: true, force: true }))
  const path = 'C17.isotopo.json'
  const files = new Map()
  const writes = []
  const put = async (path, body) => {
    await writeFile(join(root, path), body)
    const data = new TextEncoder().encode(body).buffer
    files.set(path, { path, stat: { size: data.byteLength }, data })
  }
  await put(path, 'first')
  const vault = {
    getFileByPath: (path) => files.get(path),
    readBinary: async (file) => file.data,
    adapter: { exists: async (path) => files.has(path) },
    create: async (path, body) => {
      writes.push(path)
      await put(path, body)
    },
  }
  const engine = { open: (text) => text, render: async () => ({ svg: 'example' }) }
  const plugin = { root, engine, app: { vault } }
  const png = (
    await readFile(new URL('../../docs/assets/office-network/office-network.png', import.meta.url))
  ).toString('base64')
  const save = (raster = () => png) =>
    savePhoneViews(plugin, 'Note.md', [JSON.stringify({ src: path })], raster)
  await assert.rejects(
    save(async () => {
      await put(path, 'second')
      return png
    }),
    /project changed/,
  )
  vault.adapter.exists = async () => true
  await assert.rejects(save(), /already exists/)
  assert.deepEqual(writes, [])
  vault.adapter.exists = async () => false
  assert.equal(await save(), true)
  assert.equal(await save(), false)
  assert.equal(writes.length, 1)
  assert.match(writes[0], /^iso-views-[a-f0-9]{64}\.json$/)
  await put(writes[0], 'do not overwrite')
  await assert.rejects(save(), /incomplete/)
  assert.equal(writes.length, 1)
  assert.equal(await readFile(join(root, path), 'utf8'), 'second')
})
