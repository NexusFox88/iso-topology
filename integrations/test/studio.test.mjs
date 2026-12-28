import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { runInNewContext } from 'node:vm'

// Execute the native Studio assets without a DOM, storage, fetch or a server.
const load = name => readFileSync(new URL('../../studio/' + name, import.meta.url), 'utf8')
const { createStudioBinding, studioHTTPFile, studioDraftStore } = runInNewContext(
  [load('file-binding.js'), load('host.js'), '({createStudioBinding,studioHTTPFile,studioDraftStore})'].join('\n'),
)
const initial = { source: 'before', layout: 'null', tag: '"1"' }
const auto = { blocked: () => false, canSave: () => true, onWrite() {} }

test('Studio acknowledges the submitted revision and keeps edits typed during save', async () => {
  const editor = { source: 'first', layout: 'null', revision: 1 }
  const saves = []
  let finish
  const binding = createStudioBinding({
    write(value, tag) {
      saves.push([value.source, tag])
      return new Promise(resolve => { finish = resolve })
    },
  }, initial, () => editor)
  const writing = binding.sync(auto)
  editor.source = 'second'
  assert.equal(await binding.sync({ ...auto, force: true }), undefined)
  finish({ layout: 'null', tag: '"2"' })
  await writing
  assert.equal(binding.baseline.source, 'first')
  assert.equal(binding.dirty, true)
  const again = binding.sync(auto)
  finish({ layout: 'null', tag: '"3"' })
  await again
  assert.equal(binding.dirty, false)
  assert.deepEqual(saves, [['first', '"1"'], ['second', '"2"']])
})

test('Studio discards a delayed poll and its tag after undo, a layout edit or detachment', async () => {
  const editor = { ...initial, revision: 0 }
  let detached = false
  let answer
  const binding = createStudioBinding({
    read: () => new Promise(resolve => { answer = resolve }),
  }, initial, () => editor)
  for (const change of [
    () => editor.revision++,
    () => { editor.layout = '{"x":2}' },
    () => { detached = true },
  ]) {
    editor.layout = 'null'
    const poll = binding.sync({ ...auto, blocked: () => detached })
    change()
    answer({ ...initial, source: 'external', tag: '"99"' })
    assert.equal(await poll, undefined)
    assert.equal(binding.baseline.tag, initial.tag)
    assert.equal(binding.baseline.source, 'before')
  }
})

test('Studio keeps conditional writes and blocks retry after a conflict', async () => {
  const requests = []
  const file = studioHTTPFile(async (url, options) => {
    requests.push([url, options])
    return new Response('File changed', { status: 412, headers: { ETag: '"2"' } })
  }, 'yaml', false)
  const editor = { ...initial, source: '# 本地\r\nnodes: []\r\n' }
  const binding = createStudioBinding(file, initial, () => editor)
  assert.equal((await binding.sync(auto)).error, 'File changed')
  assert.equal(binding.conflict, true)
  assert.equal(binding.dirty, true)
  assert.equal(await binding.sync({ ...auto, force: true }), undefined)
  assert.equal(requests.length, 1)
  const [[path, options]] = requests
  assert.equal(path, '/api/save?format=yaml')
  assert.equal(options.method, 'POST')
  assert.equal(options.headers['If-Match'], initial.tag)
  assert.equal(options.body, editor.source)
})

test('Studio sends a layout-only change, never acknowledges an incomplete reply and can retry', async () => {
  const editor = { ...initial, layout: '{"version":1}' }
  const calls = []
  const file = studioHTTPFile(async (url, options) => {
    calls.push([url, options])
    return Response.json(calls.length === 1 ? {} : { layout_state: { version: 1 } }, {
      headers: { ETag: '"2"' },
    })
  }, 'yaml', true)
  const binding = createStudioBinding(file, initial, () => editor)
  await binding.sync({ ...auto, canSave: () => false })
  assert.equal(calls.length, 0)
  await assert.rejects(binding.sync(auto), /Missing project layout/)
  assert.equal(binding.baseline.tag, initial.tag)
  assert.equal(binding.busy, false)
  assert.equal(binding.dirty, true)
  await binding.sync(auto)
  assert.equal(binding.baseline.tag, '"2"')
  assert.equal(binding.dirty, false)
  assert.equal(calls.length, 2)
  for (const [, options] of calls) {
    assert.equal(options.headers['Content-Type'], 'application/json')
    assert.deepEqual(JSON.parse(options.body), {
      source: 'before', previous: { version: 1 }, reflow: false,
    })
  }
})

test('Studio permits legacy saves without tags and keeps recovery separate from the file', async () => {
  const file = studioHTTPFile(async (url, options) => {
    if (url === '/api/source') return new Response('new file')
    assert.equal(options.headers['If-Match'], undefined)
    assert.equal(options.body, 'new file')
    return Response.json({ ok: true })
  }, 'json', false)
  const state = await file.read(null)
  assert.equal(state.source, 'new file')
  await file.write(state, state.tag)
  const unavailable = studioDraftStore('test', false, () => { throw Error('Storage denied') })
  unavailable.write('draft')
  assert.equal(unavailable.read(), null)
  unavailable.clear()
  const data = new Map()
  const recovery = studioDraftStore('test', true, () => ({
    getItem: key => data.get(key),
    setItem: (key, value) => data.set(key, value),
    removeItem: key => data.delete(key),
  }))
  recovery.write({ source: 'draft', layout_state: { version: 1 } })
  assert.equal(recovery.read().source, 'draft')
  recovery.clear()
  assert.equal(data.size, 0)
})

test('Studio rejects malformed project layouts and honours 412 even if its body is lost', async () => {
  const file = studioHTTPFile(async url => {
    if (url === '/api/source') return Response.json({ source: 'bad', layout_state: [] })
    return { ok: false, status: 412, async text() { throw Error('disconnected') } }
  }, 'yaml', true)
  await assert.rejects(file.read(), /Missing project layout/)
  const binding = createStudioBinding(file, initial, () => ({ ...initial, source: 'draft' }))
  assert.equal((await binding.sync(auto)).error, 'HTTP 412')
  assert.equal(binding.conflict, true)
  assert.equal(binding.dirty, true)
})

test('Studio keeps disk line endings across clean polls, layout saves and external changes', async () => {
  const source = '# header\r\nname: first\r\n'
  const editor = { source: source.replaceAll('\r\n', '\n'), layout: 'null', revision: 0 }
  let disk = { ...initial, source }
  const writes = []
  const binding = createStudioBinding({
    read: async () => disk,
    async write(sent, tag) {
      writes.push([sent.source, tag])
      return { layout: sent.layout, tag: '"2"' }
    },
  }, disk, () => editor)
  assert.equal(binding.dirty, false)
  for (let i = 0; i < 3; i++) assert.equal((await binding.sync(auto)).changed, false)
  assert.equal(writes.length, 0)
  editor.layout = '{"version":1}'
  await binding.sync(auto)
  assert.deepEqual(writes, [[source, '"1"']])
  editor.source += '# 本地\n'
  await binding.sync(auto)
  assert.deepEqual(writes[1], [source + '# 本地\r\n', '"2"'])
  assert.equal(binding.dirty, false)
  disk = { ...editor, tag: '"3"' }
  assert.equal((await binding.sync(auto)).changed, false)
  editor.source += '# more\n'
  await binding.sync(auto)
  assert.deepEqual(writes[2], [editor.source, '"3"'])
})

test('Studio retains untouched separators in mixed files and ignores stale line-ending changes', async () => {
  const source = '\r\none\r\ntwo\nthree\rfour'
  const editor = { source: '\none\ntwo\nthree\nfour', layout: 'null', revision: 0 }
  let resolve
  const binding = createStudioBinding({
    read: () => new Promise(done => { resolve = done }),
  }, { ...initial, source }, () => editor)
  const read = binding.sync(auto)
  editor.revision++
  resolve({ ...initial, source: editor.source })
  assert.equal(await read, undefined)
  assert.equal(binding.sourceForDisk(editor.source), source)
  assert.equal(binding.sourceForDisk('\none\nedit\nthree\nfour'), '\r\none\r\nedit\nthree\rfour')
  assert.equal(binding.sourceForDisk('\none\ninsert\ntwo\nthree\nfour'), '\r\none\r\ninsert\ntwo\nthree\rfour')
  assert.equal(binding.sourceForDisk('\none\nthree\nfour'), '\r\none\r\nthree\rfour')
})
