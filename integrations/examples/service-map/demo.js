import { renderTopology } from './sdk/website-projection.js'
import { bindPaths } from './sdk/website-paths.js'
import { resolveBrand, brandStyle } from './sdk/website-brand.js'
import { data } from './data.js'

const $ = (selector) => document.querySelector(selector)
const zh = document.documentElement.lang.startsWith('zh')
const t = (en, cn) => (zh ? cn : en)
const root = document.documentElement
const figure = $('#figure')
const directory = $('#directory')
const pick = $('#pick')
let mode = matchMedia('(max-width:540px)').matches ? 'map' : 'iso'
let colors = matchMedia('(prefers-color-scheme: light)').matches
  ? 'light'
  : 'dark'
const symbols = {
  api: 'M3 7l9-5 9 5-9 5zM3 12l9 5 9-5M3 17l9 5 9-5',
  logs: 'M4 5h16M4 12h10M4 19h14',
  metrics: 'M4 19v-7M10 19V4M16 19V9M22 19V6',
  traces: 'M3 5h10M7 12h14M7 19h8M4 9v10',
  errors: 'M12 3 2 20h20zM12 10v3m0 3v.2',
  alerts: 'M5 10a7 7 0 0 1 14 0v5l2 2H3l2-2zM10 21h4',
  uptime: 'M1 13h5l4-10 5 18 3-8h5',
  cli: 'M4 6l6 6-6 6m9 0h7',
  web: 'M2 4h20v16H2zM2 9h20',
  bot: 'M3 7h18v13H3zM12 7V3m-4 9v3m8-3v3',
}
function icons({ tokens }) {
  return Object.fromEntries(
    Object.entries(symbols).map(([id, d]) => {
      const ink = id === 'api' ? '#fff' : tokens.ink
      const svg =
        '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path stroke="' +
        ink +
        '" stroke-width="2" fill="none" stroke-linejoin="round" stroke-linecap="round" d="' +
        d +
        '"/></svg>'
      return [
        id,
        { project: true, data: 'data:image/svg+xml;base64,' + btoa(svg) },
      ]
    }),
  )
}
const paths = bindPaths(directory, { selected: 'logs', onChange: draw })
function draw() {
  const selected = paths.selected
  pick.value = selected ?? ''
  const brand = resolveBrand(data.brand, colors)
  for (const [key, value] of Object.entries(brandStyle(brand)))
    root.style.setProperty(key, value)
  for (const key of ['paper', 'ink', 'quiet', 'focus', 'face']) {
    root.style.setProperty('--' + key, brand.tokens[key])
  }
  root.dataset.colors = colors
  for (const el of document.querySelectorAll('[data-view]')) {
    el.setAttribute('aria-pressed', String(el.dataset.view === mode))
  }
  $('#zoom').hidden = mode === 'map'
  directory.hidden = mode !== 'map'
  figure.hidden = mode === 'map'
  const title = selected
    ? 'Clients → Query API → ' + pick.selectedOptions[0].textContent
    : t('All paths', '全部路径')
  if (!figure.hidden) {
    figure.innerHTML = renderTopology(data.graph, {
      mode,
      brand,
      selection: selected,
      icons: icons(brand),
      title,
    }).svg
  }
  $('output').textContent = title
  $('#note').textContent =
    mode === 'map'
      ? t(
          'Open a name or pin its path with the adjacent button.',
          '点名称看操作，点旁边的按钮固定路径。',
        )
      : selected
        ? t(
            'Storage is only specified for the group.',
            '源文件只定义了整组信号与存储的连接。',
          )
        : t('Select a signal to trace a request.', '选择信号，跟踪请求路径。')
}
for (const button of document.querySelectorAll('[data-view]')) {
  button.onclick = () => {
    mode = button.dataset.view
    draw()
  }
}
$('#zoom').onclick = () => {
  $('#zoom').textContent = figure.toggleAttribute('data-zoom')
    ? t('Fit diagram', '适应宽度')
    : t('Zoom in', '放大')
}
pick.onchange = () => {
  paths.select(pick.value || null)
  draw()
}
$('#palette').onclick = () => {
  colors = colors === 'light' ? 'dark' : 'light'
  draw()
}
draw()
for (const selector of ['#controls', '.views', '#palette'])
  $(selector).hidden = false
