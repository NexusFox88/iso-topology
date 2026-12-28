import { mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { spawnSync } from 'node:child_process'
import { join } from 'node:path'
import { createHash } from 'node:crypto'

const digest = (bytes) => createHash('sha256').update(bytes).digest('hex')

export function png(svg) {
  // resvg does not resolve CSS @font-face data URIs. Load the fonts bound to
  // this locally rendered SVG so an absent desktop font cannot change labels.
  const dir = mkdtempSync(join(tmpdir(), 'isotopo-raster-'))
  try {
    const args = []
    for (const match of svg.matchAll(
      /<style data-isotopo-font="([a-f0-9]{64})">@font-face\{[^}]*?src:url\(data:font\/ttf;base64,([A-Za-z0-9+/=]+)\)/g,
    )) {
      const data = Buffer.from(match[2], 'base64')
      if (digest(data) !== match[1]) throw Error('Diagram font hash mismatch.')
      const path = join(dir, match[1] + '.ttf')
      writeFileSync(path, data, { mode: 0o600 })
      args.push('--use-font-file', path)
    }
    const [, width, height] = /^<svg [^>]*?width="([\d.]+)" height="([\d.]+)"/.exec(svg) ?? []
    const dimension = Number(height) > Number(width) ? '--height' : '--width'
    const result = spawnSync('resvg', [...args, dimension, '1920', '-', '-c'], {
      input: svg,
      maxBuffer: 24 * 1024 * 1024,
      timeout: 30000,
    })
    if (result.error) throw result.error
    if (result.status !== 0 || result.stdout.toString('ascii', 1, 4) !== 'PNG')
      throw Error('Could not rasterize this diagram with resvg.')
    return result.stdout
  } finally {
    rmSync(dir, { recursive: true, force: true })
  }
}
