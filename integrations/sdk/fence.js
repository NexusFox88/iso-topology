import { dirname, relative, resolve, sep, isAbsolute } from 'node:path'
import { realpath, stat, readFile } from 'node:fs/promises'
import { createAssetResolver } from './assets.js'
import { projectFields } from './project.js'

async function local(root, dir, ref, allow) {
  if (typeof ref !== 'string' || !ref || isAbsolute(ref) || /[:\\\0]/.test(ref))
    throw Error('Use a local relative path.')
  const file = await realpath(resolve(dir, ref))
  const path = relative(root, file)
  if (isAbsolute(path) || path === '..' || path.startsWith('..' + sep))
    throw Error('Outside the documentation root.')
  if (allow && !allow(path.split(sep).join('/')))
    throw Error('Only ordinary files in the vault are supported.')
  const s = await stat(file)
  if (!s.isFile() || s.size > 2097152) throw Error('Expected a local file up to 2 MiB.')
  return file
}

// The fence body is either inline YAML or a JSON reference descriptor.
// Resolve only explicitly bound icon placeholders, never arbitrary diagram text.
export async function loadFence({ root, file, content, caption = '', allow }) {
  root = await realpath(root)
  const page = await local(root, root, file, allow)
  let dir = dirname(page),
    source = content,
    projection = 'iso',
    format = 'yaml',
    alt = caption,
    icons = {}
  const dependencies = []
  if (content.trimStart().startsWith('{')) {
    const data = JSON.parse(content)
    if (Object.hasOwn(data, 'src')) {
      for (const key of Object.keys(data))
        if (!['src', 'projection', 'alt', 'icons'].includes(key))
          throw Error('Unknown option: ' + key)
      const path = await local(root, dir, data.src, allow)
      dependencies.push(path)
      source = new TextDecoder('utf-8', { fatal: true }).decode(await readFile(path))
      dir = dirname(path)
      format = path.endsWith('.isotopo.json') ? 'project' : path.endsWith('.json') ? 'json' : 'yaml'
      projection = data.projection ?? projection
      alt = data.alt ?? alt
      icons = data.icons ?? icons
    } else format = data.version && data.source ? 'project' : 'json'
  }
  if (!['iso', 'top'].includes(projection)) throw Error('Expected iso or top.')
  if (typeof alt !== 'string' || /[\r\n]/.test(alt)) throw Error('Use a single line of alt text.')
  if (!icons || typeof icons !== 'object' || Array.isArray(icons))
    throw Error('Invalid icon table.')
  const paths = Object.create(null)
  for (const [id, ref] of Object.entries(icons)) {
    if (!/^[a-z0-9_-]{1,64}$/i.test(id)) throw Error('Invalid icon ID.')
    const path = await local(root, dir, ref, allow)
    dependencies.push(path)
    paths[id] = { path: relative(root, path).split(sep).join('/') }
  }
  const resolver = await createAssetResolver(root, { icons: paths })
  const project = format === 'project' ? projectFields(source) : undefined
  let text = project ? project.value.source : source
  for (const id of Object.keys(paths)) {
    const token = '"asset:' + id + '"'
    if (!text.includes(token)) throw Error('Unused icon: ' + id)
    const { uri } = await resolver.icon(id)
    text = text.replaceAll(token, () => JSON.stringify(uri))
    if (Buffer.byteLength(text) > 2097152) throw Error('Embedded assets exceed 2 MiB.')
  }
  if (/"asset:[\w-]+"/.test(text)) throw Error('Missing icon binding.')
  return {
    source: project ? project.replace({ source: text }) : text,
    format,
    projection,
    alt,
    dependencies,
  }
}
