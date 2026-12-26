import { readFile, writeFile, mkdir } from 'node:fs/promises'
import { join, resolve } from 'node:path'
import { createNativeEngine } from '@nexusfox88/iso-topology-sdk/node'
import { createCompiler } from '@nexusfox88/iso-topology-sdk/markdown'

const root = resolve('input')
const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
const compiler = createCompiler({ engine, root, base: '/handbook/diagrams/' })
try {
  await mkdir('public/diagrams', { recursive: true })
  await mkdir('src/content/docs', { recursive: true })
  for (const file of ['plan.md', 'briefing.md']) {
    const result = await compiler.compile(file, await readFile(join(root, file), 'utf8'))
    if (result.issues.length || result.assets.size !== 1)
      throw Error('Check the diagram in ' + file)
    for (const [name, svg] of result.assets) await writeFile(join('public/diagrams', name), svg)
    if (file === 'plan.md')
      await writeFile('src/rendered.mjs', 'export const plan=' + JSON.stringify(result.markdown))
    else await writeFile('src/content/docs/briefing.md', result.markdown)
  }
} finally {
  engine.dispose()
}
