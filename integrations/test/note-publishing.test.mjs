import { test } from 'node:test'
import assert from 'node:assert/strict'
import { mkdtemp, readFile, writeFile, rm, readdir } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { publish, verifyGraph } from '../notes/publish.mjs'
import { publicProject } from '../wordpress/links.js'

const engine = {
  version: 'fixture',
  open: (source) => source,
  render: async (_, { projection }) => ({ svg: projection, nodes: [], labels: {} }),
}
const fence = '~~~isotopo\n{"src":"office.isotopo.json","alt":"Rack [A]"}\n~~~'
const original = ['周一', fence, '~~~js', 'code()', '~~~', fence, '周二', ''].join('\r\n')

async function note(t) {
  const path = await mkdtemp(join(tmpdir(), 'publish-notes-'))
  t.after(() => rm(path, { recursive: true, force: true }))
  const file = join(path, 'source.md')
  await writeFile(file, original)
  await writeFile(
    join(path, 'office.isotopo.json'),
    JSON.stringify({ version: 1, format: 'yaml', source: 'private: true' }),
  )
  return { file, output: join(path, 'notes') }
}

test('Joplin replaces only diagram fences and shares one attachment for repeated views', async (t) => {
  const { file, output } = await note(t)
  await publish(file, output, engine, Buffer.from)
  const [image] = await readdir(join(output, 'joplin/images'))
  assert.deepEqual(await readdir(join(output, 'joplin/images')), [image])
  const text = await readFile(join(output, 'joplin/Architecture.md'), 'utf8')
  assert.equal(text, original.replaceAll(fence, '![Rack \\[A\\]](images/' + image + ')'))
  assert.equal(await readFile(file, 'utf8'), original)
  await assert.rejects(publish(file, output, engine, Buffer.from), /EEXIST/)
  await writeFile(file, '~~~isotopo\nsource\n')
  await assert.rejects(publish(file, output, engine, Buffer.from), /complete top-level/)
})

test('Logseq follows moved diagram blocks, reports stale or ambiguous targets and never edits the graph', async (t) => {
  const { file, output } = await note(t)
  await publish(file, output, engine, Buffer.from)
  const page = join(output, 'logseq/pages/Diagrams.md')
  const destination = join(output, 'logseq/pages/Operations.md')
  const [a, b, c, d] = (await readFile(page, 'utf8')).split('\n')
  const target = '- Preserve above\n' + a + '\n' + b + '\n- Preserve below\n'
  await writeFile(page, c + '\n' + d + '\n')
  await writeFile(destination, target)
  const [moved, still] = await verifyGraph(output)
  assert.notEqual(moved.id, still.id)
  assert.equal(moved.page, 'Operations.md')
  assert.equal(still.page, 'Diagrams.md')
  assert.equal(await readFile(destination, 'utf8'), target)
  for (const changed of [target + target, '~~~\n' + target + '~~~\n', '- Removed\n']) {
    await writeFile(destination, changed)
    await assert.rejects(verifyGraph(output), /Missing or ambiguous/)
    assert.equal(await readFile(destination, 'utf8'), changed)
  }
  await writeFile(destination, target.replace('assets/', 'private/'))
  await assert.rejects(verifyGraph(output), /image for block/)
  await writeFile(destination, target)
  const root = join(output, 'logseq/assets')
  await writeFile(join(root, (await readdir(root))[0]), 'changed')
  await assert.rejects(verifyGraph(output), /attachment changed/)
})

test('Logseq checks the visible index, including legacy references, independently of other pages', async (t) => {
  const { file, output } = await note(t)
  await publish(file, output, engine, Buffer.from)
  const pages = join(output, 'logseq/pages')
  const index = join(pages, 'Diagram index.md')
  const ids = JSON.parse(await readFile(join(output, 'blocks.json'), 'utf8')).map((e) => e.id)
  const legacy = ids.map((id) => '- ((' + id + '))\n').join('')
  const embeds = ids.map((id) => '- {{embed ((' + id + '))}}\n').join('')
  assert.equal(await readFile(index, 'utf8'), embeds)
  await writeFile(join(pages, 'Other.md'), legacy + embeds)
  await writeFile(index, legacy)
  assert.deepEqual((await verifyGraph(output)).map((item) => item.id), ids)
  for (const hidden of [
    embeds.split('\n')[1],
    '~~~\n' + embeds + '~~~\n',
    '<!--\n' + legacy + '-->\n',
    embeds.replace('}}', ''),
  ]) {
    await writeFile(index, hidden)
    await assert.rejects(verifyGraph(output), new RegExp('Diagram index.md.*' + ids[0]))
    assert.equal(await readFile(index, 'utf8'), hidden)
  }
  await rm(index)
  await assert.rejects(verifyGraph(output), /Diagram index\.md/)
})

test('WordPress only saves explicit public project links without embedded credentials or query strings', () => {
  const url = 'https://example.org/network.isotopo.json'
  assert.equal(publicProject(url), url)
  for (const value of [
    undefined,
    '',
    url + '?signed=true',
    url + '#token',
    'https://user:pass@host/file.isotopo.json',
    'http://example.org/network.isotopo.json',
    'file:///private.isotopo.json',
    'javascript:alert(1)',
    'https://example.org/network.png',
  ]) {
    assert.equal(publicProject(value), '')
  }
})
