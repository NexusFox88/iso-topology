import { build } from 'esbuild'
import { copyFile, mkdir, readFile, writeFile } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'
import { join, resolve } from 'node:path'

const here = fileURLToPath(new URL('.', import.meta.url))
const out = resolve(process.argv[2] ?? 'dist/figma')
const id = process.env.FIGMA_PLUGIN_ID
if (id && !/^\d+$/.test(id)) throw Error('Expected a numeric ID from Figma.')
await mkdir(out, { recursive: true })
const bundle = async name => (await build({
  entryPoints: [join(here, name + '.js')], write: false, platform: 'browser', target: 'es2017',
  bundle: true, format: 'iife', minify: true, define: { process: 'undefined' },
})).outputFiles[0].text
const ui = await readFile(join(here, 'ui.html'), 'utf8')
const picker = await bundle('picker')
await writeFile(join(out, 'ui.html'), ui.replace('/* picker */', () => picker))
await writeFile(join(out, 'main.js'), await bundle('main'))
await writeFile(join(out, id ? 'manifest.json' : 'manifest.template.json'), JSON.stringify({
  name: 'iso-topology', id, api: '1.0.0', main: 'main.js', ui: 'ui.html',
  editorType: ['figma', 'figjam'], documentAccess: 'dynamic-page', networkAccess: { allowedDomains: ['none'] },
}, null, 2))
await copyFile(join(here, '../../LICENSE'), join(out, 'LICENSE'))
await copyFile(join(here, '../node_modules/js-sha256/LICENSE.txt'), join(out, 'js-sha256-LICENSE.txt'))
