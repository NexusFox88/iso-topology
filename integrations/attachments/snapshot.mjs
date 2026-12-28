import { createHash, randomBytes } from 'node:crypto'
import { mkdir, readFile, writeFile, rm } from 'node:fs/promises'
import { join } from 'node:path'
import { png } from '../export/png.mjs'

const digest = (bytes) => createHash('sha256').update(bytes).digest('hex')
const names = ['plan', 'isometric']

// Only fresh raster output goes into the upload directory. The owner keeps
// the source revision and a copy of the last two published images locally.
export async function snapshot(engine, source, output, { previous, raster = png } = {}) {
  const prior = previous && (await check(previous))
  const key = prior?.key ?? randomBytes(6).toString('hex')
  const project = engine.open(source)
  const images = {}
  const record = { version: 1, key, revision: digest(source), images: {} }
  for (const view of names) {
    const result = await engine.render(project, { projection: view === 'plan' ? 'top' : 'iso' })
    const bytes = raster(result.svg)
    const file = filename(key, view)
    images[file] = bytes
    record.images[view] = digest(bytes)
  }
  // Do not clean an existing destination if mkdir fails.
  await mkdir(output, { mode: 0o700 })
  try {
    await mkdir(join(output, 'upload'), { mode: 0o700 })
    const put = (file, content) =>
      writeFile(join(output, file), content, { flag: 'wx', mode: 0o600 })
    for (const [file, bytes] of Object.entries(images)) await put(join('upload', file), bytes)
    await put('receipt.json', JSON.stringify(record, null, 2) + '\n')
    await put('index.html', page(record))
  } catch (err) {
    await rm(output, { recursive: true, force: true })
    throw err
  }
  return record
}

function filename(key, view) {
  return 'diagram-' + key + '-' + view + '.png'
}

export async function check(dir, downloaded = join(dir, 'upload')) {
  const record = JSON.parse(await readFile(join(dir, 'receipt.json'), 'utf8'))
  if (
    record?.version !== 1 ||
    typeof record.key !== 'string' ||
    !/^[a-f0-9]{12}$/.test(record.key) ||
    !/^[a-f0-9]{64}$/.test(record.revision)
  )
    throw Error('Invalid attachment receipt.')
  for (const view of names) {
    const file = filename(record.key, view)
    const bytes = await readFile(join(downloaded, file))
    if (digest(bytes) !== record.images?.[view])
      throw Error(
        'The ' + view + ' attachment differs. Check the page version before replacing anything.',
      )
  }
  return record
}

function page({ key, revision }) {
  return `<!doctype html><html lang="en"><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src 'self'; style-src 'unsafe-inline'; base-uri 'none'">
<title>Check attachments · iso-topology</title>
<style>
*{box-sizing:border-box}body{margin:0 auto;padding:clamp(16px,4vw,60px);max-width:1500px;color:#18212e;background:#f5f6f8;font:16px/1.55 system-ui}
header,section{display:flex;align-items:baseline;gap:6px 22px;justify-content:space-between;flex-wrap:wrap}
header{border-bottom:1px solid #cdd3db;padding-bottom:16px}code{color:#495566;font-size:14px}
h1{margin:34px 0 4px;font-size:clamp(25px,3vw,38px);letter-spacing:-.04em;line-height:1.16}p{margin:12px 0 28px;max-width:68ch}
main{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(420px,100%),1fr));gap:24px}
figure{margin:0;min-width:0}a{color:#18489c;text-underline-offset:4px}img{display:block;width:100%;aspect-ratio:1.45;object-fit:contain;background:white;margin:12px 0}small{color:#495566;overflow-wrap:anywhere}
</style><header><b>iso-topology</b><code>Local review · ${revision.slice(0, 12)}</code></header>
<h1>Check both views before sharing</h1>
<p>Read the labels at full size. Only share the PNGs in <code>upload/</code> with approved readers. Keep this page and the receipt private.</p>
<main>${names
    .map((view, i) => {
      const file = filename(key, view)
      const title = i ? 'Isometric view' : 'Wiring plan'
      return `<figure><section><b>${title}</b><a href="upload/${file}">Full size ↗</a></section><img src="upload/${file}" alt="${title}"><small>${file}</small></figure>`
    })
    .join('')}</main></html>`
}
