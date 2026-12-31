// The file is self-contained. Rendering uses only the safe sharing projection.
function playback(data, sheets) {
  const $ = (id) => document.getElementById(id)
  const records = data.links.flatMap((link, index) => link.events.map((e) => ({ ...e, link, index })))
  records.sort((a, b) => (a.startMs ?? Infinity) - (b.startMs ?? Infinity) || a.ref.localeCompare(b.ref))
  let view = 'top',
    chosen = records.find((r) => r.status !== 'ok') || records[0],
    timer
  const time = (t) => (t === null ? 'unknown' : Number(t.toPrecision(5)) + ' ms')
  const button = (text, action) => {
    const b = document.createElement('button')
    b.textContent = text
    b.onclick = action
    return b
  }
  function stop() {
    clearTimeout(timer)
    timer = undefined
    $('play').textContent = 'Replay'
  }
  function select(record) {
    chosen = record
    const { link, index, ref, startMs, durationMs, selfMs, status, caller, via, hintRef } = record
    const sheet = sheets[Math.floor(index / 4)]
    $('sheet').textContent = sheet.name.replace('sheet-', 'Sheet ') + ' / ' + sheets.length
    const xml = new DOMParser().parseFromString(sheet[view], 'image/svg+xml')
    const svg = xml.documentElement
    for (const element of svg.querySelectorAll('[data-part-id]'))
      if (!element.dataset.partId.startsWith(link.id)) element.setAttribute('opacity', '.68')
    $('chart').replaceChildren(svg)
    $('relationship').textContent = link.from + ' → ' + link.to
    $('observed').textContent = link.evidence + ' · ' + (status === 'ok' ? 'no recorded error' : status)
    $('reason').textContent = via
      ? 'Caller evidence only. Target inferred from ' + via + ' at ' + hintRef + '. Receipt is unknown.'
      : link.evidence === 'same-service'
        ? 'A call or instance boundary within one service.'
        : 'A parent and child were recorded in different services.'
    $('timing').textContent =
      'Start ' + time(startMs) + ' · Duration ' + time(durationMs) + ' · Self ' + time(selfMs)
    $('source').textContent = via ? 'Caller ' + ref : 'Parent ' + caller + ' → child ' + ref
    for (const [row, item] of buttons) row.setAttribute('aria-pressed', String(item === record))
    const active = $('timeline').querySelector('[aria-pressed=true]')
    if (active) {
      const bounds = $('timeline').getBoundingClientRect(),
        rc = active.getBoundingClientRect()
      if (rc.y < bounds.y || rc.bottom > bounds.bottom) $('timeline').scrollTop += rc.top - bounds.top
    }
  }
  // Keep every sheet in print, regardless of which hop is selected on screen.
  window.addEventListener('beforeprint', () => {
    const print = $('print-sheets')
    print.replaceChildren()
    for (const sheet of sheets) {
      const figure = document.createElement('figure')
      const caption = document.createElement('figcaption')
      caption.textContent = sheet.name.replace('sheet-', 'Sheet ')
      const svg = new DOMParser().parseFromString(sheet[view], 'image/svg+xml').documentElement
      figure.append(caption, svg)
      print.append(figure)
    }
  })
  window.addEventListener('afterprint', () => $('print-sheets').replaceChildren())
  const buttons = new Map()
  function list() {
    stop()
    $('timeline').replaceChildren()
    buttons.clear()
    for (const record of records) {
      if ($('errors').checked && record.status === 'ok') continue
      const { link, startMs, status } = record
      const row = button(link.from + ' → ' + link.to, () => {
        stop()
        select(record)
      })
      const caption = document.createElement('small')
      caption.textContent =
        time(startMs) + ' · ' + link.evidence + (status === 'ok' ? '' : ' · ' + status)
      row.append(caption)
      $('timeline').append(row)
      buttons.set(row, record)
    }
    const items = [...buttons.values()]
    if (items.length) select(items.includes(chosen) ? chosen : items[0])
  }
  if (records.length) {
    list()
    $('zoom').onclick = () => {
      $('zoom').textContent = $('chart').classList.toggle('large') ? 'Fit width' : 'Enlarge'
    }
    $('errors').disabled = records.every((e) => e.status === 'ok')
    $('errors').onchange = list
    $('play').onclick = () => {
      if (timer) {
        stop()
        return
      }
      const items = [...buttons.values()].filter((r) => r.startMs !== null)
      let i = 0
      function tick() {
        if (i === items.length) {
          stop()
          return
        }
        $('play').textContent = 'Pause'
        select(items[i++])
        timer = setTimeout(tick, 1250)
      }
      tick()
    }
    $('play').disabled = !records.some((r) => r.startMs !== null)
    for (const p of ['top', 'iso'])
      $(p).onclick = () => {
        view = p
        for (const id of ['top', 'iso']) $(id).setAttribute('aria-pressed', String(id === view))
        select(chosen)
      }
  }
}
function esc(s) {
  return String(s).replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;')
}
const payload = (v) => JSON.stringify(v).replaceAll('<', '\\u003c')
export function page(data, sheets) {
  const { links, spanCount, mode, missingParents, issues } = data
  const events = links.flatMap((l) => l.events)
  const pairs = new Set(links.map((l) => JSON.stringify([l.from, l.to]))).size
  const flags = events.filter((r) => r.status !== 'ok').length
  const counts =
    spanCount +
    ' spans · ' +
    pairs +
    ' directed pairs · ' +
    events.length +
    ' hops · ' +
    flags +
    (flags === 1 ? ' flagged hop' : ' flagged hops')
  const rows = links
    .map((l) =>
      l.events
        .map(
          (e) => `<tr><td>${esc(l.from)} → ${esc(l.to)}</td><td>${e.status === 'ok' ? '—' : e.status}</td>
 <td>${e.startMs ?? 'unknown'}</td><td>${e.durationMs}</td><td>${l.evidence}</td><td>${e.via ? esc(e.via) + ' · ' + e.hintRef : e.caller + ' → ' + e.ref}</td></tr>`,
        )
        .join(''),
    )
    .join('')
  return `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
 <meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'">
 <title>Trace review · iso-topology</title>
 <style>
 *{box-sizing:border-box}body{margin:0;font:15px/1.52 system-ui,sans-serif;background:#f5f6f8;color:#183044}
 main{margin:auto;max-width:1300px;padding:26px}h1,h2,p{margin:0 0 8px}h1{font-size:27px}h2{font-size:19px}small{display:block;font-size:13px;opacity:.8}
 section,aside{min-width:0}header,nav{display:flex;gap:10px;align-items:center;flex-wrap:wrap;justify-content:space-between}
 article{display:grid;grid-template-columns:1fr minmax(290px,30%);gap:24px;margin:20px 0}
 button{font:inherit;color:inherit;cursor:pointer;padding:7px 13px;border:1px solid #92a3ac77;background:transparent;border-radius:4px}
 button[aria-pressed=true]{background:#11465b;color:white}button:disabled{opacity:.6;cursor:default}
 button:focus-visible{outline:3px solid #4e9ace}#chart{margin:12px 0;display:grid;place-items:center;min-height:200px;background:#fbfcfd}
 svg{width:100%;height:auto;max-height:61vh}#timeline{overflow:auto;max-height:61vh;margin-top:12px}#timeline button{text-align:left;width:100%;margin-bottom:5px}
 #source{font-family:ui-monospace,monospace}summary{cursor:pointer;font-weight:600}table{border-collapse:collapse;width:100%;margin:10px 0}
 td,th{border-bottom:1px solid #9996;padding:8px;text-align:left}details{overflow:auto;margin-top:20px}
 @media(prefers-color-scheme:dark){body{background:#141a20;color:#e7eff8}button[aria-pressed=true]{background:#b0eadc;color:#112335}}
 #chart{overflow:auto}#chart.large{display:block}#chart.large svg{min-width:780px;max-height:none}@media(max-width:760px){main{padding:14px}article{display:block}aside{margin-top:20px}#timeline{max-height:38vh}button{font-size:14px}}
 #print-sheets{display:none}
 @media print{#print-sheets{display:block}#print-sheets figure{break-inside:avoid;margin:0 auto 20px}#print-sheets svg{max-height:42vh}body{background:white;color:#142A3D;font-size:11px}aside,nav,#play,summary,article{display:none}details{overflow:visible}table{display:table}tr{break-inside:avoid}}
 </style></head><body><main>
 <header><h1>Trace review</h1><span>iso-topology · ${mode === 'jaeger' ? 'Jaeger service hops' : 'Cross-service observations'}</span></header>
 <p>${counts}</p>
 ${
   links.length
     ? `<article><section>
 <nav><span id="sheet"></span><button id="zoom">Enlarge</button><div><button id="top" aria-pressed="true">Flat</button> <button id="iso" aria-pressed="false">Isometric</button></div></nav>
 <div id="chart" aria-label="Directed service relationships"></div>
 <h2 id="relationship"></h2><div aria-live="polite" id="observed"></div><p id="reason"></p>
 <p id="timing"></p><small id="source"></small></section>
 <aside><header><h2>Chronology</h2><button id="play">Replay</button></header>
 <label><input type="checkbox" id="errors"> Errors and timeouts only</label>
 <div id="timeline"></div><small>Ordered by start time. Replay advances one record at a time and skips unknown times.</small></aside>
 </article>`
     : '<p>No service relationships were found in this mode.</p>'
 }
 <div id="print-sheets"></div>
 <p>${missingParents} of ${spanCount} spans have a missing parent. Root spans ${data.starts.length}.</p>
 ${issues.map((i) => '<small>' + esc(i.ref) + ' · ' + esc(i.reason) + '</small>').join('')}
 <details open><summary>Evidence by relationship</summary>
 <p>Each row describes a hop. Repeated names refer to the same service. Dashed arrows show inference. Times are relative to the first timed hop. A dash in the error column means no error was recorded.</p>
 <p>${data.trace ? 'Trace ' + data.trace + '. ' : ''}To locate r0.s1.p2, open ${data.entry == null ? '' : 'data[' + data.entry + '].'}resourceSpans[0], scopeSpans[1], spans[2] inside the selected OTLP object. For Jaeger downloads use the selected data entry. For v3 responses open result first. Indices start at zero.</p>
 <table><thead><tr><th>From → to</th><th>Error</th><th>Start (ms)</th><th>Duration (ms)</th><th>Basis</th><th>Source</th></tr></thead><tbody>${rows}</tbody></table>
 <p>Roots</p>${data.starts.map((e) => '<small>' + esc(e.to) + ' · ' + e.ref + ' · ' + (e.status === 'ok' ? 'no recorded error' : e.status) + '</small>').join('')}
 </details></main><script>(${playback.toString()})(${payload(data)},${payload(sheets)})</script></body></html>`
}
