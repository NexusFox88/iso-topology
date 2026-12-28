import { readFile } from 'node:fs/promises'
import { parse, parseDocument, visit } from 'yaml'
import { createAssetResolver } from '../sdk/assets.js'
import { projectFields } from '../sdk/project.js'
import { digest } from '../extensions/catalog.js'

const read = (path) => readFile(new URL('../../' + path, import.meta.url), 'utf8')
export const brands = {
  aws: [
    'aws-dual-az',
    'https://aws.amazon.com/architecture/icons/',
    'Follow the load balancer into the two private zones. Compare the primary with its standby.',
  ],
  azure: [
    'azure-web',
    'https://learn.microsoft.com/en-us/azure/architecture/icons/',
    'Follow Front Door into the app boundary. Trace queued work separately from reads.',
  ],
  gcp: [
    'gcp-container',
    'https://cloud.google.com/icons',
    'Trace GKE inside the VPC. Compare the paths to Cloud SQL and Cloud Storage.',
  ],
  clickhouse: [
    'clickhouse',
    'https://clickhouse.com/',
    'Follow ingestion in from the sources and queries out to clients. The cluster sits in the middle.',
  ],
  duckdb: [
    'duckdb-local',
    'https://duckdb.org/',
    'Follow local files into DuckDB. The engine runs inside the process.',
  ],
}
export async function brand(name, root, settings = {}) {
  if (!Object.hasOwn(brands, name)) throw Error('Unknown design.')
  const [example, origin, legend] = brands[name]
  const input = await read('docs/assets/plates/' + example + '.isotopo.json')
  const { value, replace } = projectFields(input)
  const doc = parseDocument(value.source)
  if (doc.errors.length) throw doc.errors[0]
  const catalog = JSON.parse(await read('internal/brand/catalog.json'))
  const vendor = catalog.find((x) => x.namespace === name)
  const mappings = vendor
    ? parse(await read('internal/provider/packs/' + name + '/manifest.yaml')).services
    : []
  const local = settings.icons ?? {}
  const aliases = settings.aliases ?? {}
  for (const target of Object.values(aliases)) {
    if (
      typeof target !== 'string' ||
      Object.hasOwn(aliases, target) ||
      !Object.hasOwn(local, target)
    )
      throw Error('Map an alias directly to a local asset.')
  }
  const resolver = await createAssetResolver(root, { icons: local, aliases })
  const assets = doc.getIn(['canvas', 'serviceAssets'])?.toJSON() ?? {}
  const sources = new Map()
  const fonts = new Set()
  const tokens = []
  let projectable = true
  doc.deleteIn(['canvas', 'serviceAssets'])
  visit(doc, {
    Pair(_, pair) {
      const field = pair.key.value
      if (['family', 'labelFontFamily'].includes(field)) fonts.add(resolver.font(pair.value.value))
      if (field === 'icon') tokens.push(pair.value)
    },
  })
  // Each replacement must be named by a trusted service slug. No file paths from the diagram.
  for (const token of tokens) {
    const ref = token.value
    if (ref.startsWith('iso://glyph/')) continue
    let id, placeholder
    if (ref.startsWith('cloud://')) {
      id = ref.split('/').at(-1)
      const pack = catalog.find(
        (x) => x.namespace === name && ref === 'cloud://' + name + '@' + x.version + '/' + id,
      )
      const item = pack?.icons.find((icon) => icon.id === id)
      if (!item || !assets[ref]) throw Error('Unknown service ' + id)
      const bytes = Buffer.from(assets[ref].split(',')[1], 'base64')
      if (item.sha256 !== digest(bytes)) throw Error('Unexpected official icon ' + id)
      placeholder = mappings.find((service) => service.id === id)?.icon
    } else if (ref.startsWith('iso://si/')) {
      const [, , , slug, color] = ref.split('/')
      id = slug
      placeholder =
        'iso://glyph/' +
        (slug === 'duckdb' || slug === 'clickhouse' ? 'database' : 'layers') +
        '/' +
        color
    } else throw Error('Unsupported asset reference')
    if (!placeholder) throw Error('Missing fallback ' + id)
    const key = Object.hasOwn(aliases, id) ? aliases[id] : id
    const entry = Object.hasOwn(local, key) ? local[key] : null
    const supplied =
      entry &&
      /^[0-9a-f]{64}$/.test(entry.sha256) &&
      typeof entry.source === 'string' &&
      entry.source.trim() &&
      typeof entry.license === 'string' &&
      entry.license.trim() &&
      entry.use === 'local'
    if (supplied) {
      const { uri, sha256 } = await resolver.icon(id)
      token.value = uri
      if (entry.project !== true) projectable = false
      sources.set(id, {
        id,
        sha256,
        source: entry.source,
        license: entry.license,
        mode: 'local',
        project: entry.project === true,
      })
    } else {
      token.value = placeholder
      sources.set(id, {
        id,
        mode: 'substitute',
        source: ref,
        reason: 'No approved local asset. Using a built-in glyph.',
      })
    }
  }
  const iconMode = projectable ? 'face' : 'upright'
  doc.setIn(['canvas', 'iconMode'], iconMode)
  const project = replace({ source: doc.toString({ lineWidth: 0 }) })
  if (project.includes('serviceAssets') || project.includes('cloud://'))
    throw Error('Unexpected provider assets')
  return {
    project,
    record: {
      name,
      example,
      legend,
      origin,
      iconMode,
      fonts: [...fonts],
      icons: [...sources.values()],
      projectSha256: digest(project),
    },
  }
}
