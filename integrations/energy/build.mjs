import { createNativeEngine } from '../sdk/node.js'
import { routes } from './power.mjs'
import { build } from 'esbuild'
import { readFile, mkdir, writeFile, copyFile } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'
import { join } from 'node:path'
const here = fileURLToPath(new URL('.', import.meta.url))
const [out, source = join(here, 'home.isotopo.json'), mapping = join(here, 'mapping.json')] =
  process.argv.slice(2)
if (!out) throw Error('Supply a new directory.')
const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
let result
try {
  result = await engine.render(engine.open(await readFile(source, 'utf8')))
} finally {
  engine.dispose()
}
const box = result.svg.match(/viewBox="([^"]+)"/)[1]
const [x, y, w, h] = box.split(' ').map(Number)
const drawing = {
  lines: routes(result, JSON.parse(await readFile(mapping, 'utf8'))),
  box,
  x,
  y,
  w,
  h,
  image: 'data:image/svg+xml;base64,' + Buffer.from(result.svg).toString('base64'),
}
const js = await build({
  stdin: {
    contents: `import {defineCard} from './card.mjs';defineCard(${JSON.stringify(drawing)})`,
    resolveDir: here,
  },
  bundle: true,
  format: 'iife',
  write: false,
})
await mkdir(out)
await writeFile(join(out, 'iso-energy.js'), js.outputFiles[0].text)
await copyFile(join(here, 'demo.html'), join(out, 'index.html'))
await copyFile(join(here, '../../LICENSE'), join(out, 'LICENSE'))
