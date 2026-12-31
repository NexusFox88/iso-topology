import { chromium } from 'playwright-core'
import { mkdir, readFile, stat, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
async function json(file) {
  if ((await stat(file)).size > 16 * 1024 ** 2) throw Error('Choose an input smaller than 16 MiB.')
  return JSON.parse(await readFile(file, 'utf8'))
}
async function main() {
  const [drawing, flow, output] = process.argv.slice(2)
  if (!drawing || !flow || !output)
    throw Error('Run node cli.mjs drawing.excalidraw replay.json new-directory')
  const args = [await json(drawing), await json(flow)]
  const browser = await chromium.launch(
    process.env.CHROME_PATH ? { executablePath: process.env.CHROME_PATH } : { channel: 'chrome' },
  )
  try {
    const page = await browser.newPage()
    await page.route(/^https?:/, (r) => r.abort())
    await page.goto(new URL('./preview.html', import.meta.url).href)
    const { still, animated, report } = await page.evaluate((args) => window.exportReplay(...args), args)
    await mkdir(output)
    for (const [file, text] of [
      ['drawing.svg', still],
      ['replay.svg', animated],
      ['report.json', JSON.stringify(report, null, 2) + '\n'],
    ]) {
      await writeFile(join(output, file), text, { flag: 'wx' })
    }
    const rejected = report.events.filter((e) => e.status === 'static')
    if (rejected.length) {
      process.exitCode = 2
      console.error(JSON.stringify(rejected))
    }
    console.log('Exported ' + report.arrows.length + ' arrows to ' + output)
  } finally {
    await browser.close()
  }
}
main().catch((e) => {
  console.error(e.message)
  process.exitCode = 1
})
