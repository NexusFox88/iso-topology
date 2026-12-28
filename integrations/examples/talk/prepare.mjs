import { readFile, writeFile, mkdir, copyFile } from 'node:fs/promises'
import { join } from 'node:path'
import { Marp } from '@marp-team/marp-core'

const dir = process.argv[2]
if (!dir) throw Error('Pass the directory created by media.py --video.')
const json = async (name) => JSON.parse(await readFile(join(dir, name), 'utf8'))
const { timeline } = await json('manifest.json')
const { movie } = await json('media.json')
if (
  !movie ||
  timeline.id !== 'revision' ||
  timeline.events.length !== 3 ||
  timeline.events[1].caption !== 'Disconnect Access A → Build 02' ||
  timeline.events[2].caption !== 'Connect Access B → Build 02' ||
  movie.duration_ms !== timeline.duration_ms
)
  throw Error('Expected the C17 revision movie.')
const frames = [0, Math.floor(movie.frames / 2), movie.frames - 1]
// The media exporter saves the first, middle and last frames only.
const midTime = (1000 * frames[1]) / movie.fps
if (!(timeline.events[1].start_ms <= midTime && midTime < timeline.events[2].start_ms))
  throw Error('The middle frame must show the disconnected cable.')
await mkdir('public', { recursive: true })
const sections = []
for (const [i, label] of [
  'Trace C17 to Access A',
  'Unplug A08. Build 02 loses its link.',
  'Plug C17 into B08',
].entries()) {
  const png = join(dir, 'frame-' + frames[i] + '.png')
  await copyFile(png, 'public/' + ['before', 'open', 'after'][i] + '.png')
  sections.push(
    '# ' +
      label +
      '\n\n![' +
      timeline.events[i].caption +
      '](data:image/png;base64,' +
      (await readFile(png)).toString('base64') +
      ')',
  )
}
await copyFile(join(dir, 'review.mp4'), 'public/review.mp4')
const marp = new Marp({ inlineSVG: false })
const { html, css } = marp.render(sections.join('\n\n---\n\n'))
const movieURL = 'data:video/mp4;base64,' + (await readFile('public/review.mp4')).toString('base64')
await writeFile(
  'marp.html',
  `<!doctype html><html lang="en"><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>C17 · Change window</title><style>${css}
body {background:#1a2632;margin:0}
section {background:#f4f5f2!important;color:#192938!important;padding:2% 3%!important;margin:auto;box-sizing:border-box}
section h1{font:600 38px/1.2 system-ui!important;color:inherit!important;letter-spacing:-.035em;margin:0!important}
section p{margin:0!important;text-align:center}
section img{width:100%;height:595px;object-fit:contain}
details{max-width:1000px;margin:1rem auto;font:18px system-ui;color:white}
summary{padding:.8em;cursor:pointer}
video{width:100%}
@media screen{section{width:min(100vw,1280px)!important;height:auto!important;aspect-ratio:16/9;margin-bottom:1rem}section img{height:min(46vw,595px)} section h1{font-size:min(3vw,38px)!important}}
@page{size:1280px 720px;margin:0}
@media print{details{display:none}section{break-after:page}section:last-of-type{break-after:auto}}
</style><body>${html}
<details><summary>Replay C17 with captions</summary><video controls playsinline muted preload="none" src="${movieURL}"></video></details>
</body></html>`,
)
