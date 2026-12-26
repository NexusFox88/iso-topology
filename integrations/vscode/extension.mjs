import { registerVisualEditor } from './visual.mjs'
import * as vscode from 'vscode'
import { randomBytes } from 'node:crypto'
import { basename, join } from 'node:path'
import { createNativeEngine } from '../sdk/node.js'

import { compareHead } from './head.mjs'
import { Sources } from './source-files.mjs'
import { nodeLocations, problemRanges } from './source.mjs'
const allowed = () => vscode.workspace.isTrusted
function html(nonce) {
  return `<!doctype html><html lang="en"><head>
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src data:; style-src 'nonce-${nonce}'; script-src 'nonce-${nonce}';">
<style nonce="${nonce}">
body{margin:0;padding:0;color:var(--vscode-foreground);background:var(--vscode-editor-background);font:var(--vscode-font-size) var(--vscode-font-family);display:grid;grid-template-rows:auto minmax(0,1fr) auto auto;height:100vh}
header,footer{padding:8px 12px;display:flex;align-items:center;flex-wrap:wrap;gap:6px;border-bottom:1px solid var(--vscode-panel-border)}
footer{border:0;border-top:1px solid var(--vscode-panel-border);font-size:12px;color:var(--vscode-descriptionForeground)}
button{font:inherit;padding:5px 9px;border:0;color:inherit;background:transparent;cursor:pointer;border-radius:0}
button:hover{background:var(--vscode-toolbar-hoverBackground)}
button[aria-pressed=true]{background:var(--vscode-toolbar-activeBackground,#879cbf26);font-weight:600;outline:1px solid var(--vscode-contrastActiveBorder,transparent)}
button:focus-visible{outline:1px solid var(--vscode-focusBorder)}button:disabled{opacity:.5}
select{background:var(--vscode-dropdown-background);color:var(--vscode-dropdown-foreground);border:1px solid var(--vscode-dropdown-border,transparent);font:inherit;padding:4px;max-width:155px}
footer span{margin-right:auto}#head{margin-left:auto}.exports{display:flex;flex-wrap:nowrap;gap:2px}button{min-height:30px}button:disabled{cursor:default}main{display:flex;overflow:auto;min-height:0;padding:10px}img{margin:auto;max-height:100%;max-width:100%;object-fit:contain}
aside{padding:10px 14px;overflow:auto;max-height:25vh;border-top:1px solid var(--vscode-panel-border);white-space:pre-wrap;overflow-wrap:anywhere;font:12px/1.6 var(--vscode-editor-font-family)}aside[data-state="pass"]{color:var(--vscode-testing-iconPassed)}aside[data-state="violation"]{color:var(--vscode-editorWarning-foreground)}#message{padding:16px;line-height:1.6;overflow-wrap:anywhere;margin:auto}
</style></head><body>
<header><button id="iso" aria-pressed="true" title="Show depth and layers">Isometric</button><button id="top" aria-pressed="false" title="Trace connections from above">Plan</button><button id="fit" disabled>Actual size</button>
<select aria-label="Locate node in source" id="locate" hidden></select>
<button id="head" hidden title="Compare with the last Git commit">Review changes</button></header>
<main><p id="message">Opening local project…</p><img hidden alt="Architecture diagram"></main>
<aside aria-live="polite" hidden></aside>
<footer><span aria-live="polite">Waiting for local renderer</span><button id="source" hidden>Source</button><button id="studio" disabled>Open Studio ↗</button>
<div class="exports" role="group" aria-label="Export current view"><button id="save" disabled>Export SVG</button><button id="png" disabled>Export PNG</button></div></footer>
<script nonce="${nonce}">
const api=acquireVsCodeApi(), $=s=>document.querySelector(s)
const post=action=>api.postMessage({action})
for(const id of ['iso','top','source','save','head','studio']) $('#'+id).onclick=()=>post(id)
const locate=$('#locate')
locate.onchange=()=>api.postMessage({action:'locate',id:locate.value})
const img=$('img')
let fit=true,revision
$('#png').onclick=async()=>{
 const captured=revision
 try{
  await img.decode()
  if(captured!==revision)return
  const canvas=document.createElement('canvas')
  const scale=Math.min(2,4096/Math.max(img.naturalWidth,img.naturalHeight))
  canvas.width=Math.ceil(img.naturalWidth*scale)
  canvas.height=Math.ceil(img.naturalHeight*scale)
  canvas.getContext('2d').drawImage(img,0,0,canvas.width,canvas.height)
  api.postMessage({action:'png',revision,image:canvas.toDataURL('image/png').slice(22)})
 }catch{api.postMessage({action:'png',revision})}
}
$('#fit').onclick=()=>{
 fit=!fit;img.style.maxWidth=img.style.maxHeight=fit?'100%':'none'
 img.style.flexShrink=fit?'1':'0'
 $('#fit').textContent=fit?'Actual size':'Fit'
}
window.addEventListener('message',({data})=>{
 if(data.selection!==undefined){locate.value=data.selection;return}
 const info=$('aside')
 if(data.review!==undefined){
   if(data.revision!==revision)return
   info.hidden=!data.review
   info.textContent=data.review
   info.dataset.state=data.verdict||''
   $('#head').textContent=data.review?'Close review':'Review changes'
   return
 }
 revision=data.revision
 info.hidden=true
 $('#head').textContent='Review changes'
 $('#head').hidden=!data.project
 $('#png').disabled=$('#head').disabled=$('#studio').disabled=!data.image
 $('footer span').textContent=data.status
 if(data.sourceLabel){$('#source').textContent=data.sourceLabel;$('#source').hidden=false}
 if(data.nodes){
   const old=locate.value
   locate.replaceChildren(new Option('Go to node…',''))
   const names=data.nodes.map(id=>data.labels?.[id]||id)
   data.nodes.forEach((id,i)=>{
     const label=names[i]
     const item=new Option(names.indexOf(label)===names.lastIndexOf(label)?label:label+' · '+id,id)
     item.title=id
     locate.append(item)
   })
   if(data.nodes.includes(old))locate.value=old
   locate.hidden=!data.nodes.length
 }
 $('#iso').setAttribute('aria-pressed',data.projection==='iso')
 $('#top').setAttribute('aria-pressed',data.projection==='top')
 $('#save').disabled=$('#fit').disabled=!data.image
 if(data.busy)return
 img.hidden=!data.image
 $('#message').hidden=!!data.image
 $('#message').textContent=data.error||''
 if(data.image){img.src='data:image/svg+xml;base64,'+data.image;img.alt=data.alt}
 else img.removeAttribute('src')
})
post('ready')
</script></body></html>`
}

export function activate(context) {
  const { window, workspace, commands, ViewColumn, Uri } = vscode
  const sessions = new Map()
  const sources = new Sources()
  context.subscriptions.push(
    sources,
    workspace.registerFileSystemProvider('isotopo-source', sources, { isCaseSensitive: true }),
    workspace.onDidChangeTextDocument((e) => sources.changed(e.document)),
    workspace.onDidCloseTextDocument((doc) => sources.close(doc)),
  )
  const diagnostic = vscode.languages.createDiagnosticCollection('iso-topology')
  const binary = join(
    context.extensionPath,
    'bin',
    process.platform === 'win32' ? 'isotopo.exe' : 'isotopo',
  )
  registerVisualEditor(context, binary)
  function selected() {
    return [...sessions.values()].find(
      (s) =>
        s.panel.active ||
        s.document === window.activeTextEditor?.document ||
        (sources.find(s.document)?.uri.toString() ===
          window.activeTextEditor?.document?.uri.toString() &&
          !!window.activeTextEditor),
    )
  }
  async function save(s, png) {
    if (!allowed() || !s?.result || s.version !== s.document.version) return
    const current = s.result
    const ext = png ? '.png' : '.svg'
    const uri = await window.showSaveDialog({
      defaultUri: Uri.file(
        s.document.fileName.replace(/(\.isotopo)?\.[^.]+$/, '') + '-' + s.projection + ext,
      ),
      filters: png ? { PNG: ['png'] } : { SVG: ['svg'] },
    })
    if (!uri) return
    if (
      !uri.path.toLowerCase().endsWith(ext) ||
      s.result !== current ||
      s.version !== s.document.version
    )
      return window.showWarningMessage(
        'The preview or destination changed. Choose the current view and a matching file type.',
      )
    await workspace.fs.writeFile(uri, png ?? Buffer.from(current.svg))
  }

  async function studio(s) {
    if (!allowed() || !s.result) return
    const current = sources.current(s.document).editor
    const dirty = current.isDirty
    const choice = dirty ? 'Save and open Studio' : 'Open Studio'
    const result = await window.showWarningMessage(
      'Studio saves directly to this file. Finish editing here first. Stop Studio in the terminal with Ctrl+C before editing here again.',
      { modal: true },
      choice,
    )
    if (result !== choice || !allowed()) return
    if (
      current.isClosed ||
      s.document.isClosed ||
      (dirty && !(await current.save())) ||
      s.document.isDirty ||
      sources.current(s.document).editor.isDirty
    )
      throw Error('Save the current project and resolve drafts before opening Studio.')
    const term = window.createTerminal({
      name: 'iso-topology Studio',
      shellPath: binary,
      shellArgs: ['studio', s.document.fileName],
    })
    term.show()
  }
  async function preview() {
    const document = window.activeTextEditor?.document
    if (!allowed() || document?.uri.scheme !== 'file') return
    const key = document.uri.toString()
    if (sessions.has(key)) return sessions.get(key).panel.reveal(ViewColumn.Beside, true)
    const format = /\.isotopo\.json$/i.test(document.fileName)
      ? 'project'
      : /\.json$/i.test(document.fileName)
        ? 'json'
        : 'yaml'
    const name = basename(document.fileName)
    const column = window.activeTextEditor.viewColumn
    const panel = window.createWebviewPanel(
      'isoTopology.preview',
      name,
      { viewColumn: ViewColumn.Beside, preserveFocus: true },
      { enableScripts: true, localResourceRoots: [] },
    )
    const s = { document, panel, projection: 'iso' }
    sessions.set(key, s)
    commands.executeCommand('setContext', 'isoTopology.previewAvailable', true)
    let timer,
      controller,
      engine,
      request = 0,
      closed = false
    let reviewOpen = false
    const notify = (payload) =>
      panel.webview.postMessage({
        ...payload,
        revision: request,
        project: format === 'project',
        projection: s.projection,
      })
    async function review() {
      if (reviewOpen) {
        reviewOpen = false
        notify({ review: '' })
        return
      }
      if (!allowed() || !s.result || format !== 'project') return
      reviewOpen = true
      const id = request,
        signal = controller.signal
      notify({ review: 'Comparing with Git HEAD…' })
      try {
        const draft = sources.current(document).raw
        const result = await compareHead(document.fileName, await engine, draft, signal)
        if (!closed && reviewOpen && id === request)
          notify({ review: result.title, verdict: result.verdict?.status })
      } catch (error) {
        if (!closed && reviewOpen && id === request) notify({ review: error.message })
      }
    }
    const affects = (doc) =>
      doc === document || sources.entries.get(doc.uri.toString())?.document === document
    async function locate(id) {
      const editor =
        format === 'project'
          ? await sources.show(document, column)
          : await window.showTextDocument(document, { viewColumn: column })
      if (!id) return
      const found = nodeLocations(editor.document.getText()).filter((x) => x.id === id)
      if (found.length !== 1) throw Error('Cannot uniquely locate this node.')
      const { start, end } = found[0]
      editor.selection = new vscode.Selection(
        editor.document.positionAt(start),
        editor.document.positionAt(end),
      )
      editor.revealRange(editor.selection, vscode.TextEditorRevealType.InCenter)
    }
    let problemUri
    function clearProblems() {
      if (problemUri) diagnostic.delete(problemUri)
      problemUri = undefined
    }
    function reportProblems(owner, issues) {
      if (!issues?.length) return
      problemUri = owner.uri
      const entries = problemRanges(
        owner.getText(),
        issues,
        format === 'project' && owner === document,
      )
      diagnostic.set(
        problemUri,
        entries.map((issue) => {
          const range = new vscode.Range(owner.positionAt(issue.start), owner.positionAt(issue.end))
          const severity =
            issue.severity === 'warning'
              ? vscode.DiagnosticSeverity.Warning
              : vscode.DiagnosticSeverity.Error
          const problem = new vscode.Diagnostic(range, issue.message, severity)
          problem.source = 'iso-topology'
          if (issue.path) problem.code = issue.path
          return problem
        }),
      )
    }
    function update(wait = 0) {
      if (closed) return
      const id = ++request
      clearTimeout(timer)
      controller?.abort()
      s.result = undefined
      reviewOpen = false
      clearProblems()
      notify({ busy: true, status: 'Rendering revision ' + document.version + '…' })
      timer = setTimeout(async () => {
        if (closed || !allowed()) return
        let owner = document
        const version = document.version
        const here = () => !closed && request === id && version === document.version
        const signal = (controller = new AbortController()).signal
        try {
          engine ??= createNativeEngine({ binary })
          const client = await engine
          if (!here()) return
          const { raw, editor } = sources.current(document)
          owner = editor
          const view = await client.render(client.open(raw, { format }), {
            projection: s.projection,
            signal,
          })
          if (!here()) return
          reportProblems(owner, view.issues)
          s.result = view
          s.version = version
          notify({
            sourceLabel:
              format === 'project'
                ? JSON.parse(raw).format === 'json'
                  ? 'Edit JSON'
                  : 'Edit YAML'
                : undefined,
            nodes: view.nodes,
            labels: view.labels,
            image: Buffer.from(view.svg).toString('base64'),
            alt: name + ' · ' + s.projection,
            status:
              view.nodes.length +
              ' nodes  ·  ' +
              (editor.isDirty ? 'Unsaved' : 'Saved') +
              '  ·  Local',
          })
        } catch (error) {
          if (!here()) return
          const msg = error.message
          reportProblems(
            owner,
            error.issues?.length ? error.issues : [{ message: msg, path: error.path }],
          )
          notify({ error: msg, status: 'Preview unavailable · original unchanged' })
        }
      }, wait)
    }
    const hooks = [
      panel.webview.onDidReceiveMessage(({ action, id, revision, image }) => {
        if (!allowed()) return
        if (action === 'head') review()
        if (action === 'studio') studio(s).catch((e) => window.showErrorMessage(e.message))
        if (action === 'png' && request === revision && s.result) {
          if (
            typeof image !== 'string' ||
            image.length > 24000000 ||
            !image.startsWith('iVBORw0KGgo')
          )
            return window.showWarningMessage('PNG export unavailable. Export SVG instead.')
          save(s, Buffer.from(image, 'base64')).catch((e) => window.showErrorMessage(e.message))
        }
        if (action === 'source' || action === 'locate')
          locate(id).catch((e) => window.showErrorMessage(e.message))
        if (action === 'ready') update()
        if (action === 'save') save(s).catch((e) => window.showErrorMessage(e.message))
        if (action === 'iso' || action === 'top') {
          s.projection = action
          update()
        }
      }),
      workspace.onDidChangeTextDocument((e) => {
        if (affects(e.document)) update(180)
      }),
      window.onDidChangeTextEditorSelection((e) => {
        const doc = e.textEditor.document
        if (!affects(doc) || (format === 'project' && doc === document) || !s.result) return
        const offset = doc.offsetAt(e.selections[0].active)
        const item = nodeLocations(doc.getText())
          .filter((x) => x.first <= offset && offset <= x.last)
          .pop()
        notify({ selection: item?.id ?? '' })
      }),
      workspace.onDidSaveTextDocument((doc) => {
        if (affects(doc)) update()
      }),
      workspace.onDidCloseTextDocument((doc) => {
        if (doc === document) panel.dispose()
        else if (doc.uri.scheme === 'isotopo-source') update()
      }),
    ]
    panel.onDidDispose(() => {
      closed = true
      clearTimeout(timer)
      controller?.abort()
      engine?.then(
        (x) => x.dispose(),
        () => {},
      )
      for (const sub of hooks) sub.dispose()
      sessions.delete(key)
      clearProblems()
      commands.executeCommand('setContext', 'isoTopology.previewAvailable', !!sessions.size)
    })
    panel.webview.html = html(randomBytes(20).toString('hex'))
  }
  context.subscriptions.push(
    diagnostic,
    commands.registerCommand('isoTopology.preview', preview),
    commands.registerCommand('isoTopology.export', () => save(selected())),
    {
      dispose() {
        for (const s of sessions.values()) s.panel.dispose()
      },
    },
  )
}
