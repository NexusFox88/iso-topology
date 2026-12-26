import { createHash } from 'node:crypto'
import { isDeepStrictEqual } from 'node:util'
import { writeFile, mkdir } from 'node:fs/promises'
import { join } from 'node:path'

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

export async function checkChange(engine, before, after, policy, output) {
  validatePolicy(policy)
  await mkdir(output, { recursive: false, mode: 0o700 })
  const save = (name, text) => writeFile(join(output, name), text, { flag: 'wx' })
  // The bridge only accepts data and returns a passive SVG. Run it before
  // producing the report, and never publish a partial successful check.
  for (const [name, doc] of [
    ['before', before],
    ['after', after],
  ]) {
    for (const projection of ['top', 'iso']) {
      const { svg } = await engine.render(doc, { projection })
      if (!svg) throw new Error('Empty diagram.')
      await save(name + '-' + projection + '.svg', svg)
    }
  }
  const verification = await engine.verify(before, after, policy.expect)
  await save('verification.json', json(verification))
  const verdict = evaluate(before, after, verification, policy)
  if (before.source !== after.source && verdict.added + verdict.removed > 0) {
    const { files } = await engine.animateChanges(before, after)
    for (const name of ['player.html', 'diagram.motion.svg', 'steps.txt', 'manifest.json'])
      await save(name, files[name])
  }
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
    'Open before/after SVGs to inspect the plan and isometric projections.',
    'For rewired connections, open player.html offline to step through the change.',
    '',
  ].join('\n')
  await save('summary.md', summary)
  await save('result.json', json({ ...verdict, version: engine.version }))
  return { summary, verdict }
}
