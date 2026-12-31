import { test } from 'node:test'
import assert from 'node:assert/strict'
import { select } from './export.mjs'
import { json } from '../plates/io.mjs'
const original = await json(new URL('orders.json', import.meta.url))
test('scope is exact and restricted to the approved snapshot', () => {
  const input = structuredClone(original)
  const focus = 'orders/events/OrderCreated@1.0.0'
  const hidden = { catalog: 'orders', kind: 'service', resource: 'Hidden', version: '1', visible: false }
  input.nodes.push(hidden, { ...hidden, catalog: 'other', visible: true, resource: 'NotifyService' })
  for (const to of ['orders/services/Hidden@1', 'other/services/NotifyService@1'])
    input.edges.push({ from: focus, to })
  input.nodes[0].owner = 'Secret'
  const selected = select(input, focus, 1)
  assert.equal(selected.edges.length, 4)
  assert.doesNotMatch(JSON.stringify(selected), /other|Hidden|Secret|Warehouse/)
  assert.equal(select(input, focus.replace('@1', '@2'), 1).edges.length, 1)
  assert.equal(select(input, 'orders/services/PaymentService@2.0.0', 2).edges.length, 2)
  assert.throws(() => select(input, focus.replace('@1', '@3'), 2))
  assert.throws(() => select({ ...input, share: null }, focus, 1))
})
