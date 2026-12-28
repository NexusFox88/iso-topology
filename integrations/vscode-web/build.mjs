import { build } from 'esbuild'
import { mkdir, cp, copyFile } from 'node:fs/promises'
import { resolve, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { embeddedRuntime } from '../embedded.mjs'

const base = fileURLToPath(new URL('.', import.meta.url))
const root = resolve(base, '../..')
const assets = resolve(process.env.RENDERER_DIR || join(root, 'dist/sdk'))
const out = resolve(process.env.OUT_DIR || join(root, 'dist/web-extension'))
await mkdir(join(out, 'media'), { recursive: true })
for (const file of ['package.json', 'README.md']) await copyFile(join(base, file), join(out, file))
await cp(join(assets, 'LICENSES'), join(out, 'LICENSES'), { recursive: true })
for (const file of ['goldmark-LICENSE.txt', 'go-LICENSE.txt'])
  await copyFile(join(assets, file), join(out, 'LICENSES', file))
await copyFile(join(root, 'LICENSE'), join(out, 'LICENSE'))
await build({
  entryPoints: [join(base, 'extension.js')],
  outfile: join(out, 'extension.js'),
  bundle: true,
  format: 'cjs',
  platform: 'browser',
  target: 'es2022',
  external: ['vscode'],
})
await build({
  entryPoints: [join(base, 'panel.js')],
  outfile: join(out, 'media/panel.js'),
  bundle: true,
  platform: 'browser',
  target: 'es2022',
  plugins: [embeddedRuntime(assets)],
})
