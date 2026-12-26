import { createHash, createPublicKey, verify } from 'node:crypto'
import { mkdir, readFile, writeFile, stat, unlink } from 'node:fs/promises'
import { join } from 'node:path'

export const digest = (data) => createHash('sha256').update(data).digest('hex')
const idPattern = /^[a-z][a-z0-9-]{0,47}$/
const versionPattern = /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/
const hex = /^[0-9a-f]{64}$/
const adapters = new Set([
  'netbox',
  'compose',
  'terraform',
  'kubernetes',
  'openapi',
  'otel',
  'dbt',
  'langgraph',
])
function assert(ok, reason) {
  if (!ok) throw Error(reason)
}
function exact(value, keys) {
  assert(
    value &&
      typeof value === 'object' &&
      !Array.isArray(value) &&
      Object.keys(value).length === keys.split(' ').length &&
      keys.split(' ').every((key) => Object.hasOwn(value, key)),
    'Unexpected or missing fields',
  )
}
export function validate(data) {
  assert(
    typeof data === 'string' && Buffer.byteLength(data) <= 65536,
    'Use a descriptor smaller than 64 KiB.',
  )
  const m = JSON.parse(data)
  exact(m, 'protocol id version kind permissions license input output resource sha256')
  assert(m.protocol === 1 && m.kind === 'adapter', 'Unsupported extension protocol or kind')
  assert(
    typeof m.id === 'string' &&
      idPattern.test(m.id) &&
      typeof m.version === 'string' &&
      versionPattern.test(m.version),
    'Invalid ID or version',
  )
  assert(
    ['MIT', 'Apache-2.0', 'BSD-3-Clause'].includes(m.license),
    'Missing or unsupported license',
  )
  assert(
    Array.isArray(m.permissions) && m.permissions.length === 0,
    'Adapters do not have permissions',
  )
  exact(m.resource, 'adapter')
  assert(
    adapters.has(m.resource.adapter) &&
      m.input === m.resource.adapter + '-snapshot/1' &&
      m.output === 'graph/1',
    'Unknown adapter or contract',
  )
  assert(digest(JSON.stringify(m.resource)) === m.sha256, 'Resource digest mismatch')
  return Object.freeze({
    ...m,
    resource: Object.freeze(m.resource),
    permissions: Object.freeze([]),
  })
}
export function descriptor(adapter) {
  const resource = { adapter }
  const data =
    JSON.stringify(
      {
        protocol: 1,
        id: adapter,
        version: '1.0.0',
        kind: 'adapter',
        permissions: [],
        license: 'Apache-2.0',
        input: adapter + '-snapshot/1',
        output: 'graph/1',
        resource,
        sha256: digest(JSON.stringify(resource)),
      },
      null,
      2,
    ) + '\n'
  validate(data)
  return data
}
export function review(data, approval, trust) {
  const m = validate(data)
  const pin = digest(data)
  const { signer, signature } = approval
  assert(
    hex.test(pin) && approval.pin === pin && approval.id === m.id && approval.version === m.version,
    'Unreviewed release or changed descriptor',
  )
  assert(
    Array.isArray(trust.revoked) && !trust.revoked.includes(pin) && !trust.revoked.includes(signer),
    'Revoked release or signer',
  )
  assert(typeof signer === 'string' && Object.hasOwn(trust.keys, signer), 'Untrusted signing key')
  const key = createPublicKey(trust.keys[signer])
  assert(
    key.asymmetricKeyType === 'ed25519' &&
      verify(null, Buffer.from(data), key, Buffer.from(signature, 'base64')),
    'Invalid signature',
  )
  return m
}
function location(root, pin) {
  assert(typeof pin === 'string' && hex.test(pin), 'Expected an exact SHA-256 pin')
  return join(root, pin + '.json')
}
// The caller supplies trusted approval records out of band. Nothing from the
// descriptor is used as a path, a module name, a command, or a key of trust.
export function catalog(root, trust) {
  async function load(approval) {
    const path = location(root, approval.pin)
    assert((await stat(path)).size <= 65536, 'Oversized descriptor')
    return review(await readFile(path, 'utf8'), approval, trust)
  }
  return {
    async install(data, approval) {
      const manifest = review(data, approval, trust)
      await mkdir(root, { recursive: true, mode: 0o700 })
      await writeFile(location(root, approval.pin), data, { flag: 'wx', mode: 0o600 })
      return manifest
    },
    load,
    async preview(active, next, data) {
      const from = await load(active)
      const to = review(data, next, trust)
      assert(from.id === to.id, 'Different extension ID')
      return {
        id: from.id,
        from: from.version,
        to: to.version,
        resourceChanged: from.sha256 !== to.sha256,
        contractChanged: from.input !== to.input || from.output !== to.output,
      }
    },
    async uninstall(pin) {
      await unlink(location(root, pin))
    },
  }
}
