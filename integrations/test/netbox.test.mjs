import assert from 'node:assert/strict'
import { test } from 'node:test'
import { readFileSync, mkdtempSync, existsSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { inventory, changes } from '../netbox/inventory.js'
import { collect, resources } from '../netbox/snapshot.js'
import { project } from '../netbox/project.js'
const example = fileURLToPath(new URL('../netbox/example/office.json', import.meta.url))
const parse = (file) => JSON.parse(readFileSync(file, 'utf8'))
const input = parse(example)
const rewire = () => {
  const next = structuredClone(input)
  next.cables[2].a_terminations[0].object_id = 38
  return next
}

test('NetBox: scoped IDs survive duplicate or missing names and unsupported ends', () => {
  const data = structuredClone(input)
  data.devices[1].name = data.devices[2].name
  delete data.devices[4].name
  data.cables[3].a_terminations[0].object_type = 'dcim.frontport'
  data.cables[0].a_terminations.push({ object_id: 77 })
  const all = inventory(data)
  assert.equal(all.devices[1].label, 'Leaf B #2')
  assert.equal(all.devices[2].label, 'Leaf B #3')
  assert.equal(all.devices[4].label, 'Device 5')
  assert.deepEqual(
    all.physical.map((l) => l.id),
    [2, 17],
  )
  assert.match(all.warnings.join(' '), /Cable 18.*d5 has no resolved/)
  const rack = inventory(data, { site: 1, rack: 3 })
  assert.deepEqual(
    rack.devices.map((n) => n.key),
    ['d4', 'd5'],
  )
  assert.deepEqual(rack.physical, [])
  assert.deepEqual(rack.devices[0].interfaces[0].addresses, [{ id: 1, address: '192.0.2.24/24' }])
  assert.equal(rack.devices[0].location.name, 'Lab')
  assert.throws(() => changes(all, rack), /differs/)
  assert.throws(() => inventory({ ...input, complete: false }), /complete/)
  assert.throws(
    () => inventory({ ...input, devices: input.devices.concat(input.devices) }),
    /duplicate ID/,
  )
  assert.throws(() => inventory({ ...input, cables: undefined }), /collection/)
})

test('NetBox: read-only, paginated, versioned and bounded snapshot', async () => {
  const log = []
  const root = 'https://inventory.invalid/api/'
  const transport = async (url, init) => {
    assert.equal(init.method, 'GET')
    assert.equal(init.redirect, 'error')
    assert.equal(init.headers.Authorization, 'Bearer fixture')
    assert.equal(url.origin, 'https://inventory.invalid')
    const path = url.pathname.slice(5, -1)
    const key = Object.keys(resources).find((k) => resources[k] === path)
    const offset = Number(url.searchParams.get('offset'))
    log.push('GET ' + path + ' offset=' + offset)
    const count = input[key].length
    return Response.json(
      {
        count,
        next: offset + 2 < count ? root + path + '/?offset=' + (offset + 2) : null,
        results: input[key].slice(offset, offset + 2),
      },
      { headers: { 'API-Version': input.version } },
    )
  }
  const result = await collect(root, 'fixture', transport)
  assert.deepEqual(inventory(result), inventory(input))
  assert.ok(log.length > 8)
  console.log(log.join('\n'))
  for (const issue of ['fail', 'truncated', 'version', 'cross-origin']) {
    let calls = 0
    await assert.rejects(
      collect(root, 'fixture', async (url, init) => {
        if (++calls === 1) return transport(url, init)
        if (issue === 'fail') throw Error('secret fixture')
        return Response.json(
          {
            count: 3,
            results: [{ id: 1 }],
            next: issue === 'cross-origin' ? 'https://elsewhere.invalid/' : null,
          },
          { headers: { 'API-Version': issue === 'version' ? '3.7' : '4.5' } },
        )
      }),
      (e) => /No snapshot/.test(e.message) && !e.message.includes('fixture'),
    )
    assert.equal(calls, 2)
  }
})

test('NetBox: only cable 17 changes, manual geometry and brand overrides survive', () => {
  const baseline = inventory(input),
    next = inventory(rewire())
  const changeset = changes(baseline, next)
  assert.equal(changeset.length, 1)
  assert.deepEqual(changeset[0].before.interfaces, [28, 41])
  assert.deepEqual(changeset[0].after.interfaces, [38, 41])
  const prev = project(baseline, 'physical')
  const source = JSON.parse(prev.source)
  source.nodes.scene.parts[1].style.palette.top = '#FFAA00'
  source.nodes.scene.parts[1].offset.wx += 20
  prev.layout_state.positions.d2.x += 20
  prev.source = JSON.stringify(source)
  const after = project(next, 'physical', prev)
  assert.deepEqual(after.layout_state, prev.layout_state)
  assert.deepEqual(JSON.parse(after.source).nodes.scene.parts, source.nodes.scene.parts)
  assert.deepEqual(project(next, 'logical'), project(baseline, 'logical'))
})

test('NetBox: CLI creates two editable projects and four traceable views without overwriting', (t) => {
  const dir = mkdtempSync(join(tmpdir(), 'rack sample '))
  t.after(() => rmSync(dir, { force: true, recursive: true }))
  const cli = fileURLToPath(new URL('../netbox/import.js', import.meta.url))
  const build = (...args) => spawnSync(process.execPath, [cli, ...args], { encoding: 'utf8' })
  const before = join(dir, 'before'),
    after = join(dir, 'after')
  const first = build('--file', example, before)
  assert.equal(first.status, 0, first.stderr)
  const path = join(dir, 'next.json')
  writeFileSync(path, JSON.stringify(rewire()))
  const second = build('--file', path, '--previous', before, after)
  assert.equal(second.status, 0, second.stderr)
  for (const [file, view] of Object.entries(parse(join(after, 'views.json')))) {
    assert.equal(view.issues.length, 0)
    assert.equal(view.links.length, 4)
    assert.equal(view.file, view.layer + '.isotopo.json')
    assert.match(readFileSync(join(after, file), 'utf8'), /<svg/)
    if (view.layer === 'logical')
      assert.deepEqual(readFileSync(join(after, file)), readFileSync(join(before, file)))
  }
  assert.equal(parse(join(after, 'changes.json')).length, 1)
  assert.notEqual(build('--file', example, after).status, 0)
  writeFileSync(path, JSON.stringify({ ...input, cables: [] }))
  const absent = join(dir, 'absent')
  assert.notEqual(build('--file', path, '--previous', before, absent).status, 0)
  assert.equal(existsSync(absent), false)
})

test('NetBox: small stars give every member a distinct axis and retain existing positions', () => {
  for (const layer of ['physical', 'logical']) {
    for (const count of [2, 3, 4]) {
      const devices = Array.from({ length: count }, (_, i) => ({ key: 'd' + i, label: 'Host ' + i }))
      const hub = { key: layer === 'physical' ? 'd9' : 'v9', label: 'Center' }
      const links = devices.map(({ key }) => ({ from: key, to: hub.key }))
      const data = { devices, vlans: [], physical: [], logical: [], [layer]: links }
      if (layer === 'physical') devices.push(hub)
      else data.vlans.push(hub)
      const initial = project(data, layer)
      const pos = initial.layout_state.positions
      const axes = links.map(({ from }) => {
        const dx = pos[from].x - pos[hub.key].x
        const dy = pos[from].y - pos[hub.key].y
        assert.ok(dx === 0 || dy === 0)
        assert.ok(dx || dy)
        return [Math.sign(dx), Math.sign(dy)].join()
      })
      assert.equal(new Set(axes).size, count)
      links.reverse()
      assert.deepEqual(project(data, layer, initial).layout_state.positions, pos)
    }
  }
})

test('NetBox: optional rack export requires placement and preserves jack identity on a move', async (t) => {
  const { rackSource } = await import('../netbox/racks.js')
  const { createNativeEngine } = await import('../sdk/node.js')
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  t.after(() => engine.dispose())
  const source = rackSource(input, inventory(input), 'd1')
  const files = await engine.network(source, { move: { cable:'C17', from:'d2:eth8', to:'d3:eth8' }, failure:'device:d2' })
  assert.match(files['current-schedule.csv'], /C17,cat6a,r2,37,d2,eth8,r3,28,d4,eth1/)
  assert.match(files['proposed-schedule.csv'], /C17,cat6a,r2,33,d3,eth8,r3,28,d4,eth1/)
  assert.deepEqual(JSON.parse(files['proposed.network.yaml']), JSON.parse(rackSource(rewire(), inventory(rewire()), 'd1')))
  const altered = structuredClone(input)
  delete altered.devices[1].position
  assert.throws(() => rackSource(altered, inventory(altered), 'd1'), /d2 position/)
  altered.devices[1].position = altered.devices[2].position
  await assert.rejects(engine.network(rackSource(altered, inventory(altered), 'd1')), /overlap/)
  altered.cables[0].a_terminations = []
  assert.throws(() => rackSource(altered, inventory(altered), 'd1'), /warnings/)
})

test('Node: bundle audience views and check a manifest with an absent part', async (t) => {
  const { createNativeEngine } = await import('../sdk/node.js')
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  t.after(() => engine.dispose())
  const read = name => readFileSync(new URL('../../docs/assets/checkout-views/' + name, import.meta.url), 'utf8')
  const doc = engine.open(JSON.stringify({ version:1, format:'yaml', layout_state:{version:1}, source:read('payments.yaml') }))
  const files = await engine.views(doc, read('views.yaml'))
  assert.equal(Object.keys(JSON.parse(files['manifest.json']).audiences).length,5)
  const resource = 'k8s/Service/shop/cart'
  const kubernetes = 'apiVersion: v1\nkind: Service\nmetadata: {name: cart, namespace: shop}'
  for (const part of ['cart','missing']) {
    const r = await engine.drift(doc, 'version: 1\nbind:\n  ' + resource + ': ' + part, { kubernetes })
    assert.equal(r.status,part === 'cart' ? 'pass' : 'drift')
  }
})
