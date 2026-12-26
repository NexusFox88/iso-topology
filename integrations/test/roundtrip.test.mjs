import test from 'node:test'
import assert from 'node:assert/strict'
import { mkdtemp, rm, readFile, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { execFileSync } from 'node:child_process'
import { createNativeEngine } from '../sdk/node.js'
import { checkChange } from '../action/check.js'
import { propose } from '../agent/c17.mjs'
import { editedProject, allowVaultFile } from '../obsidian/blocks.mjs'
import { loadFence } from '../sdk/fence.js'
import { compareHead } from '../vscode/head.mjs'
import { bundle } from '../export/bundle.js'

test('Keep one file through a note, MCP proposal, editor, policy review, handoff and rollback', async (t) => {
  const root = await mkdtemp(join(tmpdir(), 'cable lab '))
  t.after(() => rm(root, { force: true, recursive: true }))
  const git = (...args) => execFileSync('git', args, { cwd: root, encoding: 'utf8' }).trim()
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  t.after(() => engine.dispose())
  const fixture = (name) =>
    readFile(
      new URL('../../docs/assets/office-network/' + name + '.isotopo.json', import.meta.url),
      'utf8',
    )
  const before = await fixture('before'),
    approved = await fixture('office-network'),
    wrong = await fixture('wrong')
  const path = join(root, 'office.isotopo.json')
  const policy = await readFile(new URL('c17.policy.json', import.meta.url), 'utf8')
  const content = JSON.stringify({ src: 'office.isotopo.json', projection: 'top' })
  await writeFile(path, before)
  await writeFile(join(root, 'office.policy.json'), policy)
  await writeFile(join(root, 'note.md'), '```isotopo\n' + content + '\n```\n')
  git('init', '-q')
  git('-c', 'core.autocrlf=false', 'add', '.')
  const tree = git('write-tree')
  const commit = git(
    '-c',
    'user.name=Fixture',
    '-c',
    'user.email=',
    'commit-tree',
    tree,
    '-m',
    'Before C17',
  )
  git('update-ref', 'HEAD', commit)
  async function openNote() {
    const note = await loadFence({ root, file: 'note.md', content, allow: allowVaultFile })
    return engine.render(engine.open(note.source, { origin: 'reference' }), {
      projection: note.projection,
    })
  }
  const start = await openNote()
  const output = join(root, 'proposal')
  await propose({ path, output, server: process.env.ISOTOPO_MCP_BINARY })
  const draft = await readFile(join(output, 'candidate.isotopo.json'), 'utf8')
  assert.equal(draft, approved)
  const inspect = async (src, status) => {
    const { verdict } = await compareHead(path, engine, src)
    assert.equal(verdict.status, status)
    const action = await checkChange(
      engine,
      engine.open(before),
      engine.open(src),
      JSON.parse(policy),
      join(root, status),
    )
    assert.deepEqual(action.verdict, verdict)
  }
  await inspect(wrong, 'violation')
  await inspect(draft, 'pass')
  assert.equal(await readFile(path, 'utf8'), before)
  await writeFile(path, editedProject(await readFile(path, 'utf8'), before, draft))
  assert.throws(() => editedProject(draft, before, wrong), /changed on disk/)
  const current = await openNote()
  const files = await bundle(engine, await readFile(path, 'utf8'), before)
  assert.equal(files['plan.svg'], current.svg)
  assert.notEqual(start.svg, current.svg)
  assert.equal(files['project.isotopo.json'], draft)
  await writeFile(
    path,
    editedProject(await readFile(path, 'utf8'), draft, files['baseline.isotopo.json']),
  )
  assert.equal((await openNote()).svg, start.svg)
  assert.equal(await readFile(path, 'utf8'), before)
})
