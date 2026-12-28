import test from 'node:test'
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { markdown, verifySummary } from '../action/comment.js'

const tool = fileURLToPath(new URL('../action/summary.js', import.meta.url))
const expected = {
  repository: 'example/network',
  number: 17,
  base: 'a'.repeat(40),
  head: 'b'.repeat(40),
}
const receipt = {
  base: expected.base,
  head: expected.head,
  status: 'pass',
  added: 1,
  removed: 1,
  preserved: 8,
  moved: 0,
  unchanged: 8,
  problems: ['untrusted sample text'],
}
const summary = verifySummary(expected, receipt, structuredClone(receipt))
const body = markdown(expected, summary)
const bot = { id: 42, body, user: { login: 'github-actions[bot]', type: 'Bot' } }

// Install a process-local transport before loading the real command. The
// process gets neither the runner environment nor access to the real API.
function offline() {
  const calls = []
  process.on('exit', () => console.log(JSON.stringify(calls)))
  let changes = 0
  globalThis.fetch = async (url, { method, body, redirect }) => {
    if (redirect !== 'error') throw Error()
    const path = url.replace('https://api.github.com/repos/example/network', '')
    calls.push({ method, path, ...JSON.parse(body || '{}') })
    if (path === '/pulls/17') {
      return Response.json({
        state: 'open',
        number: 17,
        head: { sha: process.env.STALE && ++changes === 2 ? 'c'.repeat(40) : process.env.HEAD_SHA },
        base: { sha: process.env.BASE_SHA, repo: { full_name: process.env.GITHUB_REPOSITORY } },
      })
    }
    if (path === '/issues/17/comments?per_page=100&page=1')
      return Response.json(JSON.parse(process.env.COMMENTS))
    if (method === 'POST' || method === 'PATCH') return Response.json({})
    throw Error()
  }
}
function run(comments = [], extra = {}) {
  const prelude = 'data:text/javascript,' + encodeURIComponent('(' + offline.toString() + ')()')
  const result = spawnSync(process.execPath, ['--import', prelude, tool, 'publish'], {
    encoding: 'utf8',
    timeout: 15000,
    env: {
      PATH: process.env.PATH,
      GITHUB_REPOSITORY: expected.repository,
      PR_NUMBER: '17',
      BASE_SHA: expected.base,
      HEAD_SHA: expected.head,
      POST_DIAGRAM_SUMMARY: 'true',
      VERIFIED_SUMMARY: JSON.stringify(summary),
      DIAGRAM_COMMENT_TOKEN: 'test-only',
      COMMENTS: JSON.stringify(comments),
      ...extra,
    },
  })
  assert.doesNotMatch(result.stdout + result.stderr, /test-only|untrusted sample text/)
  const lines = result.stdout.trim().split('\n')
  return {
    code: result.status,
    calls: JSON.parse(lines.pop()),
    message: lines.join('\n') || result.stderr.trim(),
  }
}

test('The packaged writer requires explicit opt-in and a scoped verifier output', () => {
  assert.deepEqual(run([], { POST_DIAGRAM_SUMMARY: '' }), {
    code: 0,
    calls: [],
    message: 'disabled',
  })
  for (const extra of [
    { PR_NUMBER: '18' },
    { VERIFIED_SUMMARY: JSON.stringify(receipt) },
    { DIAGRAM_COMMENT_TOKEN: '' },
  ]) {
    const result = run([], extra)
    assert.equal(result.code, 2)
    assert.deepEqual(result.calls, [])
  }
})

test('Only one bot comment is created or updated after checking both revisions again', () => {
  const create = run([{ ...bot, user: { login: 'contributor', type: 'User' } }])
  assert.equal(create.message, 'created')
  assert.deepEqual(
    create.calls.map((c) => c.path),
    ['/pulls/17', '/issues/17/comments?per_page=100&page=1', '/pulls/17', '/issues/17/comments'],
  )
  assert.deepEqual(create.calls.at(-1), { method: 'POST', path: '/issues/17/comments', body })
  const rerun = run([bot])
  assert.equal(rerun.message, 'unchanged')
  assert.ok(rerun.calls.every((c) => c.method === 'GET'))
  const old = { ...bot, body: body + ' old' }
  const update = run([old])
  assert.equal(update.message, 'updated')
  assert.deepEqual(
    update.calls.filter((c) => c.method !== 'GET'),
    [{ method: 'PATCH', path: '/issues/comments/42', body }],
  )
  const stale = run([old], { STALE: 'true' })
  assert.equal(stale.code, 2)
  assert.match(stale.message, /stale/)
  assert.ok(stale.calls.every((c) => c.method === 'GET'))
})
