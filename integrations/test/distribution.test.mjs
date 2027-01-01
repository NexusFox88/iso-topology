import { verifyPackedFiles } from '../distribution/sdk-files.mjs'
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { createHash, generateKeyPairSync, sign } from 'node:crypto'
import { mkdtemp, mkdir, readFile, rm, symlink, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'

const verify = fileURLToPath(new URL('../distribution/verify.mjs', import.meta.url))
const sha = (data) => createHash('sha256').update(data).digest('hex')
const name = '@nexusfox88/iso-topology-sdk'
const sdk = new URL('../sdk/', import.meta.url)
const { version } = JSON.parse(await readFile(new URL('package.json', sdk), 'utf8'))
const tar = 'nexusfox88-iso-topology-sdk-' + version + '.tgz'

test('The SDK quickstart pins the packaged version and links outside npm to public resources', async () => {
  const guide = await readFile(new URL('README.md', sdk), 'utf8')
  const preview = 'https://github.com/NexusFox88/iso-topology/releases/download/sdk-v' + version + '/'
  assert.ok(guide.includes('npm install --save-exact ' + name + '@' + version + '\n'))
  assert.ok(guide.includes(preview + 'SHA256SUMS)'))
  assert.ok(guide.includes(preview + 'SDK-preview.zip)'))
  assert.doesNotMatch(guide, /\]\(\.\.?\//)
  const cli = '0.36.0'
  assert.ok(guide.includes('https://raw.githubusercontent.com/NexusFox88/iso-topology/v' + cli +
    '/docs/assets/office-network/office-network.isotopo.json)'))
  assert.ok(guide.includes('https://github.com/NexusFox88/iso-topology/tree/v' + cli + ')'))
  const release = 'https://github.com/NexusFox88/iso-topology/releases/download/v' + cli + '/'
  assert.ok(guide.includes(release + 'checksums.txt)'))
  assert.ok(guide.includes('main.buildVersion=v' + cli + '"'))
  for (const target of ['darwin_arm64.tar.gz', 'linux_amd64.tar.gz', 'windows_amd64.zip']) {
    assert.ok(guide.includes(release + 'isotopo_' + cli + '_' + target + ')'))
  }
})

async function kit(t) {
  const root = await mkdtemp(join(tmpdir(), 'SDK preview '))
  t.after(() => rm(root, { recursive: true, force: true }))
  const dir = join(root, 'kit')
  await mkdir(join(dir, 'public/renderer/LICENSES'), { recursive: true })
  const bytes = {
    'package.json': JSON.stringify({ dependencies: { [name]: 'file:./' + tar } }),
    [tar]: 'local tarball',
    'public/index.html': 'office',
    'public/renderer/LICENSES/LICENSE': 'notice',
  }
  for (const [path, data] of Object.entries(bytes)) await writeFile(join(dir, path), data)
  const manifest = {
    name,
    version,
    protocol: 1,
    integrity: 'sha512-' + createHash('sha512').update(bytes[tar]).digest('base64'),
    files: Object.fromEntries(Object.entries(bytes).map(([path, data]) => [path, sha(data)])),
  }
  const index = join(dir, 'checksums.json')
  const data = JSON.stringify(manifest)
  await writeFile(index, data)
  function check(expected, ...args) {
    const r = spawnSync(process.execPath, [verify, dir, ...args], {
      encoding: 'utf8',
      timeout: 15000,
    })
    if (expected) {
      assert.equal(r.status, 1, r.stdout)
      assert.match(r.stderr, expected)
    } else {
      assert.equal(r.status, 0, r.stderr)
      assert.match(r.stdout, /files verified/)
    }
  }
  return { root, dir, index, data, check, pin: ['--sha256', sha(data)] }
}

test('verify a clean kit against a trusted digest before install and reject local changes', async (t) => {
  const { dir, index, data, check, pin } = await kit(t)
  check(/Usage/)
  check(/trusted build/, '--sha256', '0'.repeat(64))
  check(null, ...pin)
  await writeFile(join(dir, '.npmrc'), 'unexpected')
  check(/Unexpected file.*npmrc/, ...pin)
  await rm(join(dir, '.npmrc'))
  await writeFile(join(dir, tar), 'new package')
  check(/File changed.*tgz/, ...pin)
  await rm(join(dir, tar))
  check(/Missing file.*tgz/, ...pin)
  assert.equal(await readFile(index, 'utf8'), data)
})

test('signed kit requires external public key, detached signature and exact build pin', async (t) => {
  const { root, dir, index, data, check, pin } = await kit(t)
  const { publicKey, privateKey } = generateKeyPairSync('ed25519')
  const key = join(root, 'trusted.pem')
  const sig = join(root, 'approval.sig')
  const pem = publicKey.export({ type: 'spki', format: 'pem' })
  await writeFile(key, pem)
  await writeFile(sig, sign(null, Buffer.from(data), privateKey))
  const signed = ['--key', key, '--signature', sig]
  check(null, ...pin, ...signed)
  check(/both --key and --signature/, ...pin, '--key', key)
  await writeFile(join(dir, 'key.pem'), pem)
  check(/outside the kit/, ...pin, '--key', join(dir, 'key.pem'), '--signature', sig)
  await rm(join(dir, 'key.pem'))
  await writeFile(index, data + '\n')
  check(/Invalid Ed25519/, '--sha256', sha(data + '\n'), ...signed)
  await writeFile(index, data)
  await writeFile(sig, Buffer.alloc(64))
  check(/Invalid Ed25519/, ...pin, ...signed)
})

test('check npm integrity and reject mixed local version bindings', async (t) => {
  const { dir, index, data, check } = await kit(t)
  const manifest = JSON.parse(data)
  async function rewrite(changes) {
    const next = JSON.stringify({ ...manifest, ...changes })
    await writeFile(index, next)
    return ['--sha256', sha(next)]
  }
  check(/integrity mismatch/, ...(await rewrite({ integrity: 'wrong' })))
  const config = JSON.stringify({ dependencies: { [name]: 'latest' } })
  await writeFile(join(dir, 'package.json'), config)
  manifest.files['package.json'] = sha(config)
  check(/matching local tarball/, ...(await rewrite({})))
})

test('reject redirected folders without following them', async (t) => {
  const { root, dir, check, pin } = await kit(t)
  await rm(join(dir, 'public'), { recursive: true })
  await symlink(root, join(dir, 'public'), 'junction')
  check(/Unexpected file or link.*public/, ...pin)
})

test('SDK publishes only the declared source, types, website style and protocol files', async () => {
  const spec = JSON.parse(await readFile(new URL('../sdk/package.json', import.meta.url), 'utf8'))
  assert.ok(spec.files.includes('LICENSE'))
  for (const path of Object.values(spec.exports))
    assert.ok(spec.files.includes(path.slice(2)), path)
  const files = [...spec.files, 'README.md', 'package.json'].map((path) => ({ path }))
  verifyPackedFiles(spec, files)
  assert.equal(spec.exports['./website.css'], './website.css')
  assert.throws(
    () => verifyPackedFiles(spec, files.filter((f) => f.path !== 'website.css')),
    /Missing SDK file: website\.css/,
  )
  for (const path of ['other.css', 'dist/website.css', 'private.txt']) {
    const expanded = { ...spec, files: [...spec.files, path] }
    assert.throws(() => verifyPackedFiles(expanded, [...files, { path }]), /Unexpected package file/)
  }
  assert.throws(() => verifyPackedFiles(spec, [...files, { path: 'website.css' }]), /Unexpected package file/)
})
