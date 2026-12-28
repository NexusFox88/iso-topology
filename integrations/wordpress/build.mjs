import { build } from 'esbuild'
import { mkdir, cp, copyFile } from 'node:fs/promises'
import { resolve, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { embeddedRuntime } from '../embedded.mjs'

const base = fileURLToPath(new URL('.', import.meta.url))
const root = resolve(base, '../..')
const sdk = resolve(process.env.RENDERER_DIR || join(root, 'dist/sdk'))
const out = resolve(process.env.OUT_DIR || join(root, 'dist/wordpress/iso-topology'))
await mkdir(out, { recursive: true })
for (const name of ['iso-topology.php', 'block.json', 'README.md'])
  await copyFile(join(base, name), join(out, name))
await copyFile(join(root, 'LICENSE'), join(out, 'LICENSE'))
await cp(join(sdk, 'LICENSES'), join(out, 'LICENSES'), { recursive: true })
for (const name of ['goldmark-LICENSE.txt', 'go-LICENSE.txt'])
  await copyFile(join(sdk, name), join(out, 'LICENSES', name))
for (const entry of ['editor.jsx', 'renderer.js'])
  await build({
    entryPoints: [join(base, entry)],
    outdir: out,
    target: 'es2022',
    format: entry === 'editor.jsx' ? 'iife' : 'esm',
    jsxFactory: 'wp.element.createElement',
    bundle: true,
    minify: true,
    plugins: [embeddedRuntime(sdk)],
  })
