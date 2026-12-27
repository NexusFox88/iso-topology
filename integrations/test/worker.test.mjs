import assert from 'node:assert/strict'
import test from 'node:test'
import { createEmbeddedEngine } from '../sdk/worker.js'

function desktop(t, onStage) {
  const workers = []
  const api = createEmbeddedEngine({
    lite: new Uint8Array([1]),
    onStage,
    spawn() {
      const worker = {
        messages: [],
        stopped: false,
        postMessage(msg) {
          this.messages.push(msg)
        },
        terminate() {
          this.stopped = true
        },
        send(data) {
          this.onmessage({ data })
        },
      }
      workers.push(worker)
      return worker
    },
  })
  t.after(() => api.dispose())
  return { api, workers }
}

function answer(worker, id) {
  worker.send({ id, reply: { protocol: 1, capabilities: { maxNodes: 40 } } })
}

test('cancelling the only request during startup releases the worker and ignores late replies', async (t) => {
  const { api, workers } = desktop(t)
  const cancel = new AbortController()
  const first = api.capabilities({ signal: cancel.signal })
  cancel.abort()
  await assert.rejects(first, { code: 'cancelled' })
  assert.ok(workers[0].stopped)
  const next = api.capabilities()
  workers[0].send({ ready: true })
  workers[0].send({ fatal: 'old renderer' })
  assert.equal(workers[1].messages.length, 1)
  workers[1].send({ ready: true })
  answer(workers[1], workers[1].messages[1].id)
  assert.equal((await next).maxNodes, 40)
})

test('startup cancellation neither interrupts a second caller nor sends cancelled work', async (t) => {
  const { api, workers } = desktop(t)
  const cancel = new AbortController()
  const first = api.capabilities({ signal: cancel.signal })
  const next = api.capabilities()
  cancel.abort()
  await assert.rejects(first, { code: 'cancelled' })
  assert.equal(workers.length, 1)
  assert.equal(workers[0].stopped, false)
  workers[0].send({ ready: true })
  assert.equal(workers[0].messages.length, 2)
  answer(workers[0], workers[0].messages[1].id)
  assert.equal((await next).maxNodes, 40)
})

test('a host can close at the first loading notification without starting a download', async (t) => {
  const { api, workers } = desktop(t, () => api.dispose())
  await assert.rejects(api.capabilities(), { code: 'cancelled' })
  assert.ok(workers.every((w) => w.stopped && !w.messages.length))
})

test('an unsupported layout does not break other diagrams in a lite-only host', async (t) => {
  const { api, workers } = desktop(t)
  const original = api.open('nodes: {}', { format: 'yaml' })
  const advanced = assert.rejects(api.render(original), { code: 'unsupported' })
  const concurrent = api.capabilities().then(
    (caps) => caps.maxNodes,
    (e) => e.code,
  )
  const [worker] = workers
  worker.send({ ready: true })
  worker.send({ id: worker.messages[1].id, reply: { needsFullEngine: true } })
  answer(worker, worker.messages[2].id)
  await advanced
  assert.equal(await concurrent, 40)
  assert.equal(workers.length, 1)
  assert.equal(worker.stopped, false)
  const later = api.capabilities()
  answer(worker, worker.messages[3].id)
  assert.equal((await later).maxNodes, 40)
})

test('a same-turn replacement reuses the in-flight download', async (t) => {
  const { api, workers } = desktop(t)
  const cancel = new AbortController()
  const first = api.capabilities({ signal: cancel.signal })
  cancel.abort()
  const next = api.capabilities()
  await assert.rejects(first, { code: 'cancelled' })
  assert.equal(workers.length, 1)
  assert.equal(workers[0].stopped, false)
  workers[0].send({ ready: true })
  assert.equal(workers[0].messages.length, 2)
  answer(workers[0], workers[0].messages[1].id)
  assert.equal((await next).maxNodes, 40)
})
