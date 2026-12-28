import { readFile, writeFile, mkdtemp, mkdir, rm, lstat, realpath } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { createHash } from 'node:crypto'
import { isDeepStrictEqual as same } from 'node:util'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { projectFields } from '../sdk/project.js'
import { withServer } from './stdio.mjs'
import { officeViews } from './views.mjs'
import { requestedLabel } from './ticket.mjs'

const fixtures = fileURLToPath(new URL('../../docs/assets/office-network/', import.meta.url))
const digest = (s) => createHash('sha256').update(s).digest('hex')
const fileText = async (path) => {
  const stat = await lstat(path)
  if (!stat.isFile() || stat.size > 2097152)
    throw Error('Select one ordinary local project under 2 MiB.')
  return readFile(path, 'utf8')
}

export { requestedLabel }

function moveCable(src, patch) {
  const { from, to, label } = patch ?? {
    from: 'sw_b.port-right',
    to: 'build.port-left',
    label: requestedLabel,
  }
  if ([from, to].some((port) => typeof port === 'string' && port.includes(','))) {
    throw Error(
      'Use one port per field. Set from to the new source port and to to the new destination port. Omit the old connection.',
    )
  }
  if (
    !['sw_a.port-front', 'sw_b.port-right', 'nas.port-front'].includes(from) ||
    !['build.port-left', 'build.port-back'].includes(to) ||
    typeof label !== 'string' ||
    !/^C17 · [AB][0-9]{2}$/.test(label)
  ) {
    throw Error('Choose a listed endpoint and a C17 jack label.')
  }
  for (const [before, after] of [
    ['from: sw_a.port-front\n      to: build.port-back', 'from: ' + from + '\n      to: ' + to],
    ['label: C17 · A08', 'label: ' + label],
  ]) {
    if (src.split(before).length !== 2)
      throw Error('C17 baseline changed. Review the patch manually.')
    src = src.replace(before, after)
  }
  return src
}

export async function propose({
  path,
  output,
  server = 'isotopo-mcp',
  candidate,
  patch,
  audit = [],
  handoff = false,
}) {
  const raw = await fileText(path)
  const { value: input, replace } = projectFields(raw)
  const base = JSON.parse(await fileText(join(fixtures, 'before.isotopo.json')))
  const ticket = JSON.parse(await fileText(join(fixtures, 'ticket.json')))
  const approved = { ...base, source: moveCable(base.source) }
  if (same(input, approved)) return { status: 'already-applied', saved: false }
  if (!same(input, base))
    throw Error('This is not the clean C17 baseline. Keep your edits and review separately.')
  // Refuse an existing output (including a symlink) before invoking any tool.
  // The exclusive mkdir below also catches concurrent proposals.
  try {
    await lstat(output)
    throw Error('Proposal directory already exists. Review the existing files first.')
  } catch (error) {
    if (error.code !== 'ENOENT') throw error
  }
  const identity = await realpath(path)
  const temp = await mkdtemp(join(tmpdir(), 'c17-'))
  try {
    return await withServer(server, audit, async (call, tools) => {
      for (const name of ['iso_capabilities', 'iso_design', 'iso_review', 'iso_motion']) {
        if (!tools.has(name)) throw Error('Required MCP tool unavailable: ' + name)
      }
      await call('iso_capabilities', { section: 'quickstart' })
      let after = candidate
      if (after === undefined) {
        const preview = await call('iso_design', {
          dsl: moveCable(base.source, patch),
          format: base.format,
          previous: base.layout_state,
          output_dir: temp,
        })
        if (preview.defects?.length || preview.issues?.length)
          throw Error('Review design diagnostics before continuing.')
        after = JSON.parse(await fileText(join(temp, 'project.isotopo.json')))
      }
      const check = await call('iso_review', { before: base, after, expect: ticket })
      const { routes, connections } = check.report
      if (
        check.status !== 'pass' ||
        check.unverified?.length ||
        check.violations?.length ||
        routes.unchanged !== 8 ||
        connections.preserved !== 8 ||
        !same(after, approved)
      ) {
        const endpointMismatch =
          !same(connections.added, ticket.connections.add) ||
          !same(connections.removed, ticket.connections.remove)
        return {
          status: 'rejected',
          saved: false,
          endpointStatus: endpointMismatch ? 'violation' : 'pass',
          policyStatus: check.status,
          unchanged: routes.unchanged,
          reason: endpointMismatch
            ? 'Check the C17 endpoints.'
            : !same(after.layout_state, base.layout_state)
              ? 'The saved layout changed.'
              : 'Only the endpoint pair and the C17 · B08 label may change.',
        }
      }
      const replay = await call('iso_motion', {
        action: 'changes',
        baseline: base,
        project: after,
        expect: ticket,
        artifact: 'player.html',
      })
      if (
        replay.artifact?.name !== 'player.html' ||
        !replay.artifact.data ||
        replay.review?.status !== 'pass'
      )
        throw Error('Missing verified replay.')
      const project = replace({ source: after.source })
      const views = handoff
        ? await officeViews(call, {
            project: after,
            scratch: temp,
            hasIsometric: candidate === undefined,
            candidate: project,
            baseline: raw,
          })
        : null
      const verifyRevision = async () => {
        if ((await realpath(path)) !== identity || (await fileText(path)) !== raw)
          throw Error('The project changed. Discard this proposal and reload.')
      }
      await verifyRevision()
      const report = {
        status: 'pending-review',
        saved: false,
        baseline: digest(raw),
        source: digest(after.source),
        unchanged: routes.unchanged,
        ...(views && {
          artifacts: Object.keys(views),
          changes: connections,
          moved: check.report.nodes.moved?.length ?? 0,
          unverified: check.unverified ?? [],
          limitations: ['Physical cabling, VLAN settings and service availability were not tested.'],
        }),
      }
      await mkdir(output, { mode: 0o700 })
      const put = (name, data) => writeFile(join(output, name), data, { flag: 'wx', mode: 0o600 })
      const json = (data) => JSON.stringify(data, null, 2) + '\n'
      await put('candidate.isotopo.json', project)
      await put('review.json', json(check))
      await put('player.html', replay.artifact.data)
      if (views) for (const [name, data] of Object.entries(views)) await put(name, data)
      await verifyRevision()
      await put('proposal.json', json({ ...report, audit }))
      return report
    })
  } finally {
    await rm(temp, { recursive: true, force: true })
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [path, output] = process.argv.slice(2)
  if (!path || !output) throw Error('Pass the baseline project and a new proposal directory.')
  const audit = []
  const result = await propose({
    path: resolve(path),
    output: resolve(output),
    server: process.env.ISOTOPO_MCP_BINARY,
    handoff: true,
    audit,
  })
  console.log(JSON.stringify({ ...result, audit }, null, 2))
  if (result.status === 'rejected') process.exitCode = 1
}
