import { build } from 'esbuild'
import { readFile, cp, mkdir } from 'node:fs/promises'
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
  plugins: [
    {
      name: 'offline-runtime',
      setup(builder) {
        builder.onResolve({ filter: /^embedded:/ }, ({ path }) => ({
          path: path.slice(9),
          namespace: 'embedded',
        }))
        builder.onLoad({ filter: /.*/, namespace: 'embedded' }, async ({ path }) => {
          if (path === 'worker')
            return {
              loader: 'text',
              contents:
                (await readFile(join(assets, 'wasm_exec.js'), 'utf8')) +
                '\n;' +
                (await readFile(join(assets, 'worker-runtime.js'), 'utf8')),
            }
          if (path !== 'lite') throw Error('Unknown offline asset')
          return { loader: 'binary', contents: await readFile(join(assets, 'lite.wasm.gz')) }
        })
      },
    },
  ],
})
