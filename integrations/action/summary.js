// Trusted, opt-in commands. Keep the source checkout and the comment token in separate jobs.
import { appendFile, lstat, mkdtemp, open, rm } from 'node:fs/promises'
import { constants } from 'node:fs'
import { tmpdir } from 'node:os'
import { isAbsolute, join } from 'node:path'
import {
  githubComments,
  markdown,
  postSummary,
  validateIdentity,
  verifySummary,
} from './comment.js'

const limit = 64 * 1024
async function readReceipt(file) {
  if (!(await lstat(file)).isFile()) throw Error('Expected a regular receipt file.')
  const fd = await open(file, constants.O_RDONLY | constants.O_NOFOLLOW | constants.O_NONBLOCK)
  try {
    const stat = await fd.stat()
    if (!stat.isFile() || stat.size > limit) throw Error('Invalid receipt size or type.')
    const buffer = Buffer.alloc(stat.size + 1)
    const { bytesRead } = await fd.read(buffer, 0, buffer.length, 0)
    if (bytesRead !== stat.size) throw Error('Receipt changed during verification.')
    return JSON.parse(
      new TextDecoder('utf-8', { fatal: true }).decode(buffer.subarray(0, bytesRead)),
    )
  } finally {
    await fd.close()
  }
}

function identity(env) {
  const expected = {
    repository: env.GITHUB_REPOSITORY,
    number: Number(env.PR_NUMBER),
    base: env.BASE_SHA,
    head: env.HEAD_SHA,
  }
  validateIdentity(expected)
  return expected
}

async function verify(env) {
  if (env.DIAGRAM_COMMENT_TOKEN || env.GITHUB_TOKEN || env.GH_TOKEN)
    throw Error('Run verification without credentials.')
  const expected = identity(env)
  if (!env.VERSION || !isAbsolute(env.BINARY) || !isAbsolute(env.GITHUB_WORKSPACE))
    throw Error('Provide the trusted CLI, version and base checkout.')
  const report = await readReceipt(env.RECEIPT)
  const { reviewCommits } = await import('./run.js')
  const dir = await mkdtemp(join(tmpdir(), 'review-verify-'))
  try {
    const { verdict } = await reviewCommits({
      root: env.GITHUB_WORKSPACE,
      base: expected.base,
      head: expected.head,
      project: env.PROJECT,
      policyPath: env.POLICY,
      binary: env.BINARY,
      version: env.VERSION,
      output: join(dir, 'review'),
    })
    const summary = verifySummary(expected, report, {
      base: expected.base,
      head: expected.head,
      ...verdict,
      version: env.VERSION,
    })
    const body = markdown(expected, summary)
    if (env.GITHUB_OUTPUT)
      await appendFile(env.GITHUB_OUTPUT, 'summary=' + JSON.stringify(summary) + '\n')
    return body
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
}

async function publish(env) {
  if (env.POST_DIAGRAM_SUMMARY !== 'true') return 'disabled'
  const expected = identity(env)
  // This input must come directly from the verifier job, never a file in the PR.
  const summary = JSON.parse(env.VERIFIED_SUMMARY)
  return postSummary({
    enabled: true,
    expected,
    summary,
    api: githubComments(expected, env.DIAGRAM_COMMENT_TOKEN),
  })
}

const command = process.argv[2]
try {
  if (process.argv.length !== 3 || !['verify', 'publish'].includes(command))
    throw Error('Use summary.js verify or summary.js publish.')
  console.log(await (command === 'verify' ? verify : publish)(process.env))
} catch (error) {
  // Do not echo file contents, token values, Git errors or remote data to the runner.
  const reason = [
    'Unverified report.',
    'Invalid summary.',
    'Review is stale. Rebuild from the current PR.',
    'Run verification without credentials.',
    'Invalid receipt size or type.',
    'Expected a regular receipt file.',
    'Use summary.js verify or summary.js publish.',
    'More than one existing diagram summary.',
  ].includes(error.message)
    ? error.message
    : 'Check the trusted inputs and rerun verification.'
  console.error('Diagram summary failed. ' + reason)
  process.exitCode = 2
}
