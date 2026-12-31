import { mkdir, copyFile, cp } from 'node:fs/promises'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { build } from 'esbuild'

const root = fileURLToPath(new URL('.', import.meta.url))
const out = resolve(process.argv[2] ?? 'dist/netbox')
await mkdir(out)
await build({
  entryPoints: [join(root, 'import.js')],
  outfile: join(out, 'import.mjs'),
  bundle: true,
  platform: 'node',
  target: 'node20',
  format: 'esm',
})
await copyFile(join(root, 'README.md'), join(out, 'README.md'))
await copyFile(join(root, '../../LICENSE'), join(out, 'LICENSE'))
await cp(join(root, 'example'), join(out, 'example'), { recursive: true })

await cp(join(root, 'topology-views'),join(out,'topology-views'),{recursive:true})
