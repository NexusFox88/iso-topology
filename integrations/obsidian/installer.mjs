import { createHash } from 'node:crypto'
import { lstat, mkdir, readFile, writeFile } from 'node:fs/promises'
import { dirname, join } from 'node:path'

// The install folder may be copied into an existing vault. Never include
// developer settings, sample notes, the phone reader or persisted data.json.
export async function stageDesktop(plugin, output) {
  const files = new Map()
  for (const name of ['manifest.json', 'main.js', 'styles.css']) {
    const path = join(plugin, name)
    if (!(await lstat(path)).isFile()) throw Error('Expected a regular file: ' + name)
    const bytes = await readFile(path)
    if (!bytes.length) throw Error('Empty file: ' + name)
    files.set(name, bytes)
  }
  const manifest = JSON.parse(files.get('manifest.json'))
  if (manifest.id !== 'iso-topology' || manifest.isDesktopOnly !== true)
    throw Error('Expected the desktop plugin.')
  const checksums = []
  await mkdir(dirname(output), { recursive: true })
  await mkdir(output)
  const folder = join(output, manifest.id)
  await mkdir(folder)
  for (const [name, bytes] of files) {
    await writeFile(join(folder, name), bytes, { flag: 'wx' })
    checksums.push(createHash('sha256').update(bytes).digest('hex') + '  ' + manifest.id + '/' + name)
  }
  await writeFile(join(output, 'SHA256SUMS'), checksums.join('\n') + '\n', { flag: 'wx' })
}
