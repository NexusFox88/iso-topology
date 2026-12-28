import { realpath } from 'node:fs/promises'
import { resolve } from 'node:path'
import { rasterize } from '../export/canvas.js'
import { makeViews, readProject, readViews, previewPath, reference } from './phone.mjs'

async function encode(svg) {
  const image = await rasterize(svg)
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(reader.result.split(',')[1])
    reader.onerror = () => reject(Error('Cannot encode the phone preview.'))
    reader.readAsDataURL(image)
  })
}

export async function savePhoneViews(plugin, note, blocks, raster = encode) {
  const { root, engine } = plugin
  const { vault } = plugin.app
  const projects = new Set(blocks.map((content) => reference(note, content).project))
  if (projects.size !== 1) throw Error('Open a note that links to a single project.')
  const [project] = projects
  const check = async (path) => {
    const expected = resolve(root, path)
    if ((await realpath(expected)) !== expected)
      throw Error('Choose a vault file without symlinks.')
  }
  await check(project)
  const { bytes, hash } = await readProject(vault, project)
  const path = previewPath(project, hash)
  if (vault.getFileByPath(path)) {
    await check(path)
    await readViews(vault, project, hash)
    return false
  }
  const text = await makeViews(engine, bytes, raster)
  await check(project)
  if ((await readProject(vault, project)).hash !== hash)
    throw Error('The project changed. Run Save phone views again.')
  // Only create a new, content-addressed file. Never replace an existing
  // preview, project or note, including one created while we rendered.
  if (await vault.adapter.exists(path)) throw Error('A preview already exists. Wait for sync.')
  await vault.create(path, text)
  await check(path)
  await readViews(vault, project, hash)
  return true
}
