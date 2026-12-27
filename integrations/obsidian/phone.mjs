import sha from 'js-sha256'
import { allowVaultFile } from './blocks.mjs'

const limit = 2 * 1024 * 1024
const invalid = 'Phone views are incomplete. Sync the original preview file again.'
const missing = 'No phone views for this revision. Run “Save phone views” on desktop, then sync.'

// Mobile has only Vault paths. Never resolve them through the OS or follow a
// path stored inside a preview. Parent references may stay inside the vault.
export function reference(note, content) {
  const unsupported = 'Open this block on desktop. Phone views need a linked .isotopo.json project.'
  if (!content.trimStart().startsWith('{')) throw Error(unsupported)
  const ref = JSON.parse(content)
  if (
    typeof ref.src !== 'string' ||
    !ref.src.endsWith('.isotopo.json') ||
    !['top', 'iso'].includes(ref.projection ?? 'iso') ||
    Object.keys(ref).some((k) => !['src', 'alt', 'projection'].includes(k))
  )
    throw Error(unsupported)
  const path = note.split('/').slice(0, -1)
  for (const piece of ref.src.split('/')) {
    if (piece === '.') continue
    if (piece === '..' && path.length) {
      path.pop()
      continue
    }
    if (!piece || piece.startsWith('.') || /[:\\\0]/.test(piece)) throw Error(unsupported)
    path.push(piece)
  }
  const project = path.join('/')
  if (/[:\\\0]/.test(project) || !allowVaultFile(project)) throw Error(unsupported)
  return {
    project,
    projection: ref.projection ?? 'iso',
    alt: typeof ref.alt === 'string' ? ref.alt : '',
  }
}

export function previewPath(project, hash) {
  return project.slice(0, project.lastIndexOf('/') + 1) + 'iso-views-' + hash + '.json'
}

async function read(vault, path, message) {
  const file = vault.getFileByPath(path)
  if (!file || file.path !== path) throw Error(message)
  if (!(file.stat.size <= limit)) throw Error('Open files over 2 MiB on desktop.')
  let bytes
  try {
    bytes = await vault.readBinary(file)
  } catch {
    throw Error('Cannot read the file. Check vault access and sync, then retry.')
  }
  if (
    vault.getFileByPath(path) !== file ||
    file.path !== path ||
    bytes.byteLength !== file.stat.size ||
    bytes.byteLength > limit
  )
    throw Error('File changed during sync. Retry when it finishes.')
  return bytes
}

export async function readProject(vault, path) {
  const bytes = await read(vault, path, 'Project unavailable. Sync the linked file and retry.')
  return { bytes, hash: sha.sha256(bytes) }
}

// Only accept one still PNG, bounded before it reaches the platform decoder.
function checkImage(base64) {
  if (typeof base64 !== 'string' || !/^[a-zA-Z0-9+/]+={0,2}$/.test(base64)) throw Error(invalid)
  const data = atob(base64)
  const number = (i) =>
    ((data.charCodeAt(i) << 24) |
      (data.charCodeAt(i + 1) << 16) |
      (data.charCodeAt(i + 2) << 8) |
      data.charCodeAt(i + 3)) >>>
    0
  if (
    !data.startsWith('\x89PNG\r\n\x1a\n\0\0\0\rIHDR') ||
    !number(16) ||
    !number(20) ||
    Math.max(number(16), number(20)) > 1920
  )
    throw Error(invalid)
  for (let i = 8; i + 12 <= data.length; ) {
    const type = data.slice(i + 4, i + 8)
    i += 12 + number(i)
    if (type === 'acTL') throw Error(invalid)
    if (type === 'IEND' && i === data.length) return
  }
  throw Error(invalid)
}

export async function readViews(vault, project, hash) {
  const bytes = await read(vault, previewPath(project, hash), missing)
  let views
  try {
    views = JSON.parse(new TextDecoder().decode(bytes))
    if (views.version !== 1 || views.project !== hash) throw Error(invalid)
    for (const key of ['top', 'iso']) {
      const image = views[key]
      checkImage(image)
      if (sha.sha256(hash + ':' + key + ':' + image) !== views[key + 'Hash']) throw Error(invalid)
    }
  } catch {
    throw Error(invalid)
  }
  return views
}

export async function makeViews(engine, bytes, raster) {
  const doc = engine.open(new TextDecoder('utf-8', { fatal: true }).decode(bytes))
  const views = { version: 1, project: sha.sha256(bytes) }
  for (const projection of ['iso', 'top']) {
    const { svg } = await engine.render(doc, { projection })
    const image = await raster(svg)
    if (image.length > limit) throw Error('Phone preview exceeds 2 MiB.')
    checkImage(image)
    views[projection] = image
    views[projection + 'Hash'] = sha.sha256(views.project + ':' + projection + ':' + image)
  }
  const text = JSON.stringify(views)
  if (text.length > limit) throw Error('Phone preview exceeds 2 MiB. Use the desktop diagram.')
  return text
}
