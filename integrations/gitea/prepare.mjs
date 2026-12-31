import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { readFile } from 'node:fs/promises'
import { sheets } from '../plates/rows.mjs'
import { publish, stable, fail } from '../plates/io.mjs'
try {
  const [input, out] = process.argv.slice(2)
  const raw = await readFile(input)
  const checked = execFileSync(
    'python3',
    ['-I', fileURLToPath(new URL('preview.py', import.meta.url))],
    { input: raw, timeout: 3000 },
  ).toString()
  if (!checked.startsWith('<h3>')) throw Error('Unsupported diagram.')
  const files = new Map([['services.isomap', raw]])
  const rows = JSON.parse(raw).links.map(([from, to], i) => ({
    from,
    to,
    id: stable(from, to, i),
    tag: 'calls',
  }))
  const pages = await sheets([{ slug: 'services', title: 'Booking', rows }], files)
  const lines = ['# Service connections', '']
  for (const { key } of pages) {
    const png = execFileSync('resvg', ['--width', '1440', '-', '-c'], {
      input: files.get(key + '-top.svg'),
      timeout: 10000,
      maxBuffer: 4194304,
    })
    files.set(key + '.png', png)
    lines.push(`![Service connections](${key}.png)`, '', `[Open the project](${key}.isotopo.json)`, '')
  }
  files.set('README.md', lines.join('\n'))
  await publish(out, files)
} catch (err) {
  fail(err)
}
