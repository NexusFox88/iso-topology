import { readFile, stat } from 'node:fs/promises'
import { createNativeEngine } from '../sdk/node.js'
import { evaluate } from './check.js'

async function read(path) {
  if ((await stat(path)).size > 2097152) throw Error('Use a smaller project or policy file.')
  return JSON.parse(await readFile(path, 'utf8'))
}
async function main() {
  const [policyFile, candidate, baseline] = process.argv.slice(2)
  if (!candidate) throw Error('Usage: node run.js POLICY CANDIDATE [BASELINE]')
  const policy = await read(policyFile)
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  try {
    async function graph(file) {
      const project = await read(file)
      const result = await engine.render(engine.open(JSON.stringify(project)))
      return {
        nodes: result.nodes,
        connections: result.connections ?? [],
        positions: project.layout_state?.positions,
      }
    }
    const result = evaluate(
      policy,
      await graph(candidate),
      baseline ? await graph(baseline) : undefined,
    )
    console.log(JSON.stringify(result, null, 2))
    process.exitCode = result.rules.some((r) => r.status === 'error') ? 2 : result.blocked ? 1 : 0
  } finally {
    engine.dispose()
  }
}
main().catch((error) => {
  console.log(
    JSON.stringify({ version: 1, blocked: true, status: 'error', message: error.message }),
  )
  process.exitCode = 2
})
