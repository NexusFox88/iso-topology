// A deliberately narrow teaching server for the sample office. It has no
// write-back tool. Paths are fixed by the operator before the client connects.
import { createInterface } from 'node:readline'
import { readFile } from 'node:fs/promises'
import { resolve } from 'node:path'
import { propose, requestedLabel } from './c17.mjs'

const argv = process.argv.slice(2)
const [project, directory] = argv
const readOnly = project === '--ticket-only'
const guided = project === '--guided'
if (readOnly && argv.length !== 1) throw Error('Ticket mode accepts no project paths.')
if (guided && (!directory || argv.length !== 2)) throw Error('Pass --guided and the Office folder.')
if (!readOnly && (!project || !directory || argv.length !== 2))
  throw Error('Pass a baseline file and an unused proposal directory.')
const path = guided ? resolve(directory, 'office.isotopo.json') : readOnly ? null : resolve(project)
const output = guided ? resolve(directory, 'proposal') : readOnly ? null : resolve(directory)
const ticket = JSON.parse(
  await readFile(new URL('../../docs/assets/office-network/ticket.json', import.meta.url), 'utf8'),
)
const tools = [
  {
    name: 'read_ticket',
    description:
      'Read the approved move and the exact diagram attachment mapping for the office exercise.',
    annotations: { readOnlyHint: true },
    inputSchema: { type: 'object', additionalProperties: false, properties: {} },
  },
  {
    name: 'preview_ticket',
    description:
      'Preview the approved Office move from Access A to Access B for Build 02. Read the ticket first. The server resolves both ports, checks the change and returns two views and a replay. Never saves the original.',
    annotations: { destructiveHint: false, openWorldHint: false },
    inputSchema: {
      type: 'object',
      additionalProperties: false,
      required: ['ticket'],
      properties: { ticket: { type: 'string', enum: ['C17'] } },
    },
  },
  {
    name: 'preview_patch',
    description:
      'Propose one C17 endpoint pair and a visible jack label. Runs local design, verification and replay. Only a passing patch creates a separate proposal. Never saves the baseline.',
    annotations: { destructiveHint: false, openWorldHint: false },
    inputSchema: {
      type: 'object',
      additionalProperties: false,
      required: ['from', 'to', 'label'],
      properties: {
        from: {
          type: 'string',
          description: 'One source port on the new connection, from ticket.connections.add[0].from.',
          enum: ['sw_a.port-front', 'sw_b.port-right', 'nas.port-front'],
        },
        to: {
          type: 'string',
          description: 'One destination port on the new connection, from ticket.connections.add[0].to.',
          enum: ['build.port-left', 'build.port-back'],
        },
        label: {
          type: 'string',
          description: 'Use the requestedLabel from read_ticket, including the middle dot.',
        },
      },
    },
  },
]
const available = tools.filter(({ name }) => {
  if (readOnly) return name === 'read_ticket'
  if (guided) return name === 'read_ticket' || name === 'preview_ticket'
  return true
})
let ticketRead = false

function result(value, isError = false) {
  return { content: [{ type: 'text', text: JSON.stringify(value) }], isError }
}
async function handle(method, params) {
  if (method === 'initialize')
    return {
      protocolVersion: params.protocolVersion,
      capabilities: { tools: {} },
      serverInfo: { name: 'c17-lab', version: '1.0.0' },
    }
  if (method === 'ping') return {}
  if (method === 'tools/list') return { tools: available }
  if (method !== 'tools/call') return
  const args = params.arguments === undefined ? {} : params.arguments
  if (!args || typeof args !== 'object' || Array.isArray(args))
    return result('Expected an object of tool arguments.', true)
  if (params.name === 'read_ticket' && !Object.keys(args).length) {
    ticketRead = true
    return result({
      ticket,
      ticketId: 'C17',
      work: 'Move Build 02 eth0 from Access A jack 08 to Access B jack 08. Keep the other eight routes and all positions. The jack number is a label, not a geometric port.',
      currentLabel: 'C17 · A08',
      requestedLabel,
      mapping: { sw_a: 'Access A', sw_b: 'Access B', build: 'Build 02', nas: 'Network storage' },
    })
  }
  if (readOnly) return result('Read-only exercise. Only read_ticket is available.', true)
  const approved = params.name === 'preview_ticket'
  if (guided && (!ticketRead || !approved))
    return result('Call read_ticket with {} first, then preview_ticket with the returned ticket ID.', true)
  if (approved) {
    if (Object.keys(args).length !== 1 || args.ticket !== 'C17')
      return result('Use only the ticket ID returned by read_ticket. Do not supply ports or paths.', true)
  } else if (params.name !== 'preview_patch' || Object.keys(args).sort().join(',') !== 'from,label,to')
    return result('Use read_ticket or provide exactly from, to and label.', true)
  const patch = approved ? { ...ticket.connections.add[0], label: requestedLabel } : args
  const audit = []
  try {
    const report = await propose({
      path,
      output,
      patch,
      handoff: approved,
      server: process.env.ISOTOPO_MCP_BINARY,
      audit,
    })
    return result({
      ...report,
      patch,
      tools: audit.map((e) => e.tool || e.method),
      ...(report.status === 'pending-review'
        ? {
            ...(guided && { review: 'proposal/review.html', replay: 'proposal/player.html' }),
            files: [
              'candidate.isotopo.json',
              'review.json',
              'player.html',
              'proposal.json',
              ...(report.artifacts ?? []),
            ],
          }
        : {}),
    })
  } catch (error) {
    return result(
      error.code
        ? 'Local file operation failed (' +
            error.code +
            '). Choose a clean project and new directory.'
        : error.message,
      true,
    )
  }
}
for await (const line of createInterface({ input: process.stdin, crlfDelay: Infinity })) {
  let id = null
  try {
    const req = JSON.parse(line)
    if (req.id == null) continue
    id = req.id
    const value = await handle(req.method, req.params || {})
    console.log(
      JSON.stringify(
        value === undefined
          ? { jsonrpc: '2.0', id, error: { code: -32601, message: 'Unknown method' } }
          : { jsonrpc: '2.0', id, result: value },
      ),
    )
  } catch {
    console.log(
      JSON.stringify({
        jsonrpc: '2.0',
        id,
        error: { code: -32600, message: 'Invalid lab request' },
      }),
    )
  }
}
