import { createHash } from 'node:crypto'
import { esc } from '../plates/html.mjs'
function start(data) {
  const get = (k) => document.getElementById(k)
  let pos = 0,
    timer,
    rows = data.events
  function stop() {
    clearTimeout(timer)
    timer = null
    get('play').textContent = 'Play'
  }
  function select(i) {
    pos = i
    const e = rows[i]
    get('scrub').value = i
    get('count').textContent = `${i + 1} / ${rows.length}`
    get('caption').textContent =
      (e.at === null ? 'Unknown interval' : new Date(e.at).toISOString()) + ' · ' + e.ref
    get('from').hidden = get('link').hidden = !e.from
    get('from').textContent = e.from || ''
    get('link').textContent = e.kind + ' →'
    get('to').textContent = e.to
    get('scene').dataset.status = e.status
    get('detail').textContent = [
      e.caller,
      e.status,
      e.problem,
      e.intended && 'Destination: ' + e.intended,
      e.observation && 'Point: ' + e.observation,
    ]
      .filter(Boolean)
      .join(' · ')
    get('scene').classList.remove('move')
    void get('scene').offsetWidth
    if (e.from) get('scene').classList.add('move')
    for (const btn of document.querySelectorAll('[data-key]'))
      btn.setAttribute('aria-pressed', btn.dataset.key === e.key)
    const active = get('list').querySelector('[aria-pressed=true]')
    if (active) get('list').scrollTop = active.offsetTop - Math.floor(get('list').clientHeight / 3)
  }
  function filter() {
    stop()
    const lo = +get('begin').value,
      hi = +get('end').value
    rows = data.events.slice(lo, hi + 1)
    get('list').replaceChildren()
    get('play').disabled = get('scrub').disabled = !rows.length
    get('scrub').max = Math.max(0, rows.length - 1)
    get('stage').hidden = !rows.length
    get('count').textContent = 'No records'
    rows.forEach((e, i) => {
      const b = document.createElement('button')
      b.dataset.key = e.key
      b.textContent = `${lo + i + 1}   ${e.to} · ${e.status}`
      b.onclick = () => {
        stop()
        select(i)
      }
      get('list').append(b)
    })
    if (rows.length) select(0)
  }
  get('begin').onchange = get('end').onchange = filter
  get('scrub').oninput = () => {
    stop()
    select(+get('scrub').value)
  }
  get('play').onclick = () => {
    if (timer) return stop()
    let i = pos === rows.length - 1 ? 0 : pos
    function tick() {
      if (i === rows.length) return stop()
      get('play').textContent = 'Pause'
      select(i++)
      timer = setTimeout(tick, 1250)
    }
    tick()
  }
  filter()
}
export function replay(report, data) {
  const id = new Map(data.events.map((e, i) => [e.key, i + 1]))
  const items = data.events.map(
    (e, i) =>
      `<li><b>${i + 1}</b> ${esc(e.to)}${e.parent ? ' · inside #' + id.get(e.parent) : ''}${e.source && e.kind === 'calls' ? ' · called by #' + id.get(e.source) : ''}${e.sources?.length ? ' · from ' + e.sources.map((s) => '#' + id.get(s)).join(', ') : ''}<small>${esc(e.ref)}</small></li>`,
  )
  const options = (last) =>
    data.events
      .map(
        (e, i) =>
          `<option value="${i}" ${last && i === data.events.length - 1 ? 'selected' : ''}>${i + 1} ${e.at === null ? 'Unknown' : new Date(e.at).toISOString()}</option>`,
      )
      .join('')
  const scene = `<section><h2>Recorded order</h2>
 <div class="controls"><label>From <select id="begin">${options(false)}</select></label><label>To <select id="end">${options(true)}</select></label></div>
 <article><div><div class="controls"><button id="play">Play</button><input aria-label="Seek record" type="range" min="0" value="0" id="scrub"><output id="count"></output></div>
 <div id="stage"><div id="scene"><strong id="from"></strong><span id="link"></span><strong id="to"></strong></div><p id="detail"></p><small id="caption"></small></div>
 <div id="list" aria-label="Events"></div></div>
 <div><b>Instance index</b><ol id="tree">${items.join('')}</ol>
 ${data.inactive?.length ? `<p>Not observed · ${esc(data.inactive.join(', '))}</p>` : ''}
 ${data.definitions ? `<details><summary>Static definition</summary>${esc(data.definitions.join(' · '))}${data.links.map((edge) => `<div>${esc(edge.join(' → '))}</div>`).join('')}</details>` : ''}</div></article></section>`
  const css = `button,select{color:inherit;font:inherit;background:var(--bg);border:1px solid var(--line);padding:7px 11px;cursor:pointer;max-width:100%}
 .controls{display:flex;flex-wrap:wrap;gap:12px;margin:14px 0;align-items:center;font-size:14px}
 .controls label{max-width:100%}#scrub{accent-color:var(--accent);min-width:64px;flex:1}
 #list,#tree{max-height:18rem;overflow:auto;position:relative;margin:12px 0}
 #list button{display:block;text-align:left;width:100%;border-width:0 0 1px;font-size:14px;min-height:42px}
 #list button[aria-pressed=true]{background:var(--ink);color:var(--bg)}
 #scene{display:flex;align-items:center;justify-content:center;padding:25px 8px;min-height:144px;background:#0c2038;color:#eff6ff;text-align:center;font-size:clamp(13px,1.3vw,17px);gap:12px}
 #scene strong{flex:1}#link{flex:0 0 25%;font:13px/2 monospace;position:relative;border-bottom:2px solid;color:#73e5d0}
 #scene:is([data-status=dropped],[data-status=failed]) #link{color:#ffa384}
 @media(prefers-reduced-motion:no-preference){
 .move #link:after{content:'';position:absolute;bottom:-5px;left:100%;height:8px;width:8px;background:currentColor;animation:travel .76s linear}
 @keyframes travel{from{left:0}to{left:100%}}}
 @media print{#list,.controls,#stage{display:none}#tree{max-height:none;overflow:visible}}`
  const script = `(${start.toString()})(${JSON.stringify(data).replaceAll('<', '\\u003c')})`
  const hash = createHash('sha256').update(script).digest('base64')
  return report
    .replace('base-uri', `script-src 'sha256-${hash}'; base-uri`)
    .replace('</style>', css + '</style>')
    .replace('</header>', () => '</header>' + scene)
    .replace('</html>', () => '<script>' + script + '</script></html>')
}
