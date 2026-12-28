import { execFile } from 'node:child_process'
import { promisify } from 'node:util'
import { basename, dirname } from 'node:path'
import { evaluate, validatePolicy } from '../action/check.js'

const execute = promisify(execFile)

export class NoBaseline extends Error {}

export function movementSummary({ nodes, routes }) {
  return (nodes.moved?.length ?? 0) + ' moved   ·   ' + routes.unchanged + ' unchanged routes'
}

// Resolve HEAD once for both files. Never load JS, hooks or an executable
// from the project. Policy data is optional but cannot be overridden by a draft.
export async function compareHead(file, engine, draft, signal) {
  const cwd = dirname(file)
  const git = async (...args) =>
    (
      await execute('git', ['--no-replace-objects', ...args], {
        cwd,
        timeout: 10000,
        windowsHide: true,
        maxBuffer: 2097152,
        signal,
        env: { ...process.env, GIT_TERMINAL_PROMPT: '0', GIT_NO_LAZY_FETCH: '1' },
      })
    ).stdout
  let sha
  try {
    sha = (await git('rev-parse', '--verify', 'HEAD')).trim()
  } catch (e) {
    if (e.code === 'ENOENT') throw new NoBaseline('Install Git to compare revisions.')
    if (e.code === 128 || e.code === 1)
      throw new NoBaseline('No Git revision. Use Review changes in the visual editor to choose an original.')
    throw Error('To review changes, save this project in a Git repository and commit it once.')
  }
  if (!/^[0-9a-f]{40,64}$/.test(sha)) throw Error('Cannot identify a Git revision.')
  const name = basename(file)
  const read = (path) => git('cat-file', 'blob', sha + ':./' + path)
  const policyName = name.replace(/\.isotopo\.json$/i, '.policy.json')
  const tracked = (
    await git(
      'ls-tree',
      '-z',
      '--name-only',
      sha,
      '--',
      ':(literal)' + name,
      ':(literal)' + policyName,
    )
  ).split('\0')
  if (!tracked.includes(name))
    throw new NoBaseline('No Git baseline. Use Review changes in the visual editor to choose an original.')
  const original = engine.open(await read(name))
  const candidate = engine.open(draft)
  await engine.render(original, { signal })
  let verdict, report
  if (tracked.includes(policyName)) {
    const policy = JSON.parse(await read(policyName))
    validatePolicy(policy)
    const result = await engine.verify(original, candidate, policy.expect, { signal })
    verdict = evaluate(original, candidate, result, policy)
    report = result.report
  } else report = await engine.review(original, candidate, { signal })
  const { connections } = report
  const totals = movementSummary(report)
  const status = !verdict
    ? 'No policy in this commit'
    : verdict.status === 'pass'
      ? 'Checks passed'
      : 'Changes requested'
  const heading = status + '   ·   HEAD ' + sha.slice(0, 7)
  const links = ['removed', 'added'].flatMap((key) =>
    (connections[key] ?? []).map(
      ({ from, to }) => (key === 'removed' ? '−  ' : '+  ') + from + ' → ' + to,
    ),
  )
  const details = [totals, ...(verdict?.problems ?? [])]
  // The visual review lists each connection under the two drawings.
  const summary = [heading, totals].join('   ·   ')
  return {
    title: [heading, ...links, ...details].join('\n'),
    preview: { heading, connections: links.join('\n'), summary: details.join('\n') },
    summary: [summary, ...(verdict?.problems ?? [])].join('\n'),
    verdict,
    report,
    original,
  }
}
