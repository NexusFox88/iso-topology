// Entry point at the root of the extracted platform kit.
import { fileURLToPath } from 'node:url'
import { setup } from './integrations/agent/setup-cursor.mjs'

const name = process.platform === 'win32' ? 'isotopo-mcp.exe' : 'isotopo-mcp'
const binary = fileURLToPath(new URL('./bin/' + name, import.meta.url))
setup(process.argv[2] || 'Office-C17', binary, ...process.argv.slice(3)).catch((error) => {
  console.error(error.message)
  process.exitCode = 1
})
