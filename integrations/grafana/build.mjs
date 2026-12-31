import { routes } from '../energy/power.mjs'
import { build } from 'esbuild'
import { readFile, mkdir, writeFile, copyFile } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'
import { join, resolve } from 'node:path'
import { createNativeEngine } from '../sdk/node.js'
const here = fileURLToPath(new URL('.', import.meta.url))
const root = resolve(here, '../..')
const id = 'nexusfox88-isotopology-panel'
const out = join(resolve(process.argv[2] ?? 'dist'), id)
const source = await readFile(
  process.argv[3] ?? join(root, 'docs/assets/office-network/office-network.isotopo.json'),
  'utf8',
)
const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
let result
try {
  result = await engine.render(engine.open(source))
} finally {
  engine.dispose()
}
const { nodes, labels, model, svg } = result
const attr = (name) => svg.split('>', 1)[0].match(new RegExp(' ' + name + '="([^"]+)"'))?.[1]
const box = attr('viewBox')
const [x, y, w, h] = box.split(/\s+/).map(Number)
const anchor = Object.create(null)
for (const part of model) {
  const pts = part.selectionRegions?.flat()
  if (!pts?.length) continue
  const right = Math.max(...pts.map((p) => p[0])) + Number(attr('data-scene-tx') ?? 0)
  const top = Math.min(...pts.map((p) => p[1])) + Number(attr('data-scene-ty') ?? 0)
  anchor[part.id] = [Math.min(x + w - 57, right - 20), Math.max(y + 57, top + 53)]
}
const drawing = {
  image: 'data:image/svg+xml;base64,' + Buffer.from(svg).toString('base64'),
  box,
  x,
  y,
  w,
  h,
  nodes,
  labels,
  anchor,
  lines: process.argv[4] ? routes(result, JSON.parse(await readFile(process.argv[4], 'utf8'))) : [],
}
const code = await build({
  entryPoints: [join(here, 'panel.js')],
  bundle: true,
  format: 'iife',
  globalName: 'statusPanel',
  write: false,
})
const module = `System.register(['react','@grafana/data'],function(exports){
 let React,PanelPlugin
 return {setters:[r=>React=r.default||r,d=>PanelPlugin=d.PanelPlugin],execute(){
 ${code.outputFiles[0].text}
 exports('plugin',new PanelPlugin(statusPanel.createPanel(React,${JSON.stringify(drawing)})))
 }}
})`
const plugin = {
  id,
  type: 'panel',
  name: 'iso-topology',
  info: {
    description: drawing.lines.length
      ? 'Read-only power flows from edge, time, power and unit fields.'
      : 'Read-only office network status from node, status and time fields.',
    author: { name: 'NexusFox88' },
    version: '0.1.0',
    updated: '2026-12-26',
    logos: { small: 'mark.svg', large: 'mark.svg' },
    keywords: ['network', 'topology'],
    links: [],
    screenshots: [],
  },
  dependencies: { grafanaDependency: '>=12.3.0 <13.0.0', plugins: [] },
}
await mkdir(out, { recursive: true })
for (const [file, content] of [
  ['module.js', module],
  ['plugin.json', JSON.stringify(plugin, null, 2)],
  [
    'mark.svg',
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><path fill="#148881" d="M16 0 31 8V24L16 32 1 24V8Z"/><path fill="#6be6cb" d="M16 0 31 8 16 16 1 8Z"/></svg>',
  ],
])
  await writeFile(join(out, file), content, { flag: 'wx' })
await copyFile(join(root, 'LICENSE'), join(out, 'LICENSE'))
console.log(out)
