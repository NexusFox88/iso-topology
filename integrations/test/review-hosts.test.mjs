import test from 'node:test'
import assert from 'node:assert/strict'
import { mkdtemp, rm, readFile, copyFile, writeFile } from 'node:fs/promises'
import { execFileSync } from 'node:child_process'
import { join, resolve } from 'node:path'
import { tmpdir } from 'node:os'
import { reconcile, verifySummary, postSummary } from '../action/comment.js'
import { mergeRequest } from '../gitlab/check.mjs'

const binary = resolve(process.env.ISOTOPO_BINARY || 'isotopo')
const version = execFileSync(binary, ['version'], { encoding: 'utf8' }).trim().split(' ')[1]
for (const [fixture, decision] of [
  ['office-network', 'pass'],
  ['wrong', 'violation'],
]) {
  test('Detached MR uses Git blobs and trusted base rules: ' + fixture, async (t) => {
    const root = await mkdtemp(join(tmpdir(), 'mr fixture '))
    t.after(() => rm(root, { recursive: true, force: true }))
    const git = (...args) => execFileSync('git', args, { cwd: root, encoding: 'utf8' }).trim()
    git('init', '-q')
    const policy = 'network.policy.json'
    const project = 'network.isotopo.json'
    const snapshot = async (name) => {
      await copyFile(
        new URL('../../docs/assets/office-network/' + name + '.isotopo.json', import.meta.url),
        join(root, project),
      )
      // Both revisions can have the same length and copied timestamp on Windows.
      // Force a fresh index and check the exact bytes before exercising the MR gate.
      git('read-tree', '--empty')
      git('-c', 'core.autocrlf=false', 'add', '.')
      assert.equal(git('rev-parse', ':' + project), git('hash-object', '--no-filters', project))
      return git('write-tree')
    }
    await copyFile(new URL('c17.policy.json', import.meta.url), join(root, policy))
    const base = await snapshot('before')
    await writeFile(join(root, policy), '{}')
    await writeFile(join(root, '.gitlab-ci.yml'), 'not used')
    const head = await snapshot(fixture)
    await writeFile(join(root, project), 'working tree is not the input')
    const env = {
      CI_PIPELINE_SOURCE: 'merge_request_event',
      CI_MERGE_REQUEST_EVENT_TYPE: 'detached',
      CI_PROJECT_DIR: root,
      CI_MERGE_REQUEST_DIFF_BASE_SHA: base,
      CI_COMMIT_SHA: head,
      PROJECT: project,
      POLICY: policy,
      BINARY: binary,
      VERSION: version,
    }
    await assert.rejects(mergeRequest({ ...env, CI_MERGE_REQUEST_EVENT_TYPE: 'merged_result' }))
    const actual = await mergeRequest(env)
    assert.equal(actual.verdict.status, decision, actual.summary)
    const receipt = await readFile(join(root, 'diagram-artifacts/review/receipt.json'), 'utf8')
    assert.deepEqual(JSON.parse(receipt), { base, head, ...actual.verdict, version })
    const page = await readFile(join(root, 'diagram-artifacts/review/index.html'), 'utf8')
    assert.ok(page.includes('Original · ' + base.slice(0, 8)))
    assert.ok(page.includes('Proposed · ' + head.slice(0, 8)))
    assert.ok(page.includes('href="receipt.json"'))
    assert.equal(
      actual.summary,
      await readFile(join(root, 'diagram-artifacts/review/summary.md'), 'utf8'),
    )
    await assert.rejects(mergeRequest(env), { code: 'EEXIST' })
  })
}

test('Optional PR summary checks provenance and current head before a single bot write', async () => {
  assert.equal(await reconcile(), 'disabled')
  const head = 'a'.repeat(40),
    base = 'b'.repeat(40)
  const expected = { repository: 'org/example', number: 7, base, head }
  const report = {
    base,
    head,
    status: 'pass',
    moved: 0,
    unchanged: 8,
    added: 1,
    removed: 1,
    preserved: 8,
    problems: ['untrusted @everyone'],
  }
  const bot = { login: 'github-actions[bot]', type: 'Bot' }
  const list = []
  const writes = []
  const api = {
    pull: async () => ({
      number: 7,
      state: 'open',
      head: { sha: head },
      base: { sha: base, repo: { full_name: 'org/example' } },
    }),
    comments: async () => list,
    create: async (body) => {
      writes.push('create')
      list.push({ id: 7, user: bot, body })
    },
    update: async (id, body) => {
      assert.equal(id, 7)
      writes.push('update')
      list[0].body = body
    },
  }
  const input = {
    api,
    expected,
    enabled: true,
    report,
    recompute: async (b, h) => {
      assert.equal(b, base)
      assert.equal(h, head)
      return { ...report }
    },
  }
  await assert.rejects(reconcile({ ...input, report: { ...report, preserved: 99 } }), /Unverified/)
  await assert.rejects(reconcile({ ...input, expected: { ...expected, base: head } }), /stale/)
  let polls = 0
  await assert.rejects(
    reconcile({
      ...input,
      api: {
        ...api,
        pull: async () => ({ ...(await api.pull()), head: { sha: polls++ ? base : head } }),
      },
    }),
    /stale/,
  )
  assert.deepEqual(writes, [])
  assert.equal(await postSummary(), 'disabled')
  const summary = verifySummary(expected, report, structuredClone(report))
  const post = (summary) => postSummary({ enabled: true, expected, summary, api })
  await assert.rejects(post(report), /Invalid summary/)
  await assert.rejects(post({ ...summary, repository: 'another/repo' }), /Invalid summary/)
  await assert.rejects(post({ ...summary, number: 8 }), /Invalid summary/)
  await assert.rejects(post({ ...summary, problems: report.problems }), /Invalid summary/)
  await assert.rejects(post({ ...summary, head: base }), /Unverified/)
  await assert.rejects(post({ ...summary, moved: -1 }), /Unverified/)
  assert.deepEqual(writes, [])
  assert.equal(await post(summary), 'created')
  assert.equal(await post(summary), 'unchanged')
  assert.equal(await reconcile(input), 'unchanged')
  assert.ok(!list[0].body.includes('@everyone'))
  list.push({ ...list[0], user: { type: 'User', login: 'person' }, id: 8 })
  assert.equal(await reconcile(input), 'unchanged')
  report.status = 'violation'
  assert.equal(await reconcile(input), 'updated')
  assert.deepEqual(writes, ['create', 'update'])
  list.push({ ...list[0], id: 9 })
  await assert.rejects(reconcile(input), /More than one/)
})
