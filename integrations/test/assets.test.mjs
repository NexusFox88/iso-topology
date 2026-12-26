import { test } from 'node:test'
import assert from 'node:assert/strict'
import { mkdir, mkdtemp, writeFile, symlink, rm } from 'node:fs/promises'
import { join } from 'node:path'
import { tmpdir } from 'node:os'
import { createAssetResolver } from '../sdk/assets.js'

test('explicit local assets, rooted paths, cycles, sizes and font names', async (t) => {
  const dir = await mkdtemp(join(tmpdir(), 'company graphics '))
  t.after(() => rm(dir, { recursive: true, force: true }))
  const root = join(dir, 'icons')
  await mkdir(root)
  const icon = '<svg xmlns="http://www.w3.org/2000/svg"><rect width="10" height="10"/></svg>'
  await writeFile(join(root, 'new.svg'), icon)
  await writeFile(join(dir, 'out.svg'), icon)
  await writeFile(join(root, 'big.svg'), Buffer.alloc(524289))
  const icons = {
    logo: { path: 'new.svg' },
    missing: { path: '../out.svg' },
    big: { path: 'big.svg' },
    stale: { path: 'new.svg', sha256: 'invalid' },
    web: { path: 'https://example.invalid/logo.svg' },
  }
  if (process.platform !== 'win32') {
    await symlink(join(dir, 'out.svg'), join(root, 'link.svg'))
    icons.link = { path: 'link.svg' }
  }
  const resolver = await createAssetResolver(root, {
    icons,
    aliases: { a: 'b', b: 'a', brand: 'logo' },
  })
  assert.equal(
    (await resolver.icon('brand')).uri,
    'data:image/svg+xml;base64,' + Buffer.from(icon).toString('base64'),
  )
  for (const name of ['missing', 'web', 'a', 'unknown', ...(icons.link ? ['link'] : [])])
    await assert.rejects(resolver.icon(name), { code: 'assetDenied' })
  assert.throws(() => resolver.font('Secret font'), { code: 'assetDenied' })
  assert.equal(resolver.font('Source Sans Pro'), 'Source Sans Pro')
  await assert.rejects(resolver.icon('big'), { code: 'limitExceeded' })
  await assert.rejects(resolver.icon('stale'), { code: 'conflict' })
})
