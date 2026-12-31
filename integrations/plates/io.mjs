import { readFile, stat, mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { tmpdir } from 'node:os'
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
export const stable = (...parts) =>
  'r' + createHash('sha256').update(JSON.stringify(parts)).digest('hex').slice(0, 18)
export const pretty = (value) => JSON.stringify(value, null, 2) + '\n'

export async function text(path) {
  const info = await stat(path)
  if (!info.isFile() || info.size > 16777216) throw Error('Select a regular file of at most 16 MiB.')
  return readFile(path, 'utf8')
}
export async function json(path) {
  const data = await text(path)
  try {
    return JSON.parse(data)
  } catch {
    throw Error('Invalid JSON. Check the export format.')
  }
}
export async function publish(out, files) {
  for (const key of files.keys())
    if (!/^[a-z0-9][-.a-z0-9_]+$/i.test(key)) throw Error('Unsafe output name.')
  await mkdir(out, { mode: 0o700 })
  try {
    for (const [key, value] of files) await writeFile(join(out, key), value, { flag: 'wx', mode: 0o600 })
  } catch (err) {
    await rm(out, { recursive: true, force: true })
    throw err
  }
}
export function fail(err) {
  console.error(
    err.code === 'EEXIST'
      ? 'Use a new destination directory.'
      : err.code === 'ENOENT'
        ? 'Missing input. Check both filenames.'
        : err instanceof TypeError
          ? 'Invalid fields in the selected input.'
          : err.message,
  )
  process.exitCode = 1
}
export async function render(files, key, project, views = ['top', 'iso']) {
  const dir = await mkdtemp(join(tmpdir(), 'diagram-review-'))
  try {
    const name = key + '.isotopo.json',
      file = join(dir, name)
    await writeFile(file, pretty(project))
    files.set(name, pretty(project))
    for (const view of views) {
      const dest = join(dir, view)
      try {
        execFileSync(
          process.env.ISOTOPO || 'isotopo',
          ['render', '--report', '--no-repair', '--projection', view, file, dest],
          { stdio: 'pipe', timeout: 45000 },
        )
      } catch (err) {
        if (err.code === 'ENOENT')
          throw Error('Install isotopo on PATH or set ISOTOPO to its absolute path.')
        throw Error(
          'Render failed on ' + key + ' (' + view + '). Verify the CLI version, node names and layout.',
        )
      }
      const report = await json(join(dest, 'report.json'))
      if (report.defects?.length)
        throw Error(
          key + ' ' + view + ' failed inspection: ' + report.defects.map((d) => d.kind).join(', '),
        )
      files.set(key + '-' + view + '.svg', await readFile(join(dest, 'topology.svg'), 'utf8'))
    }
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
}
