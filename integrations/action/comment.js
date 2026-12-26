import { isDeepStrictEqual } from 'node:util'

const marker = '<!-- iso-topology:review:v1 -->'
const fields = ['added', 'removed', 'preserved', 'moved', 'unchanged']
const validSHA = (value) => typeof value === 'string' && /^[0-9a-f]{40}$/.test(value)
function current(expected, live) {
  if (
    live.state !== 'open' ||
    live.number !== expected.number ||
    live.base.sha !== expected.base ||
    live.head.sha !== expected.head ||
    live.base.repo.full_name !== expected.repository
  )
    throw Error('Review is stale. Rebuild from the current PR.')
}

// report is untrusted. Recompute in the base-owned job. Never interpolate paths,
// source, problem text, PR titles or the contents of the downloaded artifact.
export async function reconcile({ enabled = false, expected, report, recompute, api } = {}) {
  if (enabled !== true) return 'disabled'
  if (
    !validSHA(expected.base) ||
    !validSHA(expected.head) ||
    !Number.isSafeInteger(expected.number) ||
    expected.number < 1 ||
    !/^[a-z0-9_.-]+\/[a-z0-9_.-]+$/i.test(expected.repository)
  )
    throw Error('Expected a trusted PR identity.')
  current(expected, await api.pull())
  const verified = await recompute(expected.base, expected.head)
  if (
    !isDeepStrictEqual(report, verified) ||
    verified.base !== expected.base ||
    verified.head !== expected.head ||
    !['pass', 'violation'].includes(verified.status) ||
    fields.some((k) => !Number.isSafeInteger(verified[k]) || verified[k] < 0)
  )
    throw Error('Unverified report.')
  const body = [
    marker,
    '**Diagram review · ' + verified.status + '**',
    '',
    fields.map((key) => key + ' ' + verified[key]).join(' · '),
    '',
    'Reviewed `' + expected.head + '` against `' + expected.base + '`.',
  ].join('\n')
  const matches = (await api.comments()).filter(
    (c) =>
      c.user?.login === 'github-actions[bot]' &&
      c.user.type === 'Bot' &&
      c.body?.startsWith(marker + '\n'),
  )
  if (matches.length > 1) throw Error('More than one existing diagram summary.')
  const previous = matches[0]
  if (previous?.body === body) return 'unchanged'
  current(expected, await api.pull())
  if (previous) {
    if (!Number.isSafeInteger(previous.id) || previous.id < 1) throw Error('Invalid comment id.')
    await api.update(previous.id, body)
    return 'updated'
  }
  await api.create(body)
  return 'created'
}

// Only instantiate in an explicitly enabled trusted job. No event listeners,
// default token, or writable workflow are installed by this package.
export function githubComments({ repository, number }, token) {
  const [owner, repo] = repository.split('/')
  if (
    !token ||
    !Number.isSafeInteger(number) ||
    number < 1 ||
    !owner ||
    !repo ||
    [owner, repo].some((s) => !/[a-z0-9]/i.test(s) || !/^[a-z0-9_.-]+$/i.test(s))
  )
    throw Error('Missing GitHub configuration.')
  const request = async (path, method = 'GET', body) => {
    const response = await fetch('https://api.github.com/repos/' + owner + '/' + repo + path, {
      method,
      headers: {
        accept: 'application/vnd.github+json',
        authorization: 'Bearer ' + token,
        'content-type': 'application/json',
      },
      body: body === undefined ? undefined : JSON.stringify({ body }),
      redirect: 'error',
      signal: AbortSignal.timeout(15000),
    })
    if (!response.ok) throw Error('GitHub request failed (' + response.status + ').')
    return response.json()
  }
  const path = '/issues/' + number + '/comments'
  return {
    pull: () => request('/pulls/' + number),
    async comments() {
      const comments = []
      for (let page = 1; page <= 50; page++) {
        const batch = await request(path + '?per_page=100&page=' + page)
        comments.push(...batch)
        if (batch.length < 100) return comments
      }
      throw Error('Comment limit reached. Skipping update.')
    },
    update: (id, body) => request('/issues/comments/' + id, 'PATCH', body),
    create: (body) => request(path, 'POST', body),
  }
}
