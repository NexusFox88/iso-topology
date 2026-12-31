import { build } from 'esbuild'
import { readFile, writeFile } from 'node:fs/promises'
import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'

// Excalidraw registers its fallback font URLs during module initialization,
// even on boards with system fonts. Preload its pinned local assets instead.
let fonts = 0
const offlineFonts = {
  name: 'offline-fonts',
  setup(builder) {
    builder.onLoad({ filter: /excalidraw[\/\\]dist[\/\\]prod[\/\\].*\.js$/ }, async ({ path }) => {
      const source = await readFile(path, 'utf8')
      return {
        loader: 'js',
        contents: source.replace(/"\.\/(fonts\/[\w/-]+\.woff2)"/g, (_, file) => {
          fonts++
          return (
            '"data:font/woff2;base64,' +
            readFileSync(resolve(dirname(path), file)).toString('base64') +
            '"'
          )
        }),
      }
    })
  },
}
const {
  outputFiles: [bundle],
} = await build({
  loader: { '.excalidraw': 'json' },
  entryPoints: ['page.js'],
  bundle: true,
  minify: true,
  write: false,
  plugins: [offlineFonts],
  conditions: ['production'],
  define: { 'process.env.NODE_ENV': '"production"' },
  legalComments: 'inline',
})
if (!fonts || bundle.text.includes('"./fonts/')) throw Error('Cannot confirm offline font assets.')
const html = await readFile('page.html', 'utf8')
await writeFile(
  'preview.html',
  html.replace(
    '<!--bundle-->',
    () => '<script>' + bundle.text.replaceAll(/<\/script/gi, '<\\/script') + '</script>',
  ),
)
