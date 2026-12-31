import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'
import { chromium } from 'playwright-core'
import { schedule } from './flow.js'

const board = JSON.parse(await readFile(new URL('./example/order.excalidraw', import.meta.url)))
const config = JSON.parse(await readFile(new URL('./example/replay.json', import.meta.url)))
test('no guessed start times for missing arrows, bad dependencies or cyclic triggers', () => {
  const bad = schedule(config, new Map())
  assert.ok(bad.events.every((f) => f.status === 'static'))
  assert.throws(
    () =>
      schedule(
        {
          version: 1,
          flows: [
            { id: 'a', after: 'b' },
            { id: 'b', after: 'a' },
          ],
        },
        new Map(),
      ),
    /Circular/,
  )
  assert.throws(
    () => schedule({ version: 1, flows: [{ id: 'a', color: 'url(https://invalid)' }] }, new Map()),
    /Invalid/,
  )
})

test('offline export, stable IDs, provenance, arrival timing and static fallback', async (t) => {
  const browser = await chromium.launch(
    process.env.CHROME_PATH ? { executablePath: process.env.CHROME_PATH } : { channel: 'chrome' },
  )
  t.after(() => browser.close())
  const context = await browser.newContext({ viewport: { width: 936, height: 417 } })
  const page = await context.newPage()
  const external = []
  page.on('request', (request) => {
    if (/^https?:/.test(request.url())) external.push(request.url())
  })
  await page.context().setOffline(true)
  await page.goto(new URL('./preview.html', import.meta.url).href)
  const run = (b, c) => page.evaluate(([b, c]) => window.exportReplay(b, c), [b, c])
  const first = await run(board, config)
  const { still, animated, report } = first
  assert.deepEqual(first, await run(board, config))
  assert.ok(report.arrows.every((a) => a.status === 'matched' && a.maxAnchorErrorPx <= 1))
  assert.equal(report.arrows.find((a) => a.id === 'journal').strokes, 6)
  assert.deepEqual(
    report.events.map((e) => e.startMs),
    [0, 1150, 1150],
  )
  assert.doesNotMatch(still, /animate|isotopo.invalid|href=/)
  assert.doesNotMatch(animated, /script|isotopo.invalid|href=/)
  assert.equal(still, (await run(board, { version: 1, flows: [] })).animated)
  const broken = structuredClone(board)
  const submit = broken.elements.find((e) => e.id === 'submit')
  submit.opacity = 0
  assert.ok((await run(broken, config)).report.events.every((e) => e.status === 'static'))
  submit.opacity = 100
  submit.startBinding = null
  submit.endBinding = null
  submit.startArrowhead = 'arrow'
  broken.elements
    .filter((e) => e.type === 'text')
    .forEach((e) => {
      e.text = e.originalText = 'Same label'
    })
  const both = await run(broken, { version: 1, flows: [{ id: 'submit', direction: 'both' }] })
  assert.equal((both.animated.match(/data-flow=/g) || []).length, 2)
  assert.doesNotMatch(both.animated, /data-arrival=/)
  assert.equal(both.report.arrows.find((a) => a.id === 'submit').target, null)
  broken.elements.push(submit)
  await assert.rejects(run(broken, config), /duplicate/)
  await page.locator('#sample').click()
  await page.locator('img').evaluate((e) => e.decode())
  for (const width of [320, 576, 1600]) {
    await page.setViewportSize({ width, height: 790 })
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth))
  }
  const tab = await page.context().newPage()
  const url = await page.locator('#full').getAttribute('href')
  await tab.goto(url)
  // Independent anchors from the original scene at 1 CSS px per board unit.
  // Crop origin is (40,45) and the export has 32px padding.
  const gaps = await tab.evaluate(
    (elements) =>
      elements
        .filter((e) => e.type === 'arrow')
        .flatMap((e) => {
          const wrapper = document.querySelector('[data-flow="' + e.id + '"]')
          const path = document.createElementNS('http://www.w3.org/2000/svg', 'path')
          path.setAttribute('d', wrapper.querySelector('animateMotion').getAttribute('path'))
          return [0, path.getTotalLength()].map((distance, i) => {
            const point = path.getPointAtLength(distance).matrixTransform(wrapper.getCTM())
            const [dx, dy] = e.points.at(i ? -1 : 0)
            return Math.hypot(point.x - (e.x + dx - 8), point.y - (e.y + dy - 13))
          })
        }),
    board.elements,
  )
  assert.equal(gaps.length, 6)
  assert.ok(Math.max(...gaps) <= 1)
  const frame = (ms) =>
    tab.evaluate((ms) => {
      const root = document.documentElement
      root.pauseAnimations()
      root.setCurrentTime(ms / 1000)
      return [...root.querySelectorAll('[data-flow],[data-arrival]')]
        .filter((e) => Number(getComputedStyle(e).opacity) > 0.05)
        .map((e) => e.dataset.flow || e.dataset.arrival)
    }, ms)
  assert.deepEqual(await frame(500), ['submit'])
  assert.deepEqual(await frame(1270), ['commit', 'journal', 'notify'])
  assert.deepEqual(await frame(1750), ['journal', 'notify'])
  assert.deepEqual(await frame(2460), ['journal', 'receipt'])
  assert.deepEqual(await frame(3400), [])
  await tab.emulateMedia({ reducedMotion: 'reduce' })
  assert.equal(
    await tab.locator('[data-isotopo-replay]').evaluate((e) => getComputedStyle(e).display),
    'none',
  )
  assert.deepEqual(external, [])
})
