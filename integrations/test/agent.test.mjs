import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { test } from 'node:test'
import { parse } from 'yaml'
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

test('The Copilot configuration starts a read-only server with both NAS connections', async () => {
  const script = (name) => fileURLToPath(new URL('../agent/' + name, import.meta.url))
  const config = JSON.parse(await readFile(script('copilot.json'), 'utf8'))
  assert.deepEqual(Object.keys(config.mcpServers), ['office-ticket'])
  const server = config.mcpServers['office-ticket']
  assert.deepEqual(server, {
    type: 'local',
    command: 'node',
    args: ['integrations/agent/lab.mjs', '--ticket-only'],
    tools: ['read_ticket'],
  })
  const page = await readFile(script('kit/ticket.html'), 'utf8')
  const vscode = JSON.parse(page.match(/<pre><code>(\{[^]*?\})<\/code><\/pre>/)[1])
  assert.deepEqual(vscode.servers['office-ticket'], {
    type: 'stdio',
    command: server.command,
    args: ['${workspaceFolder}/' + server.args[0], server.args[1]],
  })
  const input = [
    ['tools/list', {}],
    ['tools/call', { name: 'read_ticket', arguments: {} }],
    ['tools/call', { name: 'read_ticket', arguments: { path: 'other.json' } }],
  ].map(([method, params], id) => JSON.stringify({ method, params, id, jsonrpc: '2.0' })).join('\n')
  const result = execFileSync(process.execPath, server.args, {
    cwd: fileURLToPath(new URL('../../', import.meta.url)),
    input: input + '\n',
    encoding: 'utf8',
    timeout: 5000,
  }).trim().split('\n').map((line) => JSON.parse(line).result)
  assert.deepEqual(result[0].tools.map((tool) => tool.name), server.tools)
  assert.equal(result[0].tools[0].annotations.readOnlyHint, true)
  assert.equal(result[2].isError, true)
  const card = JSON.parse(result[1].content[0].text)
  const offline = execFileSync(process.execPath, [script('ticket.mjs')], { encoding: 'utf8' })
  for (const name of ['before', 'office-network']) {
    const scene = parse(JSON.parse(await read(name)).source).nodes.scene
    const storage = scene.connectors
      .filter(({ to }) => to.startsWith('nas.'))
      .map(({ from, to }) => ({ from, to }))
    assert.equal(storage.length, 2)
    assert.deepEqual(card.keepStorageLinks, storage)
    assert.equal(scene.connectors.length - 1, card.unchangedLinks)
    const { from, to, label } = scene.connectors.find((edge) => edge.to.startsWith('build.'))
    assert.deepEqual(card.ticket.connections[name === 'before' ? 'remove' : 'add'], [{ from, to }])
    assert.equal(label, name === 'before' ? card.currentLabel : card.requestedLabel)
    for (const edge of [...storage, { from, to }]) {
      const connection = edge.from + ' → ' + edge.to
      assert.ok(offline.includes(connection))
      assert.ok(page.includes(connection))
    }
    assert.ok(offline.includes(label))
    assert.ok(page.includes(label))
  }
  assert.match(offline, /Core A/)
  assert.match(offline, /Core B/)
  assert.match(offline, /8 other links/)
})

test('Cursor exercise is scoped to a new workspace and a read-before-preview ticket', async (t) => {
  const dir = await mkdtemp(join(tmpdir(), 'Cursor lab 练习 '))
  t.after(() => rm(dir, { recursive: true, force: true }))
  const setup = fileURLToPath(new URL('../agent/setup-cursor.mjs', import.meta.url))
  const workspace = join(dir, 'Office C17')
  const binary = process.env.ISOTOPO_MCP_BINARY
  const run = (target, exe) =>
    execFileSync(process.execPath, [setup, target, ...(exe ? [exe] : [])], {
      cwd: dir, timeout: 10000, encoding: 'utf8', stdio: 'pipe',
    })
  assert.throws(() => run(workspace, join(dir, 'missing')), /isotopo-mcp/)
  assert.deepEqual(await readdir(dir), [])
  assert.match(run(workspace, binary), /office-c17/)
  const config = join(workspace, '.cursor', 'mcp.json')
  const raw = await readFile(config, 'utf8')
  const { mcpServers } = JSON.parse(raw)
  assert.deepEqual(Object.keys(mcpServers), ['office-c17'])
  assert.throws(() => run(workspace, binary), /already exists/)
  assert.equal(await readFile(config, 'utf8'), raw)
  const { command, args, env } = mcpServers['office-c17']
  assert.equal(command, process.execPath)
  assert.deepEqual(Object.keys(env), ['ISOTOPO_MCP_BINARY'])
  assert.equal(args[1], '--guided')
  const call = (name, values = {}) => ({ method: 'tools/call', params: { name, arguments: values } })
  const preview = call('preview_ticket', { ticket: 'C17' })
  const patch = call('preview_patch', {
    from: 'sw_b.port-right', to: 'build.port-left', label: 'C17 · B08',
  })
  const invoke = (...requests) =>
    execFileSync(command, args, {
      cwd: dir, env: { ...process.env, ...env }, timeout: 60000, encoding: 'utf8',
      input: requests.map((req, id) => JSON.stringify({ jsonrpc: '2.0', id, ...req })).join('\n') + '\n',
    }).trim().split('\n').map((line) => JSON.parse(line).result)
  const [list, first, invalid, stillBlocked, readOK, lowerLevel, extra, another] = invoke(
    { method: 'tools/list' }, preview, call('read_ticket', { path: '.' }), preview,
    call('read_ticket'), patch, call('preview_ticket', { ticket: 'C17', output: dir }),
    call('preview_ticket', { ticket: 'C18' }),
  )
  assert.deepEqual(list.tools.map(({ name }) => name), ['read_ticket', 'preview_ticket'])
  for (const result of [first, invalid, stillBlocked, lowerLevel, extra, another])
    assert.equal(result.isError, true)
  assert.match(first.content[0].text, /read_ticket/)
  assert.equal(JSON.parse(readOK.content[0].text).ticketId, 'C17')
  assert.deepEqual((await readdir(workspace)).sort(), ['.cursor', 'office.isotopo.json'])
  const [fresh, , accepted, duplicate] = invoke(preview, call('read_ticket'), preview, preview)
  assert.equal(fresh.isError, true)
  assert.equal(accepted.isError, false)
  assert.equal(duplicate.isError, true)
  const receipt = JSON.parse(accepted.content[0].text)
  assert.equal(receipt.status, 'pending-review')
  assert.equal(receipt.unchanged, 8)
  assert.equal(receipt.moved, 0)
  assert.equal(receipt.saved, false)
  assert.equal(receipt.review, 'proposal/review.html')
  assert.equal(receipt.replay, 'proposal/player.html')
  assert.equal(accepted.content[0].text.includes('Cursor lab'), false)
  assert.deepEqual(receipt.files.sort(), (await readdir(join(workspace, 'proposal'))).sort())
  assert.equal(await readFile(join(workspace, 'office.isotopo.json'), 'utf8'), await read('before'))
  assert.equal(await readFile(join(workspace, 'proposal', 'candidate.isotopo.json'), 'utf8'), await read('office-network'))
})
