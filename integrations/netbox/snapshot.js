// Collect all pages before returning a snapshot. Never follow a server-provided
// URL with a credential or accept a partial inventory as a new baseline.
export const resources = {
  sites: 'dcim/sites',
  locations: 'dcim/locations',
  racks: 'dcim/racks',
  devices: 'dcim/devices',
  interfaces: 'dcim/interfaces',
  cables: 'dcim/cables',
  vlans: 'ipam/vlans',
  addresses: 'ipam/ip-addresses',
}
const validVersion = (version) => /^4\.\d+(?:\.\d+)?$/.test(version)
const fail = (message) => {
  throw Error(message)
}
export function validate(snapshot) {
  if (!validVersion(snapshot?.version) || snapshot.complete !== true)
    fail('A complete NetBox 4 snapshot is required.')
  for (const key of Object.keys(resources)) {
    const records = snapshot[key]
    if (!Array.isArray(records) || records.length > 10000)
      fail('Missing or oversized collection: ' + key)
    const ids = new Set()
    for (const item of records) {
      if (!Number.isSafeInteger(item?.id) || item.id <= 0 || ids.has(item.id))
        fail('Missing or duplicate ID in ' + key)
      ids.add(item.id)
    }
  }
  return snapshot
}

export async function collect(url, token, request = fetch) {
  const base = new URL(url)
  if (
    !token ||
    base.protocol !== 'https:' ||
    base.username ||
    base.password ||
    base.search ||
    base.hash ||
    !base.pathname.endsWith('/api/')
  )
    fail('Supply a read-only token and an HTTPS /api/ URL.')
  const snapshot = {}
  let remaining = 16 * 1024 * 1024
  for (const [name, path] of Object.entries(resources)) {
    const entries = (snapshot[name] = [])
    let total,
      limit = 100
    for (let page = 0; page < 200; page++) {
      const target = new URL(path + '/', base)
      target.search = new URLSearchParams({ limit, offset: entries.length })
      try {
        const response = await request(target, {
          method: 'GET',
          headers: { Accept: 'application/json', Authorization: 'Bearer ' + token },
          redirect: 'error',
          signal: AbortSignal.timeout(15000),
        })
        if (!response.ok) fail('status')
        const version = response.headers.get('API-Version')
        if (!validVersion(version) || (snapshot.version && snapshot.version !== version))
          fail('version')
        snapshot.version = version
        const parts = []
        for await (const chunk of response.body) {
          remaining -= chunk.byteLength
          if (remaining < 0) fail('size')
          parts.push(chunk)
        }
        const { count, results, next } = JSON.parse(Buffer.concat(parts).toString('utf8'))
        if (
          !Number.isSafeInteger(count) ||
          count < 0 ||
          count > 10000 ||
          count !== (total ?? count) ||
          !Array.isArray(results)
        )
          fail('count')
        total = count
        entries.push(...results)
        if (next === null && entries.length === total) break
        if (!next || !results.length || entries.length >= total || page === 199) fail('incomplete')
        const link = new URL(next, base)
        if (
          link.origin !== base.origin ||
          link.pathname !== target.pathname ||
          Number(link.searchParams.get('offset')) !== entries.length
        )
          fail('continuation')
        limit = results.length
      } catch {
        throw Error(
          'Cannot verify ' +
            name +
            ' page ' +
            (page + 1) +
            '. No snapshot created. Check permissions, API version and pagination.',
        )
      }
    }
  }
  return validate({ ...snapshot, complete: true })
}
