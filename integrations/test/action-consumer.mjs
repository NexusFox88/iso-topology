// Exercise the composite action from a separate consumer repository. Build
// proposal commits in an isolated Git repository without checking them out.
import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { appendFile, mkdtemp, readFile, readdir, realpath, writeFile } from 'node:fs/promises'
import { join, dirname } from 'node:path'

const { GITHUB_WORKSPACE, GITHUB_OUTPUT, RUNNER_TEMP, SCENARIO } = process.env
const project = 'office network.isotopo.json'
const policy = 'policy.json'
const asset = (name) => readFile(new URL('../../docs/assets/office-network/' + name, import.meta.url))
const git = (cwd, args, input) =>
  execFileSync('git', args, {
    cwd,
    input,
    encoding: 'utf8',
    env: {
      PATH: process.env.PATH,
      GIT_CONFIG_GLOBAL: '/dev/null',
      GIT_CONFIG_NOSYSTEM: '1',
      GIT_AUTHOR_NAME: 'Fixture',
      GIT_AUTHOR_EMAIL: '',
      GIT_COMMITTER_NAME: 'Fixture',
      GIT_COMMITTER_EMAIL: '',
    },
  }).trim()

assert.ok(['approved', 'wrong-jack'].includes(SCENARIO))
const workspace = await realpath(GITHUB_WORKSPACE)
if (process.argv[2] === 'prepare') {
  assert.ok(!(await readdir(workspace)).includes('.git'), 'Use a clean consumer directory.')
  const remote = await mkdtemp(join(RUNNER_TEMP, 'review upstream '))
  const fork = (...args) => git(remote, args)
  fork('init', '--bare', '-q')
  function commit(files, parent) {
    const entries = Object.entries(files).map(([path, bytes]) => {
      const id = git(remote, ['hash-object', '-w', '--stdin'], bytes)
      return '100644 blob ' + id + '\t' + path + '\n'
    })
    const tree = git(remote, ['mktree'], entries.join(''))
    return fork('commit-tree', tree, ...(parent ? ['-p', parent] : []), '-m', 'C17')
  }
  const base = commit({
    [project]: await asset('before.isotopo.json'),
    [policy]: await readFile(new URL('c17.policy.json', import.meta.url)),
  })
  fork('update-ref', 'refs/heads/main', base)
  const after = (await asset('office-network.isotopo.json')).toString()
  const head = commit({
    [project]: SCENARIO === 'approved' ? after : after.replace('C17 · B08', 'C17 · B07'),
    [policy]: '{}',
    'main.js': 'throw Error("Unexpected PR checkout")',
    'package.json': '{"scripts":{"postinstall":"exit 1"}}',
  }, base)
  fork('update-ref', 'refs/pull/1/head', head)
  const local = (...args) => git(workspace, args)
  local('init', '-q')
  local('remote', 'add', 'origin', remote)
  local('fetch', '-q', '--no-tags', '--depth=1', 'origin', 'refs/heads/main')
  local('checkout', '--detach', '-q', base)
  local('fetch', '-q', '--no-tags', '--depth=1', 'origin', 'refs/pull/1/head')
  assert.equal(local('rev-parse', 'FETCH_HEAD'), head)
  await appendFile(GITHUB_OUTPUT, 'base=' + base + '\nhead=' + head + '\n')
} else {
  assert.equal(process.argv[2], 'check')
  const { STATUS, OUTCOME, DIRECTORY, BASE, HEAD } = process.env
  const approved = SCENARIO === 'approved'
  assert.equal(OUTCOME, approved ? 'success' : 'failure')
  assert.equal(STATUS, approved ? 'pass' : 'violation')
  const out = await realpath(DIRECTORY)
  assert.equal(dirname(dirname(out)), await realpath(RUNNER_TEMP))
  assert.equal(git(workspace, ['rev-parse', 'HEAD']), BASE)
  assert.equal(git(workspace, ['rev-parse', 'FETCH_HEAD']), HEAD)
  assert.equal(git(workspace, ['status', '--porcelain', '-uno']), '')
  const names = await readdir(workspace)
  for (const path of ['main.js', 'package.json']) assert.ok(!names.includes(path))
  const read = (name) => readFile(join(out, name), 'utf8')
  const receipt = JSON.parse(await read('receipt.json'))
  assert.equal(receipt.status, STATUS)
  assert.equal(receipt.head, HEAD)
  assert.equal(receipt.base, BASE)
  assert.equal(receipt.unchanged, 8)
  assert.equal(receipt.moved, 0)
  assert.equal(receipt.endpointStatus, 'pass')
  if (!approved) assert.match(await read('summary.md'), /C17 · B08/)
  for (const view of ['before-top', 'before-iso', 'after-top', 'after-iso'])
    assert.match(await read(view + '.svg'), /<svg/)
  const player = await read('player.html')
  const page = await read('index.html')
  for (const presentation of [page, player]) {
    assert.match(presentation, approved ? /Checks passed/ : /Changes required/)
    if (!approved) assert.match(presentation, /C17 · B07.*C17 · B08/)
  }
  if (approved) {
    for (const [view, suffix] of [['iso', ''], ['top', '-flat']])
      assert.equal(
        await read('after-' + view + '.svg'),
        (await asset('office-network' + suffix + '.svg')).toString(),
      )
  }
  // Exercise the shipped commands with no credentials, including a genuine
  // negative verdict. The check above, not this preview, decides the PR.
  const tool = join(workspace, 'review-action/action/summary.js')
  const scratch = await mkdtemp(join(RUNNER_TEMP, 'summary '))
  const file = join(scratch, 'receipt.json')
  const output = join(scratch, 'outputs')
  const env = {
    PATH: process.env.PATH, GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1',
    GITHUB_REPOSITORY: 'example/network', PR_NUMBER: '1', BASE_SHA: BASE, HEAD_SHA: HEAD,
    GITHUB_WORKSPACE: workspace, BINARY: join(RUNNER_TEMP, 'isotopo'), VERSION: 'review',
    PROJECT: project, POLICY: policy, RECEIPT: file, GITHUB_OUTPUT: output,
  }
  const command = (name) => spawnSync(process.execPath, [tool, name], {
    cwd: scratch, env, encoding: 'utf8', timeout: 60000,
  })
  assert.equal(command('publish').stdout.trim(), 'disabled')
  env.GH_TOKEN = 'fixture'
  assert.match(command('verify').stderr, /without credentials/)
  delete env.GH_TOKEN
  env.RECEIPT = scratch
  assert.match(command('verify').stderr, /regular receipt/)
  env.RECEIPT = file
  await writeFile(file, Buffer.alloc(65537))
  assert.match(command('verify').stderr, /Invalid receipt size/)
  await writeFile(file, JSON.stringify({ ...receipt, unchanged: 9 }))
  assert.equal(command('verify').status, 2)
  assert.deepEqual(await readdir(scratch), ['receipt.json'])
  await writeFile(file, JSON.stringify(receipt))
  const preview = command('verify')
  assert.equal(preview.status, 0, preview.stderr)
  assert.ok(preview.stdout.includes('Diagram review · ' + STATUS))
  assert.ok(!preview.stdout.includes('C17'))
  const result = await readFile(output, 'utf8')
  assert.match(result, /^summary=\{[^\n]+\}\n$/)
  const verified = JSON.parse(result.slice('summary='.length))
  assert.deepEqual(verified, {
    repository: env.GITHUB_REPOSITORY, number: 1, base: BASE, head: HEAD, status: STATUS,
    added: 1, removed: 1, preserved: 8, moved: 0, unchanged: 8,
  })
  console.log('Independent summary verified. Disabled writer and forged receipt rejected.')
  console.log('Consumer verified', STATUS, 'for', HEAD, 'against', BASE)
}
