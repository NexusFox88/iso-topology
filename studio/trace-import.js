// Native Studio only. File contents and span identifiers stay in this tab.
import { traceChoices } from './input.js'
import { analyze } from './hops.js'
import { laneProject, linkKey, projectWithDigest } from './projection.js'
import { page } from './report.js'

const text = (en, zh) => (UILANG === 'zh' ? zh : en)
const menu = document.getElementById('file-menu')
const importer = document.createElement('button')
importer.id = 'trace-import'
menu.querySelector('p').after(importer)
const translate = () => {
  importer.textContent = text('Import Jaeger trace…', '导入 Jaeger 追踪…')
}
translate()
new MutationObserver(translate).observe(document.documentElement, {
  attributes: true,
  attributeFilter: ['lang'],
})

// Match the CLI's truncated SHA-256 labels. Hash each distinct value once.
async function evidence(result) {
  const keys = new Map()
  for (const n of result.nodes) {
    keys.set(n.service, '')
    if (n.parent) keys.set(linkKey(n), '')
    if (keys.size > 50000) throw Error('Choose a smaller trace.')
  }
  const encoder = new TextEncoder()
  const list = [...keys.keys()]
  for (let i = 0; i < list.length; i += 64) {
    await Promise.all(
      list.slice(i, i + 64).map(async (key) => {
        const bytes = await crypto.subtle.digest('SHA-256', encoder.encode(key))
        keys.set(
          key,
          Array.from(new Uint8Array(bytes, 0, 6), (b) => b.toString(16).padStart(2, '0')).join(''),
        )
      }),
    )
  }
  return projectWithDigest(result, {}, (key) => keys.get(key))
}

async function renderSheet(project, view, signal) {
  const body = DESIGN_MODE
    ? JSON.stringify({ source: project.source, previous: project.layout_state })
    : project.source
  const response = await studioRequest(
    '/api/render?format=' + (LANG === 'd2' ? 'json' : LANG) + '&projection=' + view,
    {
      method: 'POST',
      body,
      signal,
    },
  )
  const result = response.ok && (await response.json())
  if (!result.svg)
    throw Error(text('The local renderer could not preview this sheet.', '本地渲染器无法预览该图。'))
  return result.svg.slice(result.svg.indexOf('<svg'))
}

function editSheet(project, name) {
  if (
    fileDetached() ||
    syncing ||
    fileBinding.dirty ||
    fileBinding.conflict ||
    selectionSession?.pending() ||
    !designIsCurrent()
  )
    throw Error(
      text(
        'Finish saving or reopen the original file before editing a trace.',
        '请先完成保存或重新打开原文件。',
      ),
    )
  // Enter the same disconnected state as "Try edits on a copy" before
  // replacing any content. Neither the old binding nor its drafts are reused.
  copySession = { start: snapshot(), saved: null, name }
  for (const id of ['overwrite', 'try-copy', 'deliver-project', 'restore'])
    document.getElementById(id).hidden = true
  const note = menu.querySelector('p')
  note.removeAttribute('data-i18n')
  note.textContent = text(
    'Auto-save is off. Use Export → Project to keep your edits.',
    '自动保存已关闭。选择「导出 → 工程」保留修改。',
  )
  const summary = menu.querySelector('summary')
  summary.textContent = summary.title = name
  const button = document.getElementById('projectexport')
  button.hidden = false
  button.onclick = async () => {
    if (selectionSession && !(await selectionSession.flush())) return
    if (!designIsCurrent()) return
    const data = {
      version: 1,
      format: LANG,
      source: srcEl.value,
      layout_state: layoutState || project.layout_state,
    }
    downloadBlob(new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' }), name)
  }
  if (!DESIGN_MODE)
    window.addEventListener('beforeunload', (e) => {
      if (srcEl.value !== project.source) {
        e.preventDefault()
        e.returnValue = ''
      }
    })
  clearSelection()
  pinId = pinCi = null
  undoStack.length = redoStack.length = 0
  refreshHistoryControls()
  document.addEventListener('studio-rendered', fitView, { once: true })
  applyHistory(
    DESIGN_MODE ? { source: project.source, layout_state: project.layout_state } : project.source,
  )
  updateSavePolicy()
}

function openTrace(files) {
  if (document.querySelector('dialog[open]')) return
  menu.open = false
  const dialog = document.createElement('dialog')
  dialog.id = 'trace-reader'
  dialog.setAttribute('aria-labelledby', 'trace-title')
  dialog.onkeydown = (e) => e.stopPropagation()
  function add(tag, label, parent = dialog) {
    const element = document.createElement(tag)
    element.textContent = label
    parent.append(element)
    return element
  }
  const bar = add('div', '')
  bar.className = 'trace-row'
  add('h2', text('Import a Jaeger trace', '导入 Jaeger 追踪'), bar).id = 'trace-title'
  const close = add('button', '×', bar)
  close.setAttribute('aria-label', text('Close', '关闭'))
  close.onclick = () => dialog.close()
  const pick = add('button', text('Choose a JSON file or drop it here', '选择或拖入 JSON 文件'))
  pick.id = 'trace-choose'
  const input = add('input', '')
  input.type = 'file'
  input.accept = '.json,application/json'
  input.hidden = true
  pick.onclick = () => input.click()
  input.onchange = () => {
    if (input.files.length) load(input.files)
    input.value = ''
  }
  const options = add('div', '')
  options.className = 'trace-row'
  function selector(label) {
    const el = add('select', '', options)
    el.setAttribute('aria-label', label)
    return el
  }
  const trace = selector(text('Request', '请求'))
  const sheet = selector(text('Sheet', '分图'))
  const preview = add('div', '')
  preview.id = 'trace-preview'
  const status = add(
    'p',
    text(
      'In Jaeger, save Trace JSON or Download Trace (OTLP JSON).',
      '在 Jaeger 中保存 Trace JSON 或下载 OTLP JSON。',
    ),
  )
  status.setAttribute('role', 'status')
  add(
    'p',
    text(
      'Service names are masked locally. Check timing and dependencies before sharing. The current file stays untouched.',
      '服务名在本地替换为代号。分享前请核对时间与依赖关系。原文件保持不变。',
    ),
  ).className = 'trace-note'
  const actions = add('div', '')
  actions.className = 'trace-row'
  const report = add('button', text('Download offline report', '下载离线报告'), actions)
  const edit = add('button', text('Edit a copy', '编辑副本'), actions)
  edit.id = 'trace-edit'
  let raw, choices, data, current, task
  const start = () => {
    task?.abort()
    task = new AbortController()
    edit.disabled = report.disabled = true
    preview.replaceChildren()
    return task.signal
  }
  const failed = (e) => {
    status.textContent =
      e instanceof TypeError || e instanceof SyntaxError
        ? text('Check the JSON file and its OTLP fields.', '请检查 JSON 文件及 OTLP 字段。')
        : e.message
  }
  const name = (i) => 'sheet-' + String(i + 1).padStart(2, '0')
  const project = (i) => laneProject(data.links.slice(i * 4, i * 4 + 4))
  async function show() {
    const signal = start()
    status.textContent = text('Rendering…', '正在渲染…')
    try {
      current = project(sheet.selectedIndex)
      if (DESIGN_MODE && LANG === 'd2') {
        actions.hidden = edit.disabled = false
        report.hidden = true
        status.textContent = text(
          'Download this sheet and reopen it as a JSON project.',
          '请下载选中的分图，再用 Studio 打开 JSON 工程。',
        )
        return
      }
      const svg = await renderSheet(current, 'iso', signal)
      if (signal.aborted) return
      preview.replaceChildren(new DOMParser().parseFromString(svg, 'image/svg+xml').documentElement)
      const flagged = data.links.reduce(
        (sum, link) => sum + link.events.filter((e) => e.status !== 'ok').length,
        0,
      )
      status.textContent = text(
        data.spanCount + ' spans · ' + data.links.length + ' link groups · ' + flagged + ' flagged',
        data.spanCount + ' 个 Span · ' + data.links.length + ' 组连接 · ' + flagged + ' 次异常',
      )
      if (data.issues.length)
        status.textContent += text(' · Data warnings ', ' · 数据警告 ') + data.issues.length
      actions.hidden = false
      edit.disabled = false
      report.disabled = false
    } catch (e) {
      if (!signal.aborted) failed(e)
    }
  }
  async function choose() {
    const signal = start()
    sheet.hidden = actions.hidden = true
    if (!trace.value) {
      status.textContent = text(
        'Choose one request. Traces stay separate.',
        '请选择一条请求，不会合并多条追踪。',
      )
      return
    }
    status.textContent = text('Reading spans…', '正在读取 Span…')
    try {
      const result = await evidence(analyze(raw, { mode: 'jaeger', trace: trace.value }))
      if (signal.aborted) return
      data = result
      if (choices.length > 1) {
        data.trace = Number(trace.value)
        if (Array.isArray(raw.data)) data.entry = choices[data.trace - 1].entry
      }
      const count = Math.ceil(data.links.length / 4)
      if (!count) {
        status.textContent = text('No service hops in this trace.', '这条追踪中没有服务跳转。')
        return
      }
      sheet.replaceChildren()
      for (let i = 1; i <= count; i++) sheet.add(new Option(text('Sheet ', '分图 ') + i + ' / ' + count))
      sheet.hidden = count === 1
      await show()
    } catch (e) {
      if (!signal.aborted) failed(e)
    }
  }
  async function load(list) {
    const signal = start()
    trace.hidden = sheet.hidden = actions.hidden = true
    try {
      if (list.length !== 1 || list[0].size > 16777216)
        throw Error(text('Choose one file up to 16 MiB.', '请选择一个不超过 16 MiB 的文件。'))
      const source = await list[0].text()
      if (signal.aborted) return
      raw = JSON.parse(source)
      choices = traceChoices(raw)
      pick.textContent = text('Choose another file', '选择其他文件')
      trace.replaceChildren()
      if (choices.length > 1) trace.add(new Option(text('Choose a request…', '选择请求…'), ''))
      choices.forEach(({ spans, errors }, i) =>
        trace.add(
          new Option(
            text(
              'Request ' + (i + 1) + ' · ' + spans + ' spans · ' + errors + ' errors',
              '请求 ' + (i + 1) + ' · ' + spans + ' 个 Span · ' + errors + ' 个错误',
            ),
            String(i + 1),
          ),
        ),
      )
      trace.hidden = choices.length === 1
      await choose()
    } catch (e) {
      if (!signal.aborted) failed(e)
    }
  }
  trace.onchange = choose
  sheet.onchange = show
  edit.onclick = () => {
    try {
      const filename = 'trace-' + trace.value + '-' + name(sheet.selectedIndex) + '.isotopo.json'
      if (LANG === 'd2' || copySession)
        downloadBlob(new Blob([JSON.stringify(current)], { type: 'application/json' }), filename)
      else editSheet(current, filename)
      dialog.close()
    } catch (e) {
      failed(e)
    }
  }
  if (LANG === 'd2' || copySession) edit.textContent = text('Download project', '下载工程')
  report.onclick = async () => {
    const { signal } = task
    report.disabled = edit.disabled = true
    try {
      const sheets = []
      for (let i = 0; i < sheet.length; i++) {
        status.textContent = text('Rendering sheet ', '正在渲染分图 ') + (i + 1) + ' / ' + sheet.length
        const item = { name: name(i) }
        for (const view of ['top', 'iso']) item[view] = await renderSheet(project(i), view, signal)
        sheets.push(item)
      }
      if (signal.aborted) return
      downloadBlob(new Blob([page(data, sheets)], { type: 'text/html' }), 'trace-review.html')
      status.textContent = text(
        'Report ready. Open trace-review.html offline.',
        '已生成报告，可离线打开 trace-review.html。',
      )
    } catch (e) {
      if (!signal.aborted) failed(e)
    } finally {
      if (!signal.aborted) {
        report.disabled = false
        edit.disabled = false
      }
    }
  }
  const drop = (e) => {
    e.preventDefault()
    if (e.dataTransfer.files.length) load(e.dataTransfer.files)
  }
  dialog.addEventListener('drop', drop)
  dialog.onclose = () => {
    task?.abort()
    dialog.remove()
  }
  document.body.append(dialog)
  trace.hidden = sheet.hidden = actions.hidden = true
  dialog.showModal()
  pick.focus()
  if (files) load(files)
}
importer.onclick = () => openTrace()
document.addEventListener('dragover', (e) => {
  if (e.dataTransfer.types.includes('Files')) e.preventDefault()
})
document.addEventListener('drop', (e) => {
  if (e.defaultPrevented || !e.dataTransfer.files.length) return
  e.preventDefault()
  openTrace(e.dataTransfer.files)
})
