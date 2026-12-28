import { embeddedRuntime } from '../embedded.mjs'
import { stageDesktop } from './installer.mjs'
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
const manifest = JSON.parse(await readFile(join(base, 'manifest.json'), 'utf8'))
const versions = JSON.parse(await readFile(join(base, 'versions.json'), 'utf8'))
if (versions[manifest.version] !== manifest.minAppVersion)
  throw Error('Record the desktop plugin version and minimum app version in versions.json.')
await mkdir(out, { recursive: true })
await cp(license, join(out, 'js-sha256-LICENSE.txt'))
for (const name of ['manifest.json', 'styles.css']) await cp(join(base, name), join(out, name))
await cp(join(assets, 'LICENSES'), join(out, 'LICENSES'), { recursive: true })
for (const name of ['goldmark-LICENSE.txt', 'go-LICENSE.txt'])
  await cp(join(assets, name), join(out, 'LICENSES', name))
await cp(join(root, 'LICENSE'), join(out, 'LICENSE'))
// Obsidian downloads only the manifest, script and stylesheet. Carry the
// notices with the script even when the example vault is absent.
async function notices(names) {
  const lines = []
  for (const name of names) {
    const text = await readFile(join(out, name), 'utf8')
    if (!text.trim()) throw Error('Missing license text in ' + name)
    lines.push(name, text)
  }
  return { js: lines.join('\n').split(/\r\n?|\n|\u2028|\u2029/).map(line => '// ' + line).join('\n') }
}
const licenses = ['LICENSE', 'js-sha256-LICENSE.txt']
await build({
  entryPoints: [join(base, 'desktop.cjs')],
  outfile: join(out, 'main.js'),
  format: 'cjs',
  platform: 'node',
  target: 'es2022',
  bundle: true,
  external: ['obsidian'],
  plugins: [embeddedRuntime(assets)],
  footer: await notices([
    ...licenses, 'LICENSES/DEPENDENCIES.txt', 'LICENSES/Geist-OFL.txt',
    'LICENSES/forma-NOTICE.md', 'LICENSES/forma.txt', 'LICENSES/lobehub-icons.txt',
    'LICENSES/open-diagram.txt',
  ]),
})

await mkdir(mobile, { recursive: true })
await cp(join(root, 'LICENSE'), join(mobile, 'LICENSE'))
await cp(license, join(mobile, 'js-sha256-LICENSE.txt'))
await cp(join(base, 'mobile.css'), join(mobile, 'styles.css'))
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
  footer: await notices(licenses),
  bundle: true,
  external: ['obsidian'],
})

if (process.env.OBSIDIAN_INSTALL_DIR)
  await stageDesktop(out, resolve(process.env.OBSIDIAN_INSTALL_DIR))
