import { readFile } from 'node:fs/promises'
import { join } from 'node:path'
export function embeddedRuntime(assets) {
  return {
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
              (await readFile(new URL('./sdk/worker-runtime.js', import.meta.url), 'utf8')),
          }
        if (path !== 'lite') throw Error('Unknown offline asset')
        return { loader: 'binary', contents: await readFile(join(assets, 'lite.wasm.gz')) }
      })
    },
  }
}
