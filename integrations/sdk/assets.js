import { realpath, open } from 'node:fs/promises'
import { relative, resolve, isAbsolute, extname, sep } from 'node:path'
import { createHash } from 'node:crypto'
import { DiagramError } from './index.js'

// The host explicitly opts into one local directory. Only return image data
// to the renderer; the embedded-image validator checks the final SVG/PNG.
export async function createAssetResolver(
  root,
  { icons = {}, aliases = {}, fonts = ['Source Sans Pro'] } = {},
) {
  const base = await realpath(root)
  const allowed = new Map(Object.entries(icons))
  const redirects = new Map(Object.entries(aliases))
  const families = new Set(fonts)
  function key(name) {
    const seen = new Set()
    while (redirects.has(name)) {
      if (seen.has(name) || seen.size >= 16)
        throw new DiagramError('assetDenied', 'Circular or overly deep asset reference.', name)
      seen.add(name)
      name = redirects.get(name)
    }
    if (!allowed.has(name)) throw new DiagramError('assetDenied', 'Unknown local icon.', name)
    return name
  }
  return {
    font(family) {
      if (!families.has(family))
        throw new DiagramError('assetDenied', 'Font is not in this project’s allowlist.', family)
      return family
    },
    async icon(id) {
      const entry = allowed.get(key(id))
      if (
        !entry?.path ||
        isAbsolute(entry.path) ||
        entry.path.includes(':') ||
        entry.path.includes('\\')
      )
        throw new DiagramError('assetDenied', 'Expected a relative icon path.', id)
      const filename = await realpath(resolve(base, entry.path))
      const rel = relative(base, filename)
      if (!rel || isAbsolute(rel) || rel === '..' || rel.startsWith('..' + sep))
        throw new DiagramError('assetDenied', 'Icon outside the asset directory.', id)
      const mime = new Map([
        ['.svg', 'image/svg+xml'],
        ['.png', 'image/png'],
      ]).get(extname(filename).toLowerCase())
      if (!mime) throw new DiagramError('unsupported', 'Use a local SVG or PNG.', id)
      const file = await open(filename, 'r')
      try {
        const st = await file.stat()
        if (!st.isFile() || !st.size || st.size > 524288)
          throw new DiagramError('limitExceeded', 'Expected a file up to 512 KiB.', id)
        const buffer = Buffer.alloc(st.size + 1)
        let offset = 0
        while (offset < buffer.length) {
          const { bytesRead } = await file.read(buffer, offset, buffer.length - offset, offset)
          if (!bytesRead) break
          offset += bytesRead
        }
        if (offset !== st.size) throw new DiagramError('conflict', 'Asset changed during read.', id)
        const data = buffer.subarray(0, offset)
        const sha256 = createHash('sha256').update(data).digest('hex')
        if (entry.sha256 && entry.sha256 !== sha256)
          throw new DiagramError('conflict', 'Asset checksum changed.', id)
        return { sha256, uri: 'data:' + mime + ';base64,' + data.toString('base64') }
      } finally {
        await file.close()
      }
    },
  }
}
