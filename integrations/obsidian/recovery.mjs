import { realpath, stat } from 'node:fs/promises'
import { isAbsolute, resolve } from 'node:path'
import { compareViews } from '../sdk/changes.js'
import { allowVaultFile } from './blocks.mjs'

// The note authorized this particular file. A new occupant at the old path
// must not become the target of a comparison, a reload or a later save.
export async function checkSharedFile(plugin, file, path) {
  const current = () => file.path === path && plugin.app.vault.getFileByPath(path) === file
  if (!current() || isAbsolute(path) || /[:\\\0]/.test(path) || !allowVaultFile(path))
    throw Error('The project moved. Reopen it to continue.')
  const disk = resolve(plugin.root, path)
  if ((await realpath(disk)) !== disk || !current())
    throw Error('The project moved. Reopen it to continue.')
  const info = await stat(disk)
  if (!info.isFile() || info.size > 2097152 || !current())
    throw Error('Expected a local project up to 2 MiB.')
}

export async function readSharedProject(plugin, file, path) {
  await checkSharedFile(plugin, file, path)
  const source = await plugin.app.vault.read(file)
  await checkSharedFile(plugin, file, path)
  return source
}

// Compare each side to the exact version the editor opened (or last saved).
// A draft-to-disk diff alone would describe the user's rename as a reversal.
export async function compareDraft(engine, baseline, draft, shared, projection, signal) {
  const render = (source) => engine.render(engine.open(source), { projection, signal })
  const positions = (source) => JSON.parse(source).layout_state?.positions ?? {}
  const base = await render(baseline)
  const saved = positions(baseline)
  async function changes(source) {
    if (source === baseline) return { changed: false, items: [] }
    const items = compareViews(base, await render(source), saved, positions(source))
    return { changed: true, items }
  }
  return { draft: await changes(draft), shared: await changes(shared) }
}
