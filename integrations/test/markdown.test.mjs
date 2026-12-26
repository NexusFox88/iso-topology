import test from 'node:test'
import assert from 'node:assert/strict'
import { mkdtemp, copyFile, writeFile, rm, readFile } from 'node:fs/promises'
import { resolve, join } from 'node:path'
import { tmpdir } from 'node:os'
import { createCompiler } from '../sdk/markdown.js'
import { createNativeEngine } from '../sdk/node.js'

test('compile local diagrams once and invalidate only icon consumers', async (t) => {
  const root = await mkdtemp(join(tmpdir(), 'docs with spaces '))
  t.after(() => rm(root, { recursive: true, force: true }))
  const engine = await createNativeEngine({
    binary: resolve(process.env.ISOTOPO_BINARY ?? './isotopo'),
  })
  t.after(() => engine.dispose())
  const logo = (color) =>
    writeFile(
      join(root, 'mark.svg'),
      '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12"><rect width="12" height="12" fill="' +
        color +
        '"/></svg>',
    )
  await logo('#abc')
  const demo = await readFile(new URL('./three.yaml', import.meta.url), 'utf8')
  await writeFile(
    join(root, 'api.yaml'),
    demo.replace('label: API', 'label: API\n        icon: "asset:mark"'),
  )
  const office = new URL('../../docs/assets/office-network/', import.meta.url)
  await copyFile(new URL('office-network.isotopo.json', office), join(root, 'office.isotopo.json'))
  const fence = (content) => '~~~isotopo\n' + content + '\n~~~\n'
  const md =
    '# Review\n\n' +
    fence('{"src":"office.isotopo.json","projection":"top","alt":"A < B"}') +
    fence('{"src":"api.yaml","icons":{"mark":"mark.svg"}}') +
    '~~~js\nisotopo\n~~~\n'
  await writeFile(join(root, 'page.md'), md)
  const compiler = createCompiler({ root, engine, base: '/handbook/assets/' })
  const first = await compiler.compile('page.md', md)
  assert.equal(first.hits, 0)
  assert.equal(first.assets.size, 2)
  assert.equal(first.dependencies.length, 3)
  assert.match(first.markdown, /A &lt; B/)
  assert.match(first.markdown, /~~~js/)
  assert.match(first.markdown, /src="\/handbook\/assets\//)
  const [plan, logoSvg] = [...first.assets.values()]
  assert.equal(
    plan,
    (await readFile(new URL('office-network-flat.svg', office), 'utf8')).replaceAll('\r\n', '\n'),
  )
  assert.match(logoSvg, /data:image\/svg\+xml/)
  const second = await compiler.compile('page.md', md)
  assert.equal(second.hits, 2)
  await logo('#def')
  const third = await compiler.compile('page.md', md)
  assert.equal(third.hits, 1)
  assert.notEqual([...third.assets.values()][1], logoSvg)
  await assert.rejects(
    compiler.compile('page.md', '\n\n' + fence('{"src":"/outside"}')),
    /page.md:3/,
  )
  const loose = createCompiler({ root, engine, strict: false })
  const broken = fence('{"src":"https://example.invalid/input"}')
  const fallback = await loose.compile('page.md', broken)
  assert.equal(fallback.markdown, broken)
  assert.equal(fallback.issues.length, 1)
})
