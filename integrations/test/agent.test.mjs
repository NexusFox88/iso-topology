import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFile, writeFile, mkdtemp, rm, readdir } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { propose } from '../agent/c17.mjs'
import { withServer } from '../agent/stdio.mjs'

const server = process.env.ISOTOPO_MCP_BINARY || 'isotopo-mcp'
const read = (n) =>
  readFile(
    new URL('../../docs/assets/office-network/' + n + '.isotopo.json', import.meta.url),
    'utf8',
  )
test('MCP negotiates tools, previews the change once and never overwrites the saved file', async (t) => {
  const dir = await mkdtemp(join(tmpdir(), 'agent project '))
  t.after(() => rm(dir, { recursive: true, force: true }))
  const path = join(dir, 'C17.isotopo.json')
  const output = join(dir, 'changes')
  const [before, approved, nas] = await Promise.all(['before', 'office-network', 'wrong'].map(read))
  await writeFile(path, before)
  const audit = []
  const args = { path, output, server, audit }
  const proposed = await propose(args)
  assert.equal(proposed.status, 'pending-review')
  assert.equal(proposed.saved, false)
  assert.equal(proposed.unchanged, 8)
  assert.deepEqual(
    audit.map((c) => c.tool || c.method),
    ['initialize', 'tools/list', 'iso_capabilities', 'iso_design', 'iso_review', 'iso_motion'],
  )
  const project = join(output, 'candidate.isotopo.json')
  assert.deepEqual(JSON.parse(await readFile(project, 'utf8')), JSON.parse(approved))
  assert.match(await readFile(join(output, 'player.html'), 'utf8'), /<html/i)
  await assert.rejects(propose(args), /already exists/)
  assert.equal((await propose({ ...args, path: project })).status, 'already-applied')
  assert.equal(audit.length, 6)
  assert.equal(await readFile(path, 'utf8'), before)
  const moved = JSON.parse(approved)
  moved.layout_state.positions.build.x += 40
  for (const [name, candidate, expected] of [
    ['unchanged', JSON.parse(before), 'violation'],
    ['NAS', JSON.parse(nas), 'violation'],
    ['wrong-label', JSON.parse(approved.replace('C17 · B08', 'C17 · B07')), 'pass'],
    ['moved', moved, 'pass'],
  ]) {
    const result = await propose({ ...args, candidate, output: join(dir, name) })
    assert.equal(result.status, 'rejected', name)
    assert.equal(result.endpointStatus, expected, name)
    if (name === 'wrong-label') assert.match(result.reason, /B08/)
    if (name === 'moved') assert.match(result.reason, /layout/)
    if (name === 'NAS') assert.match(result.reason, /endpoints/)
    assert.equal(await readFile(path, 'utf8'), before)
  }
  assert.deepEqual((await readdir(dir)).sort(), ['C17.isotopo.json', 'changes'])
  await writeFile(path, nas)
  await assert.rejects(propose({ ...args, output: join(dir, 'dirty') }), /clean C17/)
  assert.equal(await readFile(path, 'utf8'), nas)
  await assert.rejects(
    withServer(server, [], (call) => call('not_a_real_tool', {})),
    /Missing tool/,
  )
})

test('the C17 training client can correct a rejected patch without writing its input', async (t) => {
  const dir = await mkdtemp(join(tmpdir(), 'C17 demo '))
  t.after(() => rm(dir, { recursive: true, force: true }))
  const path = join(dir, 'input.isotopo.json')
  const before = await read('before')
  await writeFile(path, before)
  const output = join(dir, 'review')
  const input =
    [
      { method: 'initialize', params: { protocolVersion: '2025-06-18' } },
      { method: 'tools/list' },
      { method: 'tools/call', params: { name: 'read_ticket' } },
      {
        method: 'tools/call',
        params: {
          name: 'preview_patch',
          arguments: {
            from: 'sw_a.port-front,build.port-back',
            to: 'sw_b.port-right,build.port-left',
            label: 'C17 · B08',
          },
        },
      },
      ...['nas.port-front', 'sw_b.port-right', 'sw_b.port-right'].map((from) => ({
        method: 'tools/call',
        params: {
          name: 'preview_patch',
          arguments: { from, to: 'build.port-left', label: 'C17 · B08' },
        },
      })),
    ]
      .map((req, i) => JSON.stringify({ ...req, id: i + 1, jsonrpc: '2.0' }))
      .join('\n') + '\n'
  const response = execFileSync(
    process.execPath,
    [fileURLToPath(new URL('../agent/lab.mjs', import.meta.url)), path, output],
    { input, encoding: 'utf8', timeout: 60000 },
  )
  const replies = response
    .trim()
    .split('\n')
    .map((l) => JSON.parse(l).result)
  assert.equal(replies.length, 7)
  const decode = (i) => JSON.parse(replies[i].content[0].text)
  assert.equal(decode(2).currentLabel, 'C17 · A08')
  assert.equal(decode(2).requestedLabel, 'C17 · B08')
  assert.equal(decode(2).ticket.connections.add[0].from, 'sw_b.port-right')
  assert.equal(replies[3].isError, true)
  assert.match(decode(3), /one port per field/)
  assert.equal(decode(4).status, 'rejected')
  assert.equal(decode(5).status, 'pending-review')
  assert.equal(replies[6].isError, true)
  assert.equal(await readFile(path, 'utf8'), before)
  assert.deepEqual(
    JSON.parse(await readFile(join(output, 'candidate.isotopo.json'), 'utf8')),
    JSON.parse(await read('office-network')),
  )
})

test('Office ticket resolves both ports and produces a portable review without user editor changes', async (t) => {
  const dir = await mkdtemp(join(tmpdir(), 'office ticket '))
  t.after(() => rm(dir, { recursive: true, force: true }))
  const path = join(dir, 'input.isotopo.json')
  const before = await read('before')
  await writeFile(path, before)
  const output = join(dir, 'handoff')
  const requests = [
    { method: 'tools/list' },
    { method: 'tools/call', params: { name: 'read_ticket' } },
    ...[{}, { ticket: 'C18' }, { ticket: 'C17', from: 'nas.port-front' }, { ticket: 'C17', path },
      { ticket: 'C17' }].map((args) => ({
      method: 'tools/call',
      params: { name: 'preview_ticket', arguments: args },
    })),
  ]
  const result = execFileSync(
    process.execPath,
    [fileURLToPath(new URL('../agent/lab.mjs', import.meta.url)), path, output],
    {
      input: requests.map((req, id) => JSON.stringify({ jsonrpc: '2.0', id, ...req })).join('\n') + '\n',
      encoding: 'utf8',
      timeout: 60000,
    },
  ).trim().split('\n').map((line) => JSON.parse(line).result)
  assert.ok(result[0].tools.some((tool) => tool.name === 'preview_ticket'))
  assert.equal(JSON.parse(result[1].content[0].text).ticketId, 'C17')
  for (const refusal of result.slice(2, 6)) assert.equal(refusal.isError, true)
  const receipt = JSON.parse(result[6].content[0].text)
  assert.equal(receipt.status, 'pending-review')
  assert.equal(receipt.saved, false)
  assert.equal(receipt.unchanged, 8)
  assert.equal(receipt.moved, 0)
  assert.deepEqual(receipt.unverified, [])
  assert.deepEqual(receipt.patch, { from: 'sw_b.port-right', to: 'build.port-left', label: 'C17 · B08' })
  assert.deepEqual(receipt.files.sort(), (await readdir(output)).sort())
  const file = (name) => readFile(join(output, name), 'utf8')
  const candidate = await file('candidate.isotopo.json')
  assert.equal(candidate, await read('office-network'))
  assert.equal(await readFile(path, 'utf8'), before)
  assert.equal(await file('before.isotopo.json'), before)
  for (const [view, suffix] of [['plan', '-flat'], ['isometric', '']]) {
    const reference = new URL('../../docs/assets/office-network/office-network' + suffix + '.svg', import.meta.url)
    assert.equal(await file(view + '.svg'), await readFile(reference, 'utf8'))
  }
  const page = await file('review.html')
  assert.doesNotMatch(page, /<script|https?:/i)
  assert.equal(Buffer.from(page.match(/base64,([^"]+)"/)[1], 'base64').toString(), candidate)
  assert.deepEqual(JSON.parse(await file('Office.code-workspace')), {
    folders: [{ path: '.' }],
    settings: { 'workbench.editorAssociations': { 'candidate.isotopo.json': 'isoTopology.visual' } },
  })
})

test('Ticket-only MCP never accepts a write, including a direct tool invocation', () => {
  const requests = [
    { method: 'tools/list' },
    { method: 'tools/call', params: { name: 'read_ticket', arguments: {} } },
    {
      method: 'tools/call',
      params: {
        name: 'preview_patch',
        arguments: { from: 'sw_b.port-right', to: 'build.port-left', label: 'C17 · B08' },
      },
    },
    { method: 'tools/call', params: { name: 'preview_ticket', arguments: { ticket: 'C17' } } },
  ]
  const result = execFileSync(
    process.execPath,
    [fileURLToPath(new URL('../agent/lab.mjs', import.meta.url)), '--ticket-only'],
    {
      input:
        requests.map((r, i) => JSON.stringify({ ...r, jsonrpc: '2.0', id: i + 1 })).join('\n') +
        '\n',
      encoding: 'utf8',
      timeout: 5000,
    },
  )
    .trim()
    .split('\n')
    .map((line) => JSON.parse(line).result)
  assert.deepEqual(
    result[0].tools.map((t) => t.name),
    ['read_ticket'],
  )
  assert.equal(JSON.parse(result[1].content[0].text).requestedLabel, 'C17 · B08')
  assert.equal(result[3].isError, true)
  assert.equal(result[2].isError, true)
  assert.match(result[2].content[0].text, /Read-only/)
})
