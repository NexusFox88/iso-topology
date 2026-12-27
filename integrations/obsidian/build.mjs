import { embeddedRuntime } from '../embedded.mjs'
import { build } from 'esbuild'
import { cp, mkdir, readFile, writeFile } from 'node:fs/promises'
import { resolve, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const base = fileURLToPath(new URL('.', import.meta.url))
const root = resolve(base, '../..')
const assets = resolve(process.env.RENDERER_DIR || join(root, 'dist/sdk'))
const out = resolve(process.env.OUT_DIR || join(root, 'dist/obsidian/iso-topology'))
const mobile = join(resolve(out, '..'), 'iso-topology-reader')
if (out === mobile) throw Error('Choose a separate desktop output directory.')
const license = join(base, '../node_modules/js-sha256/LICENSE.txt')
await mkdir(out, { recursive: true })
await cp(license, join(out, 'js-sha256-LICENSE.txt'))
for (const name of ['manifest.json', 'styles.css']) await cp(join(base, name), join(out, name))
await cp(join(assets, 'LICENSES'), join(out, 'LICENSES'), { recursive: true })
for (const name of ['goldmark-LICENSE.txt', 'go-LICENSE.txt'])
  await cp(join(assets, name), join(out, 'LICENSES', name))
await cp(join(root, 'LICENSE'), join(out, 'LICENSE'))
await build({
  entryPoints: [join(base, 'desktop.cjs')],
  outfile: join(out, 'main.js'),
  format: 'cjs',
  platform: 'node',
  target: 'es2022',
  bundle: true,
  external: ['obsidian'],
  plugins: [embeddedRuntime(assets)],
})

await mkdir(mobile, { recursive: true })
await cp(join(root, 'LICENSE'), join(mobile, 'LICENSE'))
await cp(license, join(mobile, 'js-sha256-LICENSE.txt'))
await cp(join(base, 'mobile.css'), join(mobile, 'styles.css'))
const manifest = JSON.parse(await readFile(join(base, 'manifest.json'), 'utf8'))
await writeFile(
  join(mobile, 'manifest.json'),
  JSON.stringify(
    {
      ...manifest,
      id: 'iso-topology-reader',
      name: 'iso-topology phone reader',
      description:
        'Read saved plan and isometric views on mobile. Requires previews prepared on desktop.',
      isDesktopOnly: false,
    },
    null,
    2,
  ) + '\n',
)
await build({
  entryPoints: [join(base, 'mobile.js')],
  outfile: join(mobile, 'main.js'),
  format: 'cjs',
  platform: 'browser',
  define: { process: 'undefined' },
  target: 'es2020',
  bundle: true,
  external: ['obsidian'],
})
