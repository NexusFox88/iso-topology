// Run this from a trusted checkout, before installing or serving the unpacked kit.
import { createHash, createPublicKey, verify } from 'node:crypto'
import { createReadStream } from 'node:fs'
import { lstat, readdir, readFile, realpath } from 'node:fs/promises'
import { isAbsolute, join, relative, resolve, sep } from 'node:path'
import { parseArgs } from 'node:util'

const hex = /^[a-f0-9]{64}$/

async function checkKit(dir, pin, key, signature) {
  if (!hex.test(pin))
    throw Error('Supply the 64-character checksums.json SHA-256 from the trusted build.')
  if (!(await lstat(dir)).isDirectory()) throw Error('Unpack the kit into a new directory.')
  const index = join(dir, 'checksums.json')
  const info = await lstat(index)
  if (!info.isFile() || info.size > 256 * 1024) throw Error('Invalid checksums.json file.')
  const bytes = await readFile(index)
  if (createHash('sha256').update(bytes).digest('hex') !== pin)
    throw Error('checksums.json does not match the trusted build.')
  if (key !== undefined || signature !== undefined) {
    if (!key || !signature) throw Error('Supply both --key and --signature.')
    const path = relative(await realpath(dir), await realpath(key))
    if (!isAbsolute(path) && !path.startsWith('..' + sep))
      throw Error('Use a trusted public key outside the kit.')
    const publicKey = createPublicKey(await readFile(key))
    if (
      publicKey.asymmetricKeyType !== 'ed25519' ||
      !verify(null, bytes, publicKey, await readFile(signature))
    )
      throw Error('Invalid Ed25519 signature for checksums.json.')
  }

  const { name, version, protocol, integrity, files } = JSON.parse(bytes)
  if (
    name !== '@nexusfox88/iso-topology-sdk' ||
    protocol !== 1 ||
    typeof version !== 'string' ||
    !/^\d+\.\d+\.\d+(-[a-zA-Z0-9.-]+)?$/.test(version) ||
    !files ||
    typeof files !== 'object' ||
    Array.isArray(files)
  )
    throw Error('Expected an iso-topology SDK kit for bridge protocol 1.')
  const tar = 'nexusfox88-iso-topology-sdk-' + version + '.tgz'
  const pending = new Set(Object.keys(files))
  for (const path of [tar, 'package.json', 'public/index.html', 'public/renderer/LICENSES/LICENSE'])
    if (!pending.has(path)) throw Error('Incomplete kit index. Missing ' + path)

  // Derive every path from directory entries. Never open a path supplied by JSON.
  async function visit(folder, prefix) {
    for (const entry of await readdir(folder, { withFileTypes: true })) {
      const path = prefix + entry.name
      if (path === 'checksums.json') continue
      const file = join(folder, entry.name)
      if (entry.isDirectory() && [...pending].some((p) => p.startsWith(path + '/'))) {
        await visit(file, path + '/')
        continue
      }
      if (!entry.isFile() || !pending.delete(path)) throw Error('Unexpected file or link: ' + path)
      const sha = createHash('sha256')
      const npm = path === tar ? createHash('sha512') : null
      for await (const chunk of createReadStream(file)) {
        sha.update(chunk)
        npm?.update(chunk)
      }
      if (sha.digest('hex') !== files[path]) throw Error('File changed: ' + path)
      if (npm && 'sha512-' + npm.digest('base64') !== integrity)
        throw Error('npm integrity mismatch for ' + path)
    }
  }
  await visit(dir, '')
  if (pending.size) throw Error('Missing file: ' + pending.values().next().value)
  const config = JSON.parse(await readFile(join(dir, 'package.json'), 'utf8'))
  if (config.dependencies?.[name] !== 'file:./' + tar)
    throw Error('package.json must use the matching local tarball.')
  console.log(
    name,
    version,
    '·',
    Object.keys(files).length,
    'files verified ·',
    key ? 'SHA-256 and Ed25519' : 'SHA-256 only',
  )
}

try {
  const { positionals, values } = parseArgs({
    allowPositionals: true,
    options: { sha256: { type: 'string' }, key: { type: 'string' }, signature: { type: 'string' } },
  })
  if (positionals.length !== 1 || !values.sha256)
    throw Error('Usage: node verify.mjs KIT --sha256 HASH [--key PUBLIC.pem --signature FILE.sig]')
  await checkKit(resolve(positionals[0]), values.sha256, values.key, values.signature)
} catch (error) {
  console.error('Kit verification failed. ' + error.message)
  process.exitCode = 1
}
