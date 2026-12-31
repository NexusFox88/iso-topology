import { test } from 'node:test'
import assert from 'node:assert/strict'
import { observePower, routes } from './power.mjs'
const line = { id: 'battery', from: 'House', to: 'Battery' }
const read = (samples, now = 100) =>
  observePower(
    [line],
    [
      {
        fields: ['edge', 'time', 'power', 'unit'].map((name, i) => ({
          name,
          values: samples.map((r) => ['battery', ...r][i]),
        })),
      },
    ],
    now,
    { age: 10, deadband: 1 },
  )[0]
test('order, units, deadband, reverse, unknown, conflicts and selected time', () => {
  assert.equal(
    read([
      [100, 0.3, 'kW'],
      [95, -40, 'W'],
    ]).watts,
    300,
  )
  assert.equal(read([[100, -5, 'W']]).label, 'Battery → House')
  for (const value of [0, 0.5, -1]) assert.equal(read([[100, value, 'W']]).direction, 0)
  assert.equal(read([[90, 12, 'W']]).watts, null)
  assert.equal(read([[100, -30, 'Wh']]).watts, null)
  assert.equal(
    read([
      [100, -90, 'W'],
      [100, 90, 'W'],
      [100, -90, 'W'],
    ]).watts,
    null,
  )
  assert.equal(
    read(
      [
        [100, 0, 'W'],
        [101, 100, 'kW'],
      ],
      100,
    ).watts,
    0,
  )
  assert.throws(() => routes({ connections: [], svg: '' }, { battery: ['home', 'storage'] }))
})
