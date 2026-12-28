// Run the exact detached MR script from diagram.yml in its packaged Linux image.
// The fixture repository is local. No GitLab account or Docker socket in the job.
import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { cp, mkdir, mkdtemp, readFile, readdir, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { parse } from 'yaml'

const [, , image, destination] = process.argv
assert.ok(image && destination, 'Supply the image tag and a new evidence directory.')
const out = resolve(destination)
await mkdir(out)
const read = (path) => readFile(new URL(path, import.meta.url), 'utf8')
const job = parse(await read('../gitlab/diagram.yml'))['review-network']
assert.equal(job.script.length, 1)
assert.equal(job.allow_failure, false)
assert.equal(job.variables.GIT_CHECKOUT, 'false')
assert.deepEqual(job.artifacts.paths, ['diagram-artifacts/review/'])
assert.equal(job.artifacts.access, 'developer')
assert.equal(job.artifacts.when, 'always')
assert.equal(job.artifacts.expose_as, 'Network diagram review')
const fixture = (name) => read('../../docs/assets/office-network/' + name)
const approved = await fixture('office-network.isotopo.json')
const project = 'network.isotopo.json'
const policy = 'network.policy.json'
const work = await mkdtemp(join(tmpdir(), 'office-mr-'))
const git = (cwd, ...args) => execFileSync('git', args, {
  cwd, encoding: 'utf8',
  env: {
    PATH: process.env.PATH, GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1',
    GIT_AUTHOR_NAME: 'Fixture', GIT_AUTHOR_EMAIL: '',
    GIT_COMMITTER_NAME: 'Fixture', GIT_COMMITTER_EMAIL: '',
  },
}).trim()

try {
  const repo = join(work, 'upstream')
  git(work, 'init', '-q', '-b', 'main', repo)
  const commit = (source, message) => {
    git(source, 'read-tree', '--empty')
    git(source, 'add', '.')
    git(source, 'commit', '-qm', message)
    return git(source, 'rev-parse', 'HEAD')
  }
  await writeFile(join(repo, project), await fixture('before.isotopo.json'))
  await writeFile(join(repo, policy), await read('c17.policy.json'))
  const base = commit(repo, 'A08')
  const fork = join(work, 'fork')
  git(work, 'clone', '-q', '--no-local', repo, fork)
  for (const [name, candidate, code] of [
    ['approved', approved, 0],
    ['wrong-port', await fixture('wrong.isotopo.json'), 1],
    ['wrong-label', approved.replace('C17 · B08', 'C17 · B07'), 1],
    ['invalid', '{}', 2],
    // A valid envelope reaches the renderer after both base SVGs were written.
    ['broken-diagram', JSON.stringify({ ...JSON.parse(approved), source: 'nodes: [' }), 2],
    ['missing-base', approved, 2],
  ]) {
    git(fork, 'checkout', '-q', '-b', name, base)
    await writeFile(join(fork, project), candidate)
    await writeFile(join(fork, policy), '{}')
    await writeFile(join(fork, '.gitlab-ci.yml'), 'untrusted pipeline definition')
    const head = commit(fork, name)
    const dir = join(work, name)
    git(work, 'clone', '-qn', '--no-local', fork, dir)
    assert.equal(git(dir, 'rev-parse', 'HEAD'), head)
    assert.equal(git(repo, 'rev-parse', 'HEAD'), base)
    const root = '/builds/office network'
    const run = spawnSync('docker', [
      'run', '--rm', '--pull=never', '--network=none', '--read-only',
      '--tmpfs', '/tmp:rw,nosuid,nodev', '--cap-drop=ALL',
      '--user', process.getuid() + ':' + process.getgid(),
      '--volume', dir + ':' + root, '--workdir', root,
      '-e', 'CI_PIPELINE_SOURCE=merge_request_event',
      '-e', 'CI_MERGE_REQUEST_EVENT_TYPE=detached',
      '-e', 'CI_PROJECT_DIR=' + root, '-e', 'CI_COMMIT_SHA=' + head,
      '-e', 'CI_MERGE_REQUEST_DIFF_BASE_SHA=' + (name === 'missing-base' ? '0'.repeat(40) : base),
      image, 'sh', '-ec', job.script[0],
    ], { encoding: 'utf8', timeout: 90000 })
    assert.equal(run.status, code, name + ': ' + (run.error || run.stderr || run.stdout))
    assert.deepEqual((await readdir(dir)).filter((x) => x !== 'diagram-artifacts'), ['.git'])
    const result = join(dir, job.artifacts.paths[0])
    if (code === 2) {
      await assert.rejects(readdir(result), { code: 'ENOENT' })
      assert.deepEqual(await readdir(join(dir, 'diagram-artifacts')), [])
      assert.match(run.stderr, /No complete diagram review/)
    } else {
      const get = (file) => readFile(join(result, file), 'utf8')
      const receipt = JSON.parse(await get('receipt.json'))
      assert.equal(receipt.base, base)
      assert.equal(receipt.head, head)
      assert.equal(receipt.status, code === 0 ? 'pass' : 'violation')
      assert.equal(receipt.endpointStatus, name === 'wrong-port' ? 'violation' : 'pass')
      assert.equal(receipt.moved, 0)
      assert.equal(receipt.unchanged, 8)
      assert.match(await get('index.html'), code === 0 ? /Checks passed/ : /Changes required/)
      for (const view of ['before-top', 'before-iso', 'after-top', 'after-iso'])
        assert.match(await get(view + '.svg'), /<svg/)
      if (name === 'approved') {
        assert.equal(await get('after-iso.svg'), await fixture('office-network.svg'))
        assert.equal(await get('after-top.svg'), await fixture('office-network-flat.svg'))
      }
      if (name === 'wrong-label') assert.match(await get('player.html'), /C17 · B07.*C17 · B08/)
      await cp(result, join(out, name), { recursive: true })
    }
    console.log(name, head, 'exit', code)
  }
} finally {
  await rm(work, { recursive: true, force: true })
}
