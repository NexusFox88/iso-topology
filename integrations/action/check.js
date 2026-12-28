import { createHash } from 'node:crypto'
import { isDeepStrictEqual } from 'node:util'
import { writeFile, mkdir } from 'node:fs/promises'
import { join } from 'node:path'
import { sceneViewport } from '../sdk/targets.js'
import { displayVerdict, reviewPage, reviewReplay } from './report.js'

const sha256 = (source) => createHash('sha256').update(source).digest('hex')
const json = (object) => JSON.stringify(object, null, 2) + '\n'

// A policy can pin just topology, or also a reviewed source and layout.
// Never resolve this policy from the proposed branch.
export function evaluate(before, after, verification, policy) {
  const expected = JSON.parse(before.source)
  const current = JSON.parse(after.source)
  const problems = []
  const endpointStatus = verification.violations.some(({ rule }) => rule.startsWith('connections.'))
    ? 'violation'
    : 'pass'
  if (verification.status !== 'pass')
    problems.push(
      'Policy failed: ' + [...new Set(verification.violations.map((v) => v.rule))].join(', '),
    )
  if (verification.unverified.length) problems.push('Insufficient evidence.')
  if (policy.keepLayout && !isDeepStrictEqual(expected.layout_state, current.layout_state))
    problems.push('Saved layout changed.')
  if (policy.exactSourceSha256 && policy.exactSourceSha256 !== sha256(current.source))
    problems.push('Source includes changes outside the approved patch.')
  if (policy.keepMetadata) {
    const metadata = ({ source, layout_state, ...rest }) => rest
    if (!isDeepStrictEqual(metadata(expected), metadata(current)))
      problems.push('Project metadata changed.')
  }
  for (const label of policy.requiredLabels ?? []) {
    const matches = current.source
      .split(/\r?\n/)
      .filter((line) => line.trim() === 'label: ' + label)
    if (matches.length !== 1) problems.push('Expected exactly one label: ' + label)
  }
  const { nodes, connections, routes } = verification.report
  if (
    policy.unchangedRoutes !== undefined &&
    (routes.unchanged !== policy.unchangedRoutes ||
      routes.unverified?.length ||
      routes.changed?.length)
  )
    problems.push('The unchanged route set differs from the ticket.')
  return {
    status: problems.length ? 'violation' : 'pass',
    problems,
    endpointStatus,
    policyStatus: verification.status,
    before: sha256(before.source),
    after: sha256(after.source),
    added: connections.added?.length ?? 0,
    removed: connections.removed?.length ?? 0,
    preserved: connections.preserved,
    unchanged: routes.unchanged,
    moved: nodes.moved?.length ?? 0,
  }
}

export function validatePolicy(policy) {
  if (
    !policy?.expect ||
    typeof policy.expect !== 'object' ||
    Array.isArray(policy.expect) ||
    !Object.keys(policy.expect).length
  )
    throw new Error('Missing trusted verification rules.')
  const valid = {
    expect: () => true,
    unchangedRoutes: (v) => Number.isSafeInteger(v) && v >= 0,
    keepLayout: (v) => typeof v === 'boolean',
    keepMetadata: (v) => typeof v === 'boolean',
    requiredLabels: (v) =>
      Array.isArray(v) &&
      v.every((label) => typeof label === 'string' && label.trim() && !/[\r\n]/.test(label)),
    exactSourceSha256: (v) => typeof v === 'string' && /^[0-9a-f]{64}$/.test(v),
  }
  for (const [key, value] of Object.entries(policy))
    if (!Object.hasOwn(valid, key) || !valid[key](value))
      throw new Error('Invalid verification rule: ' + key)
}

export async function checkChange(engine, before, after, policy, output, revisions = null) {
  validatePolicy(policy)
  await mkdir(output, { recursive: false, mode: 0o700 })
  const save = (name, text) => writeFile(join(output, name), text, { flag: 'wx' })
  // The bridge only accepts data and returns a passive SVG. Run it before
  // producing the report, and never publish a partial successful check.
  const scenes = {}
  const views = {}
  for (const [name, doc] of [
    ['before', before],
    ['after', after],
  ]) {
    for (const projection of ['top', 'iso']) {
      const { svg, connections, model } = await engine.render(doc, { projection })
      if (projection === 'top') scenes[name] = connections ?? []
      if (!svg) throw new Error('Empty diagram.')
      const file = name + '-' + projection + '.svg'
      views[file] = { ...sceneViewport(svg), model, connections }
      await save(file, svg)
    }
  }
  const verification = await engine.verify(before, after, policy.expect)
  await save('verification.json', json(verification))
  const verdict = evaluate(before, after, verification, policy)
  const display = displayVerdict(
    verdict,
    verification.report,
    scenes.after,
    policy.requiredLabels,
    policy.expect.connections?.add,
  )
  const replay = before.source !== after.source && verdict.added + verdict.removed > 0
  if (replay) {
    const { files } = await engine.animateChanges(before, after)
    for (const [name, data] of Object.entries(reviewReplay(files, display))) await save(name, data)
  }
  if (revisions) {
    const { base, head } = revisions
    await save('receipt.json', json({ base, head, ...verdict, version: engine.version }))
  }
  await save('index.html', reviewPage(display, verification.report, scenes, replay, revisions, views))
  const summary = [
    '### Architecture review · ' + verdict.status,
    '',
    'Endpoints: ' +
      verdict.endpointStatus +
      ' · Added: ' +
      verdict.added +
      ' · Removed: ' +
      verdict.removed +
      ' · Preserved: ' +
      verdict.preserved +
      ' · Unchanged routes: ' +
      verdict.unchanged +
      ' · Moved: ' +
      verdict.moved,
    '',
    ...verdict.problems.map((message) => '- ' + message),
    '',
    'Unpack the review and open index.html to compare both projections.',
    ...(replay ? ['Open player.html to step through the change.'] : []),
    '',
  ].join('\n')
  await save('summary.md', summary)
  await save('result.json', json({ ...verdict, version: engine.version }))
  return { summary, verdict }
}
