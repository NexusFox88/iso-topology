import test from 'node:test'
import assert from 'node:assert/strict'
import { envelope, nodeLocations, problemRanges } from '../vscode/source.mjs'

test('the project shell survives edits, including exact floating point spellings', () => {
  const sample =
    '{\r\n  "version":1,"source":"# note\\r\\nnodes: {}", "x":1.5000, "custom":{"source":"keep"}\r\n}'
  const edit = envelope(sample)
  assert.equal(edit.replace(edit.source), sample)
  assert.equal(edit.replace(edit.source.replace('note', '备注')), sample.replace('note', '备注'))
  assert.throws(() => envelope('{"version":1,"source":"a","source":"b"}'))
  assert.throws(() => envelope('{"version":2,"source":"test"}'))
})
test('look up by ID in the original UTF-16 document, not by duplicate label', () => {
  const src =
    'nodes:\r\n  scene:\r\n    parts:\r\n      - {label: 服务, id: first}\r\n      - {label: 服务, id: second}\r\n'
  const ids = nodeLocations(src)
  assert.deepEqual(
    ids.map((x) => x.id),
    ['first', 'second'],
  )
  for (const part of ids) assert.equal(src.slice(part.start, part.end), part.id)
})

test('diagnostics point to the bad scalar in a draft and its escaped project', () => {
  const text =
    '# 🖧 机房\r\nnodes:\r\n  scene:\r\n    parts:\r\n      - {id: api, label: 服务, shape: rectangle}\r\n      - {id: db, label: 服务, shape: 未知}\r\n    connectors: [{from: api, to: absent}]\r\n'
  const issues = [
    { path: 'nodes.scene.parts[1].shape', message: 'unknown shape' },
    { path: 'nodes.scene.connectors[0].to', message: 'unknown endpoint' },
    { path: '$ (line 6)', message: 'unknown key "label"' },
  ]
  const project = JSON.stringify({ source: text }).replace('未知', '\\u672a知')
  for (const source of [text, project]) {
    const ranges = problemRanges(source, issues, source === project)
    assert.deepEqual(
      ranges.map(({ start, end }) => source.slice(start, end)),
      [source === project ? '\\u672a知' : '未知', 'absent', 'label'],
    )
    assert.equal(ranges[2].start, source.lastIndexOf('label'))
    assert.deepEqual(problemRanges(source, [], true), [])
  }
})
test('malformed source still yields a selectable range', () => {
  const raw = 'nodes: [broken'
  const [issue] = problemRanges(raw, [{ path: 'source', message: 'Cannot parse' }])
  assert.ok(issue.start >= 0 && issue.start <= raw.length)
})

test('only project files default to the visual editor', async () => {
  const { readFile } = await import('node:fs/promises')
  const manifest = JSON.parse(await readFile(new URL('../vscode/package.json', import.meta.url), 'utf8'))
  const { languages, customEditors, menus } = manifest.contributes
  const language = languages.find((entry) => entry.extensions.includes('.isotopo.json'))
  assert.ok(manifest.activationEvents.includes('onLanguage:' + language.id))
  assert.equal(customEditors.find((e) => e.viewType === 'isoTopology.visual').priority, 'default')
  assert.deepEqual(customEditors[0].selector, [{ filenamePattern: '*.isotopo.json' }])
  for (const menu of ['explorer/context', 'commandPalette', 'editor/title']) {
    const entry = menus[menu].find((e) => e.command === 'isoTopology.openDiagram')
    assert.match(entry.when, /isWorkspaceTrusted/)
  }
})
