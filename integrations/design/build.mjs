import { mkdir, writeFile, readFile } from 'node:fs/promises'
import { dirname, join, resolve } from 'node:path'
import { createNativeEngine } from '../sdk/node.js'
import { extract } from '../export/shapes.js'
import { brand, brands } from './brands.js'
import { paint, materials } from './materials.js'
import { digest } from '../extensions/catalog.js'

const [dest, only, manifest] = process.argv.slice(2)
const catalog = {
  aws: 'AWS · Two availability zones',
  azure: 'Azure · Queued web requests',
  gcp: 'Google Cloud · Container storage',
  clickhouse: 'ClickHouse · Analytics cluster',
  duckdb: 'DuckDB · Embedded queries',
  glass: 'Glass',
  block: 'Block print',
  blueprint: 'Blueprint',
  paper: 'Pencil on paper',
  rack: 'Equipment racks',
}
if (!dest || (only && !Object.hasOwn(catalog, only)) || (manifest && !Object.hasOwn(brands, only)))
  throw Error('Use build.mjs NEW_FOLDER [NAME [LOCAL_ICONS_JSON]]')
const root = manifest ? dirname(resolve(manifest)) : process.cwd()
const settings = manifest ? JSON.parse(await readFile(manifest, 'utf8')) : {}
const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
const css = `<style>
*{box-sizing:border-box}body{max-width:1440px;margin:auto;padding:clamp(12px,3vw,48px);background:#f8f8f7;color:#17202d;font:16px/1.5 system-ui}
a{color:inherit;text-underline-offset:.22em}nav{display:flex;gap:18px;flex-wrap:wrap;margin:1em 0}
h1{font-size:clamp(23px,3vw,36px);letter-spacing:-.04em;margin:0}
h2{font-size:18px;margin:0 0 12px}
p{max-width:68ch}main{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(470px,100%),1fr));gap:20px}
img{display:block;width:100%;height:auto;aspect-ratio:1.55;object-fit:contain}article{border-top:1px solid #818797;padding:14px 0}
ol{padding:0;list-style:none;display:grid;grid-template-columns:repeat(auto-fit,minmax(min(340px,100%),1fr));gap:0 30px;align-items:start}
summary{padding:10px 0;cursor:pointer;border-top:1px solid #82879177}
summary:focus-visible{outline:2px solid currentColor}details[open] summary{font-weight:600}
.crop{position:relative;overflow:hidden;margin-bottom:12px}.crop img{position:absolute;height:auto;aspect-ratio:auto}
li:target{font-weight:bold} @media(prefers-color-scheme:dark){body{color:#f6f7f9;background:#121315}}
</style>`
const page = (title) =>
  `<!doctype html><html lang="en"><meta name="viewport" content="width=device-width,initial-scale=1"><meta charset="utf-8"><title>${title}</title>${css}<h1>${title}</h1>`
const office = await readFile(
  new URL('../../docs/assets/office-network/office-network.isotopo.json', import.meta.url),
  'utf8',
)
const entries = []
const safe = (s) =>
  s
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
try {
  await mkdir(dest, { mode: 0o700 })
  for (const name of only ? [only] : Object.keys(catalog)) {
    const folder = join(dest, name)
    const title = catalog[name]
    const { project, record } = materials.includes(name)
      ? {
          project: await paint(office, name),
          record: {
            name,
            legend:
              'Trace C17 from Access B to Build 02. The other eight connections stay in place.',
            fonts: ['Source Sans Pro'],
          },
        }
      : await brand(name, root, settings)
    const doc = engine.open(project)
    const [top, iso] = await Promise.all(
      ['top', 'iso'].map((projection) => engine.render(doc, { projection })),
    )
    if (top.issues?.length || iso.issues?.length)
      throw Error('Inspect ' + name + ' ' + JSON.stringify([top.issues, iso.issues]))
    if (JSON.stringify(top.connections) !== JSON.stringify(iso.connections))
      throw Error('Projection mismatch')
    const labels = top.labels ?? {}
    const paths = top.connections.map(
      (e) => (labels[e.from] || e.from) + ' → ' + (labels[e.to] || e.to),
    )
    const focus = materials.includes(name) ? paths.length - 1 : 0
    const shapes = extract(top)
    if (shapes.links.length !== paths.length) throw Error('Cannot trace every connection.')
    const [, , w, h] = top.svg
      .match(/viewBox="([^"]+)"/)[1]
      .split(' ')
      .map(Number)
    const targets = []
    const links = paths
      .map((text, i) => {
        const { points, from, to } = shapes.links[i]
        const ids = new Set([from.id, to.id])
        for (const node of top.model) if (ids.has(node.parentId)) ids.add(node.id)
        const others = [...ids]
          .map((id) => {
            if (!/^[a-z0-9_-]+$/i.test(id)) throw Error('Unexpected fixture ID')
            return `:not([data-part-id="${id}"])`
          })
          .join('')
        const active = '#focus-' + i + ':target ~ '
        targets.push(
          `<g id="focus-${i}"/><style>${active}path:not([data-connector]),${active}[data-part-id]${others},${active}[data-connector]:not([data-connector="${i}"]),${active}[data-connector-label]:not([data-connector-label="${i}"]){display:none}</style>`,
        )
        const xs = points.map(([x]) => x),
          ys = points.map(([, y]) => y)
        const x = Math.max(0, Math.min(from.x, to.x, ...xs) - 16),
          y = Math.max(0, Math.min(from.y, to.y, ...ys) - 16)
        const width = Math.min(w, Math.max(from.x + from.w, to.x + to.w, ...xs) + 16) - x
        const height = Math.min(h, Math.max(from.y + from.h, to.y + to.h, ...ys) + 16) - y
        if (!(width > 0 && height > 0)) throw Error('Invalid trace bounds')
        return `<li id="route-${i}"><details ${i === focus ? 'open' : ''}><summary>${safe(text)}</summary>
      <div class="crop" style="aspect-ratio:${width}/${height}"><img src="routes.svg#focus-${i}" alt="${safe(text)}" style="width:${(w / width) * 100}%;left:${(-x / width) * 100}%;top:${(-y / height) * 100}%"></div>
    </details></li>`
      })
      .join('')
    const figure = (label, file) =>
      `<article><h2>${label}</h2><a href="${file}"><img alt="${safe(title + ' · ' + label)}" src="${file}"></a></article>`
    const routes = top.svg.replace(/<svg [^>]+>/, (tag) => tag + targets.join(''))
    const html =
      page(title) +
      `<p>${safe(record.legend)}</p>
  <nav><a href="project.isotopo.json" download>Download project ↓</a><a href="#route-${focus}">Trace endpoints ↓</a><a href="design.json">Asset list</a></nav>
  <main>${figure('Wiring plan', 'plan.svg')}${figure('Isometric', 'iso.svg')}</main>
  <h2>Connections</h2><ol>${links}</ol>
  <p>Open either drawing at full size. ${record.icons?.some((it) => it.mode === 'substitute') ? 'Some symbols use generic shapes. See the asset list for replacements.' : ''}</p></html>`
    await mkdir(folder, { mode: 0o700 })
    const data = {
      ...record,
      version: 1,
      projectSha256: digest(project),
      views: { plan: digest(top.svg), iso: digest(iso.svg) },
      connections: top.connections,
    }
    for (const [file, body] of Object.entries({
      'index.html': html,
      'project.isotopo.json': project,
      'design.json': JSON.stringify(data, null, 2),
      'plan.svg': top.svg,
      'routes.svg': routes,
      'iso.svg': iso.svg,
    }))
      await writeFile(join(folder, file), body, { flag: 'wx', mode: 0o600 })
    entries.push(
      `<article><a href="${name}/index.html"><h2>${title}</h2><img src="${name}/iso.svg" alt="${title}"></a></article>`,
    )
    console.log(name, top.model.length, paths.length, data.projectSha256)
  }
  await writeFile(
    join(dest, 'index.html'),
    page('Diagram studies') +
      '<p>Choose a drawing to trace its connections and download the project.</p><main>' +
      entries.join('') +
      '</main></html>',
    { flag: 'wx' },
  )
} finally {
  engine.dispose()
}
