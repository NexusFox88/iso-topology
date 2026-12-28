import { test } from 'node:test'
import assert from 'node:assert/strict'
import { join } from 'node:path'
import { mkdtemp, rm, writeFile, symlink } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import {
  locateFence,
  updateFence,
  allowVaultFile,
  editedProject,
  retarget,
  ProjectMoves,
} from '../obsidian/blocks.mjs'
import { loadFence } from '../sdk/fence.js'

const block = '```isotopo\n# edit\nfirst\n```'
const original = '🖧 架构\n' + block + '\nData\n' + block.replace('first', 'second') + '\n'
test('Obsidian isolates one fence and refuses stale, ambiguous or broken edits', () => {
  for (const eol of ['\n', '\r\n']) {
    const note = original.replaceAll('\n', eol)
    const src = '# edit\nfirst\n'
    const range = locateFence(note, src, 1)
    const saved = updateFence(note, note, src, range, '# edit\nnew\nnode\n')
    assert.equal(saved.text, note.replace('first', 'new' + eol + 'node'))
    assert.deepEqual(saved.next, locateFence(saved.text, saved.body, 1))
    assert.throws(() => updateFence(note + 'x', note, src, range, 'changed'))
    assert.throws(() => updateFence(note, note, src, range, '```\noutside'))
    assert.throws(() => locateFence(note + note, src))
    assert.throws(() => locateFence(note, src, 4))
    assert.throws(() => locateFence(note, 'other'))
  }
  assert.throws(() => editedProject('another revision', 'old', 'overwrite'))
  assert.equal(editedProject('old', 'old', 'new'), 'new')
})
test('Obsidian restricts references and follows explicit local logos', async (t) => {
  const top = await mkdtemp(join(tmpdir(), 'notes-'))
  t.after(() => rm(top, { force: true, recursive: true }))
  const root = await mkdtemp(join(top, 'vault-'))
  const file = 'Test.md'
  await writeFile(join(root, file), '# Demo')
  await writeFile(join(root, 'project.yaml'), 'icon: "asset:mark"')
  await writeFile(
    join(root, 'mark.svg'),
    '<svg xmlns="http://www.w3.org/2000/svg" width="3" height="3"><path d="M0 0L2 2"/></svg>',
  )
  const load = (src, icons) =>
    loadFence({ root, file, content: JSON.stringify({ src, icons }), allow: allowVaultFile })
  const result = await load('project.yaml', { mark: 'mark.svg' })
  assert.match(result.source, /data:image\/svg\+xml;base64,/)
  assert.equal(result.dependencies.length, 2)
  await writeFile(join(top, 'private.yaml'), 'secret')
  await writeFile(join(root, '.hidden.yaml'), 'secret')
  await writeFile(join(root, 'config.txt'), 'secret')
  for (const name of [
    '../private.yaml',
    'https://site.example/x.yaml',
    '.hidden.yaml',
    'config.txt',
  ])
    await assert.rejects(load(name))
  if (process.platform !== 'win32') {
    await symlink(join(top, 'private.yaml'), join(root, 'alias.yaml'))
    await assert.rejects(load('alias.yaml'), /Outside/)
  }
})

test('repair only the src token after moving a shared project', () => {
  const text = '{"alt": "Rack A.json", "src" : "Rack A.json", "focus":"access"}'
  assert.equal(
    retarget(text, '新图/Rack A.json'),
    text.replace(': "Rack A.json", "focus"', ': "新图/Rack A.json", "focus"'),
  )
  assert.throws(() => retarget('{"src":"1","src":"2"}', '3'))
  assert.throws(() => retarget('{"alt":"unchanged"}', '3'))
})

test('Obsidian follows the same file across moves, never a new occupant of its path', () => {
  const files = new Map()
  const moves = new ProjectMoves({ getFileByPath: (path) => files.get(path) })
  function move(file, path) {
    const old = file.path
    files.delete(old)
    file.path = path
    files.set(path, file)
    moves.update('rename', file, old)
  }
  const file = { path: 'one.json' }
  move(file, 'two.json')
  const link = moves.lookup('one.json')
  assert.equal(link.file, file)
  assert.equal(link.path, 'two.json')
  move(file, 'three.json')
  assert.equal(moves.lookup('one.json').path, 'three.json')
  assert.equal(moves.lookup('two.json').file, file)
  assert.equal(moves.current(link), false)
  const other = { path: 'three.json' }
  files.set(other.path, other)
  assert.equal(moves.lookup('one.json'), undefined)
  moves.update('delete', file)
  moves.update('create', other)
  move(other, 'four.json')
  assert.equal(moves.lookup('one.json'), undefined)
  assert.equal(moves.lookup('two.json'), undefined)
  assert.equal(moves.lookup('three.json').file, other)
  move(other, '.private/secret.json')
  move(other, 'safe.json')
  assert.equal(moves.lookup('three.json'), undefined)
  assert.equal(moves.lookup('four.json'), undefined)
})

test('Obsidian forgets redirects if the original name returns, even temporarily', () => {
  const files = new Map()
  const moves = new ProjectMoves({ getFileByPath: (path) => files.get(path) })
  const file = { path: 'new.json' }
  files.set(file.path, file)
  moves.update('rename', file, 'old.json')
  const link = moves.lookup('old.json')
  assert.ok(moves.current(link))
  const other = { path: 'old.json' }
  files.set(other.path, other)
  moves.update('create', other)
  assert.equal(moves.current(link), false)
  files.delete(other.path)
  moves.update('delete', other)
  assert.equal(moves.lookup('old.json'), undefined)
})
