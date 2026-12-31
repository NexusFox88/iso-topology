import { lstat, realpath, appendFile } from 'node:fs/promises'
import { join } from 'node:path'
import { pathToFileURL } from 'node:url'
import { parseDocument } from 'yaml'
import { text, json, fail } from '../plates/io.mjs'
import { report, compare } from './report.mjs'

const job = /^[A-Za-z_][a-zA-Z0-9_-]{0,99}$/
const workflow = /^[a-zA-Z0-9_-][a-zA-Z0-9_.-]{0,126}\.ya?ml$/
export async function parse(root, entry) {
  const nodes = [],
    edges = [],
    warnings = []
  const real = await realpath(root)

  const memo = new Map()
  async function load(file) {
    if (!workflow.test(file)) throw Error('Use a workflow basename.')
    if (!memo.has(file)) {
      const path = join(real, file)
      if ((await lstat(path)).isSymbolicLink()) throw Error('Links are not accepted.')
      const raw = await text(path)
      if (raw.length > 1024 * 1024) throw Error('Use workflows up to 1 MiB.')
      const doc = parseDocument(raw, { schema: 'core', prettyErrors: false })
      if (doc.errors.length || doc.warnings.length) throw Error('Invalid workflow YAML.')
      const jobs = doc.toJS({ maxAliasCount: 10 })?.jobs
      if (!jobs || typeof jobs !== 'object' || Array.isArray(jobs))
        throw Error('Expected workflow jobs.')
      memo.set(file, jobs)
    }
    return memo.get(file)
  }
  async function expand(file, prefix, stack, caller) {
    if (stack.includes(file) || stack.length >= 10) {
      warnings.push('Recursion limit at ' + prefix)
      return
    }
    const jobs = await load(file)
    for (const [name, v] of Object.entries(jobs)) {
      if (!job.test(name) || !v || typeof v !== 'object' || nodes.length >= 256)
        throw Error('Use at most 256 jobs with literal identifiers.')
      const id = prefix + '/' + name
      const matrix = v.strategy?.matrix
      const axes =
        matrix && typeof matrix === 'object'
          ? Object.entries(matrix).map(([axis, values]) => ({
              axis: job.test(axis) ? axis : 'unknown',
              size: Array.isArray(values) ? values.length : null,
            }))
          : []
      const node = { id, name, module: prefix, conditional: Object.hasOwn(v, 'if'), axes }
      if (matrix && !axes.length) warnings.push(id + ' has a dynamic matrix.')
      nodes.push(node)
      if (caller) edges.push({ from: caller, to: id, kind: 'calls' })
      for (const need of [v.needs ?? []].flat()) {
        if (typeof need !== 'string' || !Object.hasOwn(jobs, need)) {
          warnings.push('Missing prerequisite for ' + id)
          continue
        }
        edges.push({ from: id, to: prefix + '/' + need, kind: 'needs' })
      }
      if (v.uses) {
        const child = String(v.uses).replace(/^\.\/\.github\/workflows\//, '')
        if (v.uses !== './.github/workflows/' + child || !workflow.test(child)) {
          warnings.push('External or unsupported call on ' + id)
          continue
        }
        try {
          await expand(child, id + '/' + child, [...stack, file], id)
        } catch (e) {
          if (e.code !== 'ENOENT') throw e
          warnings.push('Missing local file for ' + id)
        }
      }
    }
  }
  await expand(entry, entry, [])
  return { nodes, edges, warnings }
}
export function attach(data, { run, attempt, jobs }) {
  if (!Number.isSafeInteger(run) || run < 1 || !Number.isSafeInteger(attempt) || attempt < 1)
    throw Error('Pin a run and an attempt.')
  const seen = new Set()
  const states = []
  for (const j of jobs) {
    if (
      j.run_id !== run ||
      j.run_attempt !== attempt ||
      !Number.isSafeInteger(j.id) ||
      j.id < 1 ||
      !data.nodes.some((n) => n.id === j.path) ||
      !['success', 'failure', 'skipped', 'cancelled', 'timed_out'].includes(j.conclusion)
    )
      continue
    if (seen.has(j.id)) throw Error('Duplicate job mapping.')
    seen.add(j.id)
    states.push({ path: j.path, id: j.id, conclusion: j.conclusion })
  }
  data.execution = { run, attempt, states }
  if (!states.length) data.warnings.push('No matching execution. Showing definitions only.')
}
if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  try {
    const [base, next, entry, out, execution] = process.argv.slice(2)
    if (!out) throw Error('Use BASE_WORKFLOWS NEXT_WORKFLOWS FILE NEW_FOLDER [run.json].')
    const before = await parse(base, entry),
      after = await parse(next, entry)
    if (execution) attach(after, await json(execution))
    await report(
      out,
      'Workflow dependencies',
      'Needs points to a prerequisite. Calls marks a reusable workflow boundary. Matrix definitions do not predict execution.',
      after,
      before,
    )
    if (process.env.DIAGRAM_SUMMARY === '1' && process.env.GITHUB_STEP_SUMMARY)
      await appendFile(
        process.env.GITHUB_STEP_SUMMARY,
        `Workflow review · ${compare(before, after).delta.length} dependency changes · ${after.warnings.length} unresolved.\n`,
      )
  } catch (e) {
    fail(e)
  }
}
