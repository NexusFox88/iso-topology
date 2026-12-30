import { copyFileSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { compileWebsite, renderWebsite } from '../../sdk/website.js'
import { graphFromOutline } from '../../sdk/website-topology.js'
import { renderTopology } from '../../sdk/website-projection.js'
import { resolveBrand } from '../../sdk/website-brand.js'

const here = fileURLToPath(new URL('.', import.meta.url))
const input = resolve(process.argv[2])
const out = resolve(process.argv[3])
const read = (name) => readFileSync(join(here, name), 'utf8')
const save = (name, text) => writeFileSync(join(out, name), text)
mkdirSync(join(out, 'sdk'), { recursive: true })
for (const name of [
  'website.js',
  'website-topology.js',
  'website-layout.js',
  'website-projection.js',
  'website-brand.js',
  'website-paths.js',
  'website.css',
  'LICENSE',
]) {
  copyFileSync(join(here, '../../sdk', name), join(out, 'sdk', name))
}
for (const name of [
  'service.yaml',
  'bindings.json',
  'brand.json',
  'demo.js',
  'demo.css',
]) {
  copyFileSync(join(here, name), join(out, name))
}
copyFileSync(
  join(input, 'project.isotopo.json'),
  join(out, 'service.isotopo.json'),
)
const outline = JSON.parse(
  readFileSync(join(input, 'reading/outline.json'), 'utf8'),
)
const bindings = JSON.parse(read('bindings.json'))
const map = compileWebsite(outline, bindings)
const graph = graphFromOutline(outline, map, [
  { id: 'clients', slot: [0, 1] },
  { id: 'api', slot: [0, 0], note: map.hub.endpoint },
  { id: 'signals', slot: [1, 0] },
  { id: 'stores', slot: [1, 1], shape: 'storage' },
])
save('outline.json', JSON.stringify(outline, null, 2))
const brand = JSON.parse(read('brand.json'))
for (const mode of ['plan', 'iso']) {
  const result = renderTopology(graph, {
    mode,
    brand: resolveBrand(brand, 'dark'),
    selection: 'logs',
  })
  if (result.layout.issues.length || result.trace.edges.join() !== '0,1')
    throw Error('Unexpected topology ' + JSON.stringify(result.layout.issues))
}
save(
  'data.js',
  'export const data = ' + JSON.stringify({ graph, brand }) + '\n',
)
const escapeHTML = (text) =>
  text
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
for (const zh of [false, true]) {
  const t = (en, cn) => (zh ? cn : en)
  const nav = renderWebsite(
    {
      ...map,
      labels: zh
        ? { items: '遥测信号', clients: '客户端', inspect: '固定路径' }
        : map.labels,
    },
    { paths: true },
  ).replaceAll('href="/#', 'href="#')
  const links = map.items
    .map(
      ({ id, name, operation }) =>
        '<article id="' +
        escapeHTML(id) +
        '"><h2>' +
        escapeHTML(name) +
        '</h2><code>' +
        escapeHTML(operation) +
        '</code> · ' +
        escapeHTML(map.hub.endpoint) +
        ' <a href="#top">' +
        t('Back to map', '回到图中') +
        ' ↑</a></article>',
    )
    .join('')
  const values = {
    lang: t('en', 'zh-CN'),
    title: t('Query API', '查询 API'),
    nav,
    links,
    iso: t('Isometric', '等距图'),
    plan: t('Plan', '平面图'),
    map: t('Directory', '导航'),
    path: t('Signal', '信号'),
    all: t('All paths', '全部路径'),
    options: map.items
      .map(
        ({ id, name }) =>
          '<option value="' +
          escapeHTML(id) +
          '">' +
          escapeHTML(name) +
          '</option>',
      )
      .join(''),
    zoom: t('Zoom in', '放大'),
    palette: t('Change colors', '切换配色'),
    project: t('Download project', '下载工程'),
    hint: t(
      'Select a signal to trace its request.',
      '选择信号，跟踪请求路径。',
    ),
  }
  save(
    zh ? 'zh.html' : 'index.html',
    read('template.html').replace(/\{\{(\w+)\}\}/g, (_, key) => values[key]),
  )
}
