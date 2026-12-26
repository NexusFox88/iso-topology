import { spawn } from 'node:child_process'
import { createInterface } from 'node:readline'
import { isAbsolute } from 'node:path'
import { once } from 'node:events'

// One sequential session. Do not put project bytes, file names, or process
// environment into the audit record.
export async function withServer(binary, audit, job) {
  if (binary !== 'isotopo-mcp' && !isAbsolute(binary))
    throw Error('Expected an absolute MCP executable path.')
  const server = spawn(binary, [], { stdio: ['pipe', 'pipe', 'inherit'] })
  const lines = createInterface({ input: server.stdout, crlfDelay: Infinity })[
    Symbol.asyncIterator
  ]()
  let id = 0
  const stop = () => server.kill()
  const crashed = once(server, 'exit').then(() => {
    throw Error('MCP server exited before returning a result.')
  })
  // Ensure a normal shutdown in finally cannot create an unhandled rejection.
  crashed.catch(() => {})
  server.stdin.on('error', stop)
  async function request(method, params, notify = false) {
    const message = { jsonrpc: '2.0', method, params }
    if (!notify) message.id = ++id
    server.stdin.write(JSON.stringify(message) + '\n')
    if (notify) return
    let timer
    try {
      const line = await Promise.race([
        lines.next(),
        crashed,
        new Promise((_, fail) => {
          timer = setTimeout(() => fail(Error(method + ' timed out.')), 90000)
        }),
      ])
      if (line.done) throw Error('Missing MCP response.')
      const response = JSON.parse(line.value)
      if (
        response.jsonrpc !== '2.0' ||
        response.id !== id ||
        response.error ||
        !response.result ||
        response.result.isError
      )
        throw Error('MCP request failed: ' + (params.name || method))
      audit.push({ id, method, ...(params.name ? { tool: params.name } : {}) })
      return response.result
    } finally {
      clearTimeout(timer)
    }
  }
  try {
    const handshake = await request('initialize', {
      protocolVersion: '2025-06-18',
      capabilities: {},
      clientInfo: { name: 'network-change', version: '1.0' },
    })
    if (!handshake.capabilities?.tools) throw Error('Server does not offer diagram tools.')
    await request('notifications/initialized', {}, true)
    const { tools } = await request('tools/list', {})
    const available = new Set(tools.map((t) => t.name))
    const call = async (name, args) => {
      if (!available.has(name)) throw Error('Missing tool: ' + name)
      const r = await request('tools/call', { name, arguments: args })
      return r.structuredContent ?? JSON.parse(r.content[0].text)
    }
    return await job(call, available)
  } finally {
    server.stdin.end()
    stop()
  }
}
