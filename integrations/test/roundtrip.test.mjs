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
  function base(...files) {
    git('-c', 'core.autocrlf=false', 'add', ...files)
    const commit = git(
      '-c',
      'user.name=Fixture',
      '-c',
      'user.email=',
      'commit-tree',
      git('write-tree'),
      '-m',
      'Before C17',
    )
    git('update-ref', 'HEAD', commit)
    return commit
  }
  // A policy supplied by the working tree must never turn a diff into a pass.
  base('office.isotopo.json', 'note.md')
  const unverified = await compareHead(path, engine, approved)
  assert.equal(unverified.verdict, undefined)
  assert.match(unverified.preview.heading, /^No policy in this commit/)
  const commit = base('office.policy.json')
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
    const { verdict, preview } = await compareHead(path, engine, src)
    const label = status === 'pass' ? 'Checks passed' : 'Changes requested'
    assert.equal(preview.heading, label + '   ·   HEAD ' + commit.slice(0, 7))
    if (status === 'pass') {
      assert.equal(
        preview.connections,
        '−  sw_a.port-front → build.port-back\n+  sw_b.port-right → build.port-left',
      )
      assert.match(preview.summary, /0 moved.*8 unchanged routes/)
    } else {
      assert.ok(preview.summary.includes(verdict.problems[0]))
    }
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
