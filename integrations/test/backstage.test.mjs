import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { createServer } from 'node:http'
import { once } from 'node:events'
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { topologyHandler } from '../backstage/handler.cjs'

const ref = 'component:default/office'
const uid = 'original'
const item = { ref, uid, revision: 'abc', plan: 'plan', iso: 'iso', changes: [], project: '{"source":"private"}' }

async function fixture(t) {
  const state = { reads: [], snapshot: item, allowed: true }
  const server = createServer(topologyHandler({
    httpAuth: {
      async credentials(req, options) {
        assert.deepEqual(options, { allow: ['user'] })
        if (!req.headers.authorization) throw Error('no credentials')
        return { viewer: req.headers.authorization }
      },
    },
    catalog: {
      async getEntityByRef(requested, { credentials }) {
        if (credentials.viewer !== 'owner' || !state.allowed) return
        if (requested === 'error') throw Error('private catalog')
        return { ref, metadata: { uid } }
      },
    },
    stringifyEntityRef: entity => entity.ref,
    async load(entity, credentials) {
      state.reads.push([entity.metadata.uid, credentials.viewer])
      if (state.fail) throw Error('private snapshot')
      return state.snapshot
    },
  }))
  server.listen(0, '127.0.0.1')
  await once(server, 'listening')
  t.after(() => server.close())
  state.get = async (route, user = 'owner', params = {}, method = 'GET') => {
    const query = new URLSearchParams({ uid, ref, revision: item.revision, ...params })
    const response = await fetch(`http://127.0.0.1:${server.address().port}/${route}?${query}`, {
      headers: user ? { Authorization: user } : {}, method,
    })
    assert.equal(response.headers.get('Cache-Control'), 'private, no-store')
    const body = await response.text()
    if (response.status !== 200) assert.equal(body, '')
    return [response.status, body]
  }
  return state
}

test('Catalog reloads the viewer and checks both entity name and UID before reading', async t => {
  const f = await fixture(t)
  const [status, views] = await f.get('views')
  assert.equal(status, 200)
  assert.deepEqual(JSON.parse(views), { ref, uid, revision: 'abc', plan: 'plan', iso: 'iso', changes: [] })
  assert.deepEqual(await f.get('project'), [200, item.project])
  for (const route of ['project', 'views']) {
    for (const user of ['', 'other']) assert.equal((await f.get(route, user))[0], 404)
    for (const params of [{ ref: 'error' }, { ref: 'component:default/b' }, { uid: 'recreated' }])
      assert.equal((await f.get(route, 'owner', params))[0], 404)
  }
  assert.equal((await f.get('project', 'owner', {}, 'POST'))[0], 404)
  assert.equal((await f.get('arbitrary'))[0], 404)
  f.allowed = false
  assert.equal((await f.get('project'))[0], 404)
  assert.deepEqual(f.reads, [[uid, 'owner'], [uid, 'owner']])
})

test('Catalog distinguishes a missing project from stale, mismatched or unreadable snapshots', async t => {
  const f = await fixture(t)
  assert.equal((await f.get('project', 'owner', { revision: 'old' }))[0], 409)
  f.snapshot = { ...item, uid: 'previous' }
  assert.equal((await f.get('views'))[0], 404)
  f.snapshot = { ...item, ref: 'component:default/b' }
  assert.equal((await f.get('project'))[0], 404)
  f.snapshot = undefined
  assert.equal((await f.get('views'))[0], 204)
  f.fail = true
  assert.equal((await f.get('project'))[0], 503)
})

test('Backstage snapshots use the two published projects and readable endpoint names', t => {
  const dir = mkdtempSync(join(tmpdir(), 'entity snapshots-'))
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  const build = fileURLToPath(new URL('../backstage/build.mjs', import.meta.url))
  const assets = fileURLToPath(new URL('../../docs/assets/', import.meta.url))
  for (const [id, folder, from, to, title] of [
    ['office', 'office-network', 'before', 'office-network', 'C17 · B08 · Access B → Build 02'],
    ['orders', 'aws-agent', 'orders', 'orders-queued', 'Orders → Amazon SQS'],
  ]) {
    const before = join(assets, folder, from + '.isotopo.json')
    const after = join(assets, folder, to + '.isotopo.json')
    const out = join(dir, id + '.json')
    execFileSync(process.execPath, [build, 'component:default/' + id, id, before, after, out])
    const snapshot = JSON.parse(readFileSync(out, 'utf8'))
    assert.equal(snapshot.project, readFileSync(after, 'utf8'))
    assert.ok(snapshot.changes.some(c => c.action === 'Added' && c.title === title && c.detail.includes('port-')))
    assert.notEqual(snapshot.plan, snapshot.iso)
    for (const image of [snapshot.plan, snapshot.iso])
      assert.match(Buffer.from(image, 'base64').toString(), /<svg /)
  }
})
