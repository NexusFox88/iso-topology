// Offline compatibility exercise. The temporary signing key never leaves this process.
import { spawnSync } from 'node:child_process'
import { generateKeyPairSync, sign } from 'node:crypto'
import { readFileSync, writeFileSync, mkdirSync, existsSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import assert from 'node:assert/strict'

const dir = fileURLToPath(new URL('.', import.meta.url))
const example = (name) => join(dir, name)
const out = resolve(process.argv[2] || 'example-build')
mkdirSync(out, { mode: 0o700 })
function save(name, data) {
  writeFileSync(join(out, name), JSON.stringify(data, null, 2) + '\n', { flag: 'wx', mode: 0o600 })
}
function run(code, ...args) {
  const { status, stdout, stderr } = spawnSync(process.execPath, [example('../cli.js'), ...args], {
    cwd: out,
    encoding: 'utf8',
  })
  assert.equal(status, code, stderr)
  return stdout
}
const manifest = { ...JSON.parse(run(0, 'example', 'compose')), id: 'example-shop' }
save('shop.json', manifest)
const { pin } = JSON.parse(run(0, 'check', 'shop.json'))
const keys = generateKeyPairSync('ed25519')
const data = readFileSync(join(out, 'shop.json'))
save('approval.json', {
  pin,
  id: manifest.id,
  version: manifest.version,
  signer: 'test',
  signature: sign(null, data, keys.privateKey).toString('base64'),
})
save('trust.json', {
  keys: { test: keys.publicKey.export({ type: 'spki', format: 'pem' }) },
  revoked: [],
})
const env = ['catalog', 'trust.json', 'approval.json']
save('modified.json', { ...manifest, version: '1.0.1' })
run(1, 'install', ...env, 'modified.json')
save('unsupported.json', { ...manifest, protocol: 99 })
run(1, 'check', 'unsupported.json')
run(0, 'install', ...env, 'shop.json')
run(0, 'inspect', ...env)
const graph = JSON.parse(run(0, 'run', ...env, example('input.yaml'), 'shop.isotopo.json'))
save('graph.json', graph)
assert.equal(graph.nodes.length, 2)
assert.deepEqual(
  graph.edges.map((e) => e.kind),
  ['depends_on'],
)
const rule = JSON.parse(readFileSync(example('rule.json')))
const db = graph.nodes.find((n) => n.sourceId === 'service/db').id
assert.deepEqual(rule.rules[0].databases, [db])
for (const [scope, expected] of [
  ['private', 'pass'],
  ['public', 'violation'],
  [undefined, 'unknown'],
]) {
  const file = expected + '.policy.json'
  rule.facts[db] = { exposure: scope }
  save(file, rule)
  const result = spawnSync(process.execPath, [example('../rules.cjs'), file, 'shop.isotopo.json'], {
    cwd: out,
    encoding: 'utf8',
  })
  assert.equal(result.status, expected === 'pass' ? 0 : 1, result.stdout + result.stderr)
  const evidence = JSON.parse(result.stdout)
  assert.equal(evidence.rules[0].status, expected)
  save(expected + '.json', evidence)
}
run(0, 'remove', ...env)
run(1, 'inspect', ...env)
assert.ok(!existsSync(join(out, 'catalog', pin + '.json')))
assert.ok(existsSync(join(out, 'shop.isotopo.json')))
save('compatibility.json', {
  id: manifest.id,
  version: manifest.version,
  pin,
  protocol: 1,
  checks: ['input', 'policy', 'install', 'integrity', 'remove'],
  badge: 'Protocol 1 · self-tested',
  official: false,
})
console.log(
  'Protocol 1 · self-tested. Tampering and incompatible input rejected. Three rule decisions checked. Removal left the project intact.',
)
