import { exportReplay } from './export.js'
import example from './example/order.excalidraw'
import demo from './example/replay.json'
window.exportReplay = exportReplay
const $ = (s) => document.querySelector(s)
let urls = [],
  revision = 0,
  board,
  config
const note = (message) => ($('#notes').textContent = message)
const select = (idx) => {
  $('img').src = urls[idx]
  $('#full').href = urls[idx]
  $('#still').setAttribute('aria-pressed', String(!idx))
  $('#animated').setAttribute('aria-pressed', String(!!idx))
}
$('#still').onclick = () => select(0)
$('#animated').onclick = () => select(1)
async function render(reader) {
  const current = ++revision
  $('img').hidden = $('footer').hidden = $('#toggle').hidden = true
  for (const u of urls) URL.revokeObjectURL(u)
  urls = []
  note('Exporting locally…')
  try {
    const input = await reader()
    if (revision !== current) return
    board = input.board
    config = input.config
    if (!board) {
      note('Choose the matching drawing.')
      return
    }
    const { still, animated, report } = await exportReplay(board, config || { version: 1, flows: [] })
    if (current !== revision) return
    urls = [still, animated, JSON.stringify(report, null, 2)].map((value, i) =>
      URL.createObjectURL(new Blob([value], { type: i === 2 ? 'application/json' : 'image/svg+xml' })),
    )
    document.querySelectorAll('a[download]').forEach((a, i) => (a.href = urls[i]))
    const count = report.events.filter((e) => e.status === 'ready').length
    select(count ? 1 : 0)
    $('img').hidden = $('footer').hidden = $('#toggle').hidden = false
    note(
      config
        ? report.events
            .filter((e) => e.reason)
            .map((e) => e.id + ' · ' + e.reason)
            .join('\n')
        : 'Choose a replay JSON for these arrows or download the mapping report. ' +
            report.arrows.map((a) => a.id).join(', '),
    )
    $('#stats').textContent =
      count +
      ' of ' +
      report.arrows.length +
      ' arrows animated' +
      (count ? ' · ' + report.period / 1000 + ' s per loop' : '')
  } catch (err) {
    if (current === revision) note(err.message)
  }
}
for (const id of ['board', 'config'])
  $('#' + id).onchange = (event) => {
    const file = event.target.files[0]
    event.target.value = ''
    if (!file) return
    render(async () => {
      if (file.size > 16 * 1024 ** 2) throw Error('Choose a file under 16 MiB.')
      let value
      try {
        value = JSON.parse(await file.text())
      } catch {
        throw Error('Invalid JSON. Choose another file.')
      }
      return id === 'board' ? { board: value } : { board, config: value }
    })
  }
$('#sample').onclick = () => render(() => ({ board: example, config: demo }))
