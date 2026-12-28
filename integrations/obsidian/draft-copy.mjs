import { lstat, open, realpath } from 'node:fs/promises'
import { dirname, resolve } from 'node:path'
import { allowVaultFile } from './blocks.mjs'

const suffix = '.isotopo.json'

export class DraftCopyError extends Error {}

// A stale editor owns the draft, never the current project. Don't use the vault
// index to test for collisions: it may not have seen another editor's write yet.
export async function saveDraftCopy(root, project, source) {
  if (!project.endsWith(suffix) || /[:\\\0]/.test(project) || !allowVaultFile(project))
    throw new DraftCopyError('Choose a project inside this vault.')
  const bytes = Buffer.from(source, 'utf8')
  if (bytes.length > 2 * 1024 * 1024) throw new DraftCopyError('The draft exceeds the 2 MiB project limit.')
  const stem = project.slice(0, -suffix.length)
  const folder = dirname(resolve(root, project))
  for (let i = 1; i <= 100; i++) {
    const path = stem + '-draft' + (i === 1 ? '' : '-' + i) + suffix
    if ((await realpath(folder)) !== folder) throw new DraftCopyError('The project folder moved.')
    const target = resolve(root, path)
    let file
    try {
      file = await open(target, 'wx+', 0o600)
    } catch (err) {
      if (err.code === 'EEXIST') continue
      throw err
    }
    try {
      await file.writeFile(bytes)
      await file.sync()
      const copy = Buffer.alloc(bytes.length)
      const { bytesRead } = await file.read(copy, 0, copy.length, 0)
      if (bytesRead !== bytes.length || !copy.equals(bytes))
        throw new DraftCopyError('Could not verify the draft copy.')
      const [written, visible] = await Promise.all([file.stat(), lstat(target)])
      if (visible.size !== bytes.length || written.ino !== visible.ino || written.dev !== visible.dev)
        throw new DraftCopyError('The draft copy changed while saving.')
      return path
    } finally {
      await file.close()
    }
  }
  throw new DraftCopyError('All 100 draft names are taken. Rename an earlier copy and try again.')
}
