import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { runInNewContext } from 'node:vm'
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { createHash } from 'node:crypto'
import { apply } from '../figma/canvas.js'
import { readHandoff } from '../figma/handoff.js'

const hash = value => createHash('sha256').update(value).digest('hex')
function drawing(rev, before) {
  const file = 'plan.svg'
  const project = JSON.stringify({ version: 1, source: rev })
  const svg = '<svg><text>' + rev + '</text></svg>'
  const sourceSha256 = hash(project)
  return {
    [file]: svg, 'project.isotopo.json': project,
    'baseline.isotopo.json': before?.['project.isotopo.json'],
    'layers.json': JSON.stringify({
      version: 1, source: 'project.isotopo.json', sourceSha256,
      frames: [{ file, layerId: 'iso-topology/plan.svg', sourceSha256, svgSha256: hash(svg) }],
    }),
  }
}
const initial = drawing('A08')
const files = drawing('B08', initial)
const original = readHandoff(initial, 'plan.svg', 'office')
const next = readHandoff(files, 'plan.svg', 'office')

function host(editorType) {
  let id = 0
  const api = {
    editorType,
    currentPage: { selection: [] },
    viewport: { center: { x: 100, y: 100 }, scrollAndZoomIntoView() {} },
    created: [],
    createFrame() {
      const node = {
        id: String(++id), type: 'FRAME', width: 100, height: 90,
        children: [], removed: false, meta: '',
        setPluginData(key, value) { this.meta = value },
        getPluginData() { return this.meta },
        resize(w, h) { this.width = w; this.height = h },
        rescale(k) { this.resize(this.width * k, this.height * k) },
        insertChild(index, child) { child.parent = this; this.children.splice(index, 0, child) },
        appendChild(child) { this.insertChild(this.children.length, child) },
        remove() {
          if (this.rejectRemove) throw Error('locked during update')
          this.removed = true
          if (this.parent) this.parent.children.splice(this.parent.children.indexOf(this), 1)
        },
        async exportAsync({ format }) {
          if (format === 'PNG') return new TextEncoder().encode(this.svg)
          if (api.onRead) api.onRead()
          return { document: { svg: this.svg, name: this.name, children: this.children.map(c => c.id) } }
        },
      }
      api.created.push(node)
      return node
    },
    createNodeFromSvg(svg) { return Object.assign(this.createFrame(), { svg }) },
  }
  return api
}

test('The Figma handoff verifies exact source and artwork bytes without embedding project text', () => {
  assert.equal(next.previous, original.sourceSha256)
  assert.equal(next.svgSha256, hash(files['plan.svg']))
  assert.ok(!('source' in next))
  for (const file of ['plan.svg', 'project.isotopo.json']) {
    assert.throws(() => readHandoff({ ...files, [file]: files[file] + ' ' }, 'plan.svg', 'office'),
      /different exports/)
  }
  assert.throws(() => readHandoff(files, 'plan.svg', ''), /stable name/)
})

for (const editor of ['figma', 'figjam']) {
  test(editor + ' contract: only the selected artwork changes and sibling notes remain', async () => {
    const api = host(editor)
    await apply(api, { action: 'insert', data: original })
    const [untouched] = api.currentPage.selection
    await apply(api, { action: 'insert', data: original })
    const [frame] = api.currentPage.selection
    const note = api.createFrame()
    frame.appendChild(note)
    const update = data => apply(api, { action: 'update', data, target: frame.id })
    for (const changed of [{ reference: 'other' }, { previous: '' }, { layerId: 'iso-topology/isometric.svg' }])
      await assert.rejects(update({ ...next, ...changed }), /same project/)
    await update(next)
    assert.equal(frame.children[0].svg, next.svg)
    assert.equal(frame.children[1], note)
    assert.equal(untouched.children[0].svg, original.svg)
    await assert.rejects(update(next), /same project/)
  })
  test(editor + ' contract: manual edits, selection changes and failed replacements roll back', async () => {
    const api = host(editor)
    await apply(api, { action: 'insert', data: original })
    const [frame] = api.currentPage.selection
    const [art] = frame.children
    const prior = frame.meta
    const update = () => apply(api, { action: 'update', data: next, target: frame.id })
    art.svg = 'edited'
    await assert.rejects(update(), /edited/)
    art.svg = original.svg
    api.onRead = () => { api.currentPage.selection = [] }
    await assert.rejects(update(), /unlocked/)
    api.onRead = null
    api.currentPage.selection = [frame]
    art.rejectRemove = true
    await assert.rejects(update(), /locked during/)
    assert.equal(frame.meta, prior)
    assert.deepEqual(frame.children, [art])
    assert.equal(api.created.filter(n => !n.removed).length, 2)
  })
  test(editor + ' contract: a static copy needs an exact match to restore its lost link', async () => {
    const api = host(editor)
    const data = readHandoff({ 'plan.svg': original.svg }, 'plan.svg', '')
    await apply(api, { action: 'insert', data })
    const [frame] = api.currentPage.selection
    const target = frame.id
    await assert.rejects(apply(api, { action: 'update', data, target }), /Include/)
    await assert.rejects(apply(api, { action: 'relink', data: next, target }), /differs/)
    assert.equal(frame.meta, '')
    await apply(api, { action: 'relink', data: original, target })
    assert.equal(JSON.parse(frame.meta).sourceSha256, original.sourceSha256)
    assert.equal(frame.children.length, 1)
  })
}

test('The offline manifest and bundled controller load without Node, DOM or network globals', async t => {
  const out = mkdtempSync(join(tmpdir(), 'figma preview-'))
  t.after(() => rmSync(out, { recursive: true, force: true }))
  const build = fileURLToPath(new URL('../figma/build.mjs', import.meta.url))
  execFileSync(process.execPath, [build, out], { env: { ...process.env, FIGMA_PLUGIN_ID: '' } })
  const read = name => readFileSync(join(out, name), 'utf8')
  const manifest = JSON.parse(read('manifest.template.json'))
  assert.deepEqual(manifest.networkAccess.allowedDomains, ['none'])
  assert.deepEqual(manifest.editorType, ['figma', 'figjam'])
  for (const editor of manifest.editorType) {
    const figma = host(editor)
    const replies = []
    figma.ui = { postMessage: value => replies.push(value) }
    figma.showUI = html => assert.match(html, /Choose files/)
    figma.on = () => {}
    runInNewContext(read(manifest.main), { figma, __html__: read(manifest.ui) })
    await figma.ui.onmessage({ type: 'ready' })
    await figma.ui.onmessage({ type: 'apply', action: 'insert', data: original })
    assert.equal(replies[0].editor, editor)
    assert.equal(replies[1].error, undefined, replies[1].text)
    assert.equal(replies[2].reference, 'office')
  }
})
