import assert from 'node:assert/strict'
import test from 'node:test'
import { generateKeyPairSync, sign } from 'node:crypto'
import { mkdtemp, readFile, writeFile, rm } from 'node:fs/promises'
import { join } from 'node:path'
import { tmpdir } from 'node:os'
import { descriptor, validate, digest, catalog } from '../extensions/catalog.js'
import { convert } from '../extensions/adapter.js'
import { inventory } from '../netbox/inventory.js'
import { project } from '../netbox/project.js'
import { createNativeEngine } from '../sdk/node.js'
const read = (name) => readFile(new URL('../' + name, import.meta.url), 'utf8')
const original = await read('extensions/netbox.json')
const sample = JSON.parse(await read('netbox/example/office.json'))

test('Unknown protocols, permissions, dynamic code, undeclared resource fields and altered hashes fail closed', () => {
  assert.equal(descriptor('netbox'), original)
  const input = JSON.parse(original)
  for (const patch of [
    { protocol: 2 },
    { id: '../demo' },
    { permissions: ['http'] },
    { script: 'demo.js' },
    { resource: { adapter: 'netbox', entry: 'demo.js' } },
    { sha256: 'abc' },
    { license: '' },
    { input: 'anything' },
  ])
    assert.throws(() => validate(JSON.stringify({ ...input, ...patch })))
})

test('NetBox descriptor preserves IDs, ports, warnings and project bytes on either layer', () => {
  for (const data of [sample, { ...sample, cables: [...sample.cables, { id: 999 }] }]) {
    for (const layer of ['physical', 'logical']) {
      const actual = convert(original, data, { layer })
      const expected = inventory(data)
      assert.deepEqual(
        actual.edges.map((e) => e.interfaces),
        expected[layer].map((link) => link.interfaces),
      )
      assert.deepEqual(
        actual.nodes.slice(0, data.devices.length).map((n) => n.sourceId),
        expected.devices.map((d) => d.id),
      )
      assert.deepEqual(actual.warnings, expected.warnings)
      assert.deepEqual(actual.project, project(expected, layer))
    }
  }
})

test('Offline reviewed packages: install, preview, pin, revert, detect tampering, revoke, uninstall and reopen', async (t) => {
  const root = await mkdtemp(join(tmpdir(), 'local catalog '))
  t.after(() => rm(root, { recursive: true, force: true }))
  const { publicKey, privateKey } = generateKeyPairSync('ed25519')
  const trust = {
    keys: { maintainer: publicKey.export({ type: 'spki', format: 'pem' }) },
    revoked: [],
  }
  const local = catalog(root, trust)
  function approve(data) {
    const { id, version } = validate(data)
    return {
      pin: digest(data),
      id,
      version,
      signer: 'maintainer',
      signature: sign(null, Buffer.from(data), privateKey).toString('base64'),
    }
  }
  const a = approve(original)
  await assert.rejects(local.install(original, { ...a, signature: 'bad' }), /signature/)
  await assert.rejects(local.install(original, { ...a, signer: 'other' }), /Untrusted/)
  await local.install(original, a)
  const newer = original.replace('1.0.0', '1.1.0')
  const b = approve(newer)
  assert.equal((await local.preview(a, b, newer)).to, '1.1.0')
  await assert.rejects(local.load(b), /ENOENT/)
  await local.install(newer, b)
  assert.equal((await local.load(b)).version, '1.1.0')
  const pinned = await local.load(a)
  assert.equal(pinned.version, '1.0.0')
  const snapshot = convert(JSON.stringify(pinned), sample).project
  await writeFile(join(root, b.pin + '.json'), original)
  await assert.rejects(local.load(b), /changed descriptor/)
  trust.revoked.push(a.pin)
  await assert.rejects(local.load(a), /Revoked/)
  await local.uninstall(a.pin)
  await assert.rejects(local.load(a), /ENOENT/)
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  try {
    assert.equal((await engine.render(engine.open(JSON.stringify(snapshot)))).nodes.length, 5)
  } finally {
    engine.dispose()
  }
})
