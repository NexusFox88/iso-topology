import { embeddedRuntime } from '../embedded.mjs'
import { build } from 'esbuild'
import { cp, mkdir } from 'node:fs/promises'
import { resolve, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const base = fileURLToPath(new URL('.', import.meta.url))
const root = resolve(base, '../..')
const assets = resolve(process.env.RENDERER_DIR || join(root, 'dist/sdk'))
const out = resolve(process.env.OUT_DIR || join(root, 'dist/obsidian/iso-topology'))
await mkdir(out, { recursive: true })
for (const name of ['manifest.json', 'styles.css']) await cp(join(base, name), join(out, name))
await cp(join(assets, 'LICENSES'), join(out, 'LICENSES'), { recursive: true })
for (const name of ['goldmark-LICENSE.txt', 'go-LICENSE.txt'])
  await cp(join(assets, name), join(out, 'LICENSES', name))
await cp(join(root, 'LICENSE'), join(out, 'LICENSE'))
await build({
  entryPoints: [join(base, 'main.js')],
  outfile: join(out, 'main.js'),
  format: 'cjs',
  platform: 'node',
  target: 'es2022',
  bundle: true,
  external: ['obsidian'],
  plugins: [embeddedRuntime(assets)],
})
