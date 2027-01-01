// Exercise the public install printed in the guides, outside the workspace.
import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

const version = '0.1.0'
const spec = `@nexusfox88/iso-topology-sdk@${version}`
const integrity = 'sha512-tbtXRYIyzFmaSy+Xu/SpQ0QXGUVoovGUMcONdPKmHl1dYxWh6zd6WOohxKkbY9ChXwGmcrVCWWyEUgFQkfUCNg=='
for (const file of [
  'docs/guides/website-map.mdx',
  'docs/zh/guides/website-map.mdx',
  'integrations/sdk/README.md',
]) {
  const commands = readFileSync(file, 'utf8').split('\n').filter(line =>
    line.startsWith('npm install ') && line.includes('iso-topology-sdk'))
  assert.deepEqual(commands, [`npm install --save-exact ${spec}`], file)
}

const cwd = mkdtempSync(join(tmpdir(), 'public-sdk-'))
try {
  writeFileSync(join(cwd, 'package.json'), '{"private":true,"type":"module"}')
  const config = join(cwd, 'empty.npmrc')
  writeFileSync(config, '')
  execFileSync('npm', ['install', '--save-exact', spec, '--ignore-scripts',
    '--no-fund', '--no-audit', '--registry=https://registry.npmjs.org/', '--userconfig', config, '--cache', join(cwd, 'cache')],
    { cwd, stdio: 'inherit' })
  const lock = JSON.parse(readFileSync(join(cwd, 'package-lock.json'), 'utf8'))
  const sdk = lock.packages['node_modules/@nexusfox88/iso-topology-sdk']
  assert.equal(sdk.version, version)
  assert.equal(new URL(sdk.resolved).hostname, 'registry.npmjs.org')
  assert.equal(sdk.integrity, integrity)
  execFileSync(process.execPath, ['--input-type=module', '-e', `
    import assert from 'node:assert/strict'
    import { createNativeEngine } from '@nexusfox88/iso-topology-sdk/node'
    import { compileWebsite } from '@nexusfox88/iso-topology-sdk/website'
    assert.equal(typeof compileWebsite, 'function')
    const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
    try {
      const source = (await import('node:fs')).readFileSync(0, 'utf8')
      const doc = engine.open(source)
      const views = []
      for (const projection of ['top', 'iso']) {
        const { nodes, svg } = await engine.render(doc, { projection })
        assert.equal(nodes.length, 9)
        assert.match(svg, /<svg/)
        views.push(svg)
      }
      assert.ok(views[0] !== views[1])
    } finally {
      engine.dispose()
    }
  `], { cwd, input: readFileSync('docs/assets/office-network/office-network.isotopo.json') })
  console.log('Public SDK install and both Office projections passed.')
} finally {
  rmSync(cwd, { recursive: true, force: true })
}
