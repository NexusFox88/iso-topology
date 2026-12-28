import { readFileSync } from 'node:fs'
import { createCompiler } from '../sdk/markdown.js'
import { createNativeEngine } from '../sdk/node.js'

async function compile() {
  const { root, file, base, markdown, binary } = JSON.parse(readFileSync(0, 'utf8'))
  const engine = await createNativeEngine({ binary })
  try {
    const compiler = createCompiler({ engine, root, base })
    const page = await compiler.compile(file, markdown)
    const { markdown: html, assets, dependencies } = page
    process.stdout.write(JSON.stringify({ markdown: html, assets: [...assets], dependencies }))
  } finally {
    engine.dispose()
  }
}
compile().catch((error) => {
  console.error(error.message)
  process.exitCode = 1
})
