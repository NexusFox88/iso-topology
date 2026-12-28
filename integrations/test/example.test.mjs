import assert from 'node:assert/strict'
import test from 'node:test'
import { mkdtemp, readFile, readdir, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { createExample } from '../vscode/example.mjs'

const assets = fileURLToPath(new URL('../../docs/assets/office-network/', import.meta.url))
const example = 'office-network.isotopo.json'

test('a trusted empty window offers the same example from File and the Command Palette', async () => {
  const manifest = JSON.parse(await readFile(new URL('../vscode/package.json', import.meta.url)))
  for (const menu of ['file/newFile', 'commandPalette']) {
    const item = manifest.contributes.menus[menu].find((i) => i.command === 'isoTopology.newExample')
    assert.match(item.when, /isWorkspaceTrusted && !virtualWorkspace/)
  }
})

test('new diagrams open an editable local copy and never overwrite a project', async (t) => {
  const dir = await mkdtemp(join(tmpdir(), 'New diagram '))
  t.after(() => rm(dir, { recursive: true, force: true }))
  const file = (fsPath) => ({ scheme: 'file', fsPath })
  let selected, prompts = 0
  const opened = [], errors = []
  const host = {
    workspace: { isTrusted: false, workspaceFolders: [{ uri: file(dir) }] },
    Uri: { file },
    window: {
      showSaveDialog({ defaultUri }) {
        prompts++
        assert.equal(defaultUri.fsPath, join(dir, example))
        return selected
      },
      showWarningMessage: (message) => errors.push(message),
      showErrorMessage: (message) => errors.push(message),
    },

  }
  const run = () => createExample(host, assets, (...args) => opened.push(args))
  await run()
  assert.equal(prompts, 0)
  host.workspace.isTrusted = true
  await run()
  assert.equal(prompts, 1)
  assert.deepEqual(errors, [])
  selected = file(join(dir, 'network.json'))
  await run()
  selected = { ...file(join(dir, example)), scheme: 'remote' }
  await run()
  assert.deepEqual(await readdir(dir), [])
  assert.equal(errors.length, 2)
  selected = file(join(dir, 'My network.isotopo.json'))
  await run()
  assert.deepEqual(await readFile(selected.fsPath), await readFile(join(assets, example)))
  await writeFile(selected.fsPath, 'existing project')
  await run()
  assert.match(errors.at(-1), /already exists/)
  assert.equal(await readFile(selected.fsPath, 'utf8'), 'existing project')
  assert.deepEqual(opened, [[selected, join(assets, example)]])
})

test('the local walkthrough opens the same copy command and waits for success', async () => {
  const { contributes, icon, files } = JSON.parse(await readFile(new URL('../vscode/package.json', import.meta.url)))
  const guide = contributes.walkthroughs.find((item) => item.id === 'office')
  assert.equal(guide.when, 'isWorkspaceTrusted && !virtualWorkspace')
  const [step] = guide.steps
  assert.match(step.description, /\(command:isoTopology\.newExample\)/)
  assert.deepEqual(step.completionEvents, ['onContext:isoTopology.exampleCreated'])
  assert.ok(files.includes(icon))
  assert.ok(files.includes(step.media.image))
  assert.equal(step.media.image, 'office-network.png')
})
