import { execFileSync } from 'node:child_process'
import { appendFile, mkdtemp, realpath } from 'node:fs/promises'
import { isAbsolute, join } from 'node:path'
import { createNativeEngine } from '../sdk/node.js'
import { checkChange } from './check.js'

export function blob(commit, path, root) {
  if (
    !/^[0-9a-f]{40}$/.test(commit) ||
    !/^[A-Za-z0-9_][a-zA-Z0-9_./ -]{0,220}$/.test(path) ||
    path.split('/').some((part) => ['.', '..', ''].includes(part))
  )
    throw new Error('Expected a full commit SHA and a repository-relative file.')
  // Never check out the proposed tree, follow symlinks, run filters or execute PR files.
  const git = (...args) =>
    execFileSync('git', ['--no-replace-objects', '--literal-pathspecs', ...args], {
      cwd: root,
      maxBuffer: 2097152,
      stdio: ['ignore', 'pipe', 'pipe'],
      env: { ...process.env, GIT_NO_LAZY_FETCH: '1' },
    })
  // A symlink is also a Git blob. Require a regular file before reading its bytes.
  const entry = git('ls-tree', '--full-tree', '-z', commit, '--', path).toString('utf8')
  const match = /^100(?:644|755) blob ([a-f0-9]{40})\t/.exec(entry)
  if (!match || entry.slice(match[0].length) !== path + '\0')
    throw new Error('Expected one tracked regular file: ' + path)
  const bytes = git('cat-file', 'blob', match[1])
  return new TextDecoder('utf-8', { fatal: true }).decode(bytes)
}

// Both CI hosts read the same blobs, enforce the base policy and bind the
// offline verdict to the exact pair of Git objects.
export async function reviewCommits({ root, base, head, project, policyPath, binary, version, output }) {
  const before = blob(base, project, root)
  const after = blob(head, project, root)
  const policy = JSON.parse(blob(base, policyPath, root))
  const engine = await createNativeEngine({ binary, version })
  try {
    return await checkChange(
      engine,
      engine.open(before),
      engine.open(after),
      policy,
      output,
      { base, head },
    )
  } finally {
    engine.dispose()
  }
}

export async function run(env) {
  const { BASE_SHA, HEAD_SHA, PROJECT, POLICY, BINARY, VERSION, GITHUB_WORKSPACE, RUNNER_TEMP } =
    env
  if (!isAbsolute(BINARY) || !VERSION || !isAbsolute(RUNNER_TEMP) || /[\r\n]/.test(RUNNER_TEMP))
    throw new Error('Use a pinned local tool and runner directory.')
  const root = await realpath(GITHUB_WORKSPACE)
  const dir = await mkdtemp(join(RUNNER_TEMP, 'diagram-'))
  const output = join(dir, 'review')
  const { summary, verdict } = await reviewCommits({
    root, base: BASE_SHA, head: HEAD_SHA, project: PROJECT, policyPath: POLICY,
    binary: BINARY, version: VERSION, output,
  })
  if (env.GITHUB_STEP_SUMMARY) await appendFile(env.GITHUB_STEP_SUMMARY, summary)
  if (env.GITHUB_OUTPUT)
    await appendFile(
      env.GITHUB_OUTPUT,
      'directory=' + output + '\nstatus=' + verdict.status + '\n',
    )
  return verdict.status === 'pass' ? 0 : 1
}
