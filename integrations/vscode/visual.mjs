import { exportViews } from '../sdk/changes.js'
import { exportMenu, exportStyle } from './export-menu.mjs'
import { decodePNG, saveImage } from './export.mjs'
import * as vscode from 'vscode'
import { randomBytes } from 'node:crypto'
import { readFile, lstat, realpath } from 'node:fs/promises'
import { basename, dirname } from 'node:path'
import { createNativeEngine } from '../sdk/node.js'
import { createExample } from './example.mjs'
import { compareHead, movementSummary, NoBaseline } from './head.mjs'

const type = 'isoTopology.visual'
const trusted = (doc) =>
  vscode.workspace.isTrusted &&
  !doc.isClosed &&
  doc.uri.scheme === 'file' &&
  /\.isotopo\.json$/i.test(doc.fileName)

// A downloaded proposal may have no Git history. Only the native picker can
// supply the original. A file comparison never loads a policy or authorizes a save.
async function compareProject(doc, native, raw, signal, check) {
  try {
    return await compareHead(doc.fileName, native, raw, signal)
  } catch (error) {
    if (!(error instanceof NoBaseline)) throw error
  }
  check()
  const [uri] = (await vscode.window.showOpenDialog({
    title: 'No Git baseline — choose the original diagram',
    openLabel: 'Compare with original',
    defaultUri: vscode.Uri.file(dirname(doc.fileName)),
    filters: { 'iso-topology projects': ['json'] },
    canSelectMany: false,
  })) ?? []
  check()
  if (!uri) return null
  if (uri.scheme !== 'file' || !/\.isotopo\.json$/i.test(uri.fsPath))
    throw Error('Choose a local .isotopo.json project.')
  const stat = await lstat(uri.fsPath)
  if (!stat.isFile() || stat.size > 2097152)
    throw Error('Choose a regular project file up to 2 MiB.')
  if ((await realpath(uri.fsPath)) === (await realpath(doc.fileName)))
    throw Error('Choose a different project as the original.')
  const dirty = () => vscode.workspace.textDocuments.some((open) =>
    open.isDirty && (open.uri.toString() === uri.toString() ||
      (open.uri.scheme === 'isotopo-source' && open.uri.path.startsWith(uri.path + '.'))))
  if (dirty()) throw Error('Save the original diagram before comparing it.')
  const original = native.open(await readFile(uri.fsPath, 'utf8'))
  check()
  await native.render(original, { signal })
  const report = await native.review(original, native.open(raw), { signal })
  check()
  if (dirty() || (await readFile(uri.fsPath, 'utf8')) !== original.source)
    throw Error('The original changed. Choose it again to refresh the comparison.')
  return {
    original,
    summary: ['File comparison', basename(uri.fsPath), movementSummary(report), 'No policy applied'].join(' · '),
  }
}

export function registerVisualEditor(context, binary) {
  const { window, workspace, commands, Uri, ViewColumn } = vscode
  const initialViews = new Map()
  async function openDiagram(
    resource = window.activeTextEditor?.document.uri,
    projection,
    column = ViewColumn.Active,
    template,
  ) {
    if (
      !workspace.isTrusted ||
      !(resource instanceof Uri) ||
      resource.scheme !== 'file' ||
      !/\.isotopo\.json$/i.test(resource.fsPath)
    )
      return
    const key = resource.toString()
    if (initialViews.has(key)) return
    initialViews.set(key, { projection: projection === 'top' ? 'top' : 'iso', template })
    try {
      await commands.executeCommand('vscode.openWith', resource, type, column)
    } finally {
      initialViews.delete(key)
    }
  }
  context.subscriptions.push(
    commands.registerCommand('isoTopology.newExample', () =>
      createExample(vscode, context.extensionPath, async (target, template) => {
        await openDiagram(target, 'iso', ViewColumn.Active, template)
        await commands.executeCommand('setContext', 'isoTopology.exampleCreated', true)
      }),
    ),
    vscode.languages.registerCodeLensProvider(
      { scheme: 'file', pattern: '**/*.isotopo.json' },
      {
        provideCodeLenses(doc) {
          if (!trusted(doc)) return []
          return [
            new vscode.CodeLens(new vscode.Range(0, 0, 0, 0), {
              title: 'Open as Diagram',
              command: 'isoTopology.openDiagram',
              arguments: [doc.uri],
            }),
            new vscode.CodeLens(new vscode.Range(0, 0, 0, 0), {
              title: 'Preview with Source',
              command: 'isoTopology.previewSource',
              arguments: [doc.uri.toString()],
            }),
          ]
        },
      },
    ),
    commands.registerCommand('isoTopology.openDiagram', (resource, projection, column) =>
      openDiagram(resource, projection, column),
    ),
    commands.registerCommand('isoTopology.edit', async () => {
      const doc = window.activeTextEditor?.document
      if (doc && trusted(doc))
        await commands.executeCommand('vscode.openWith', doc.uri, type, ViewColumn.Beside)
    }),
    window.registerCustomEditorProvider(
      type,
      {
        resolveCustomTextEditor(doc, panel) {
          if (!trusted(doc)) throw Error('Open a local project in a trusted workspace.')
          const view = panel.webview
          const initial = initialViews.get(doc.uri.toString())
          const template = initial?.template
          let initialView = initial?.projection
          const media = Uri.joinPath(context.extensionUri, 'media')
          view.options = { enableScripts: true, localResourceRoots: [media] }
          const script = view.asWebviewUri(Uri.joinPath(media, 'visual.js'))
          const nonce = randomBytes(20).toString('hex')
          const controller = new AbortController()
          const { signal } = controller
          let engine,
            baseline,
            changing = false
          const send = (data) => !signal.aborted && view.postMessage(data)
          const refresh = () => {
            if (!trusted(doc)) return
            const source = doc.getText()
            if (Buffer.byteLength(source) > 2097152)
              return send({ error: 'Project exceeds 2 MiB. Use the CLI.' })
            send({ source, version: doc.version, initialView, example: !!template })
            initialView = undefined
          }
          const updates = workspace.onDidChangeTextDocument((e) => {
            if (e.document === doc && e.contentChanges.length && !changing) refresh()
          })
          const requests = view.onDidReceiveMessage(async (message) => {
            if (signal.aborted || !trusted(doc) || !message) return
            const { action, id, version, operations, projection } = message
            if (action === 'ready') return refresh()
            if (!Number.isSafeInteger(id)) return
            const current = () => !signal.aborted && trusted(doc) && version === doc.version
            const check = () => {
              if (!current()) throw Error('The text changed. Reload the diagram before editing.')
            }
            try {
              check()
              const native = await (engine ??= createNativeEngine({ binary }))
              check()
              const raw = doc.getText()
              const source = native.open(raw)
              const render = async (document) => native.render(document, { projection, signal })
              let result
              if (action === 'render') result = await render(source)
              else if (action === 'export') {
                if (projection !== 'iso' && projection !== 'top') throw Error('Unknown view.')
                const png = message.kind === 'png' ? decodePNG(message.image) : undefined
                if (!png && message.kind !== 'svg') throw Error('Unknown file type.')
                // Only the native renderer supplies SVG. The host owns the file picker.
                const diagram = await render(source)
                check()
                await saveImage(doc, projection, diagram.svg, png, current)
                return send({ id, result: true })
              } else if (action === 'exportComparison') {
                if (projection !== 'iso' && projection !== 'top') throw Error('Unknown view.')
                const pair = baseline
                if (pair?.version !== version) throw Error('Compare the current version first.')
                const before = await render(pair.original)
                check()
                const after = await render(source)
                check()
                const motion = message.animated === true
                const name = projection + (motion ? '-comparison.motion' : '-comparison')
                await saveImage(doc, name, exportViews(before, after, motion), undefined,
                  () => current() && baseline === pair)
                return send({ id, result: true })
              } else if (action === 'compare') {
                baseline = undefined
                const comparison = template
                  ? { original: native.open(await readFile(template, 'utf8')), summary: 'Office network example → Your copy' }
                  : await compareProject(doc, native, raw, signal, check)
                if (!comparison) return send({ id, result: null })
                const { original, summary } = comparison
                check()
                baseline = { version, original }
                result = { title: summary, source: original.source }
              } else if (action === 'baseline') {
                if (baseline?.version !== version) throw Error('Compare the current version first.')
                result = await render(baseline.original)
              } else if (action === 'edit') {
                if (changing || !Array.isArray(operations) || operations.length > 2)
                  throw Error('Invalid or overlapping edit.')
                const draft = await native.edit(source, operations, { signal })
                await render(draft)
                check()
                if (changing) throw Error('Finish the previous edit first.')
                if (draft.source !== raw) {
                  // Apply to this buffer only, with no file path or replacement text from the webview.
                  const edit = new vscode.WorkspaceEdit()
                  edit.replace(
                    doc.uri,
                    new vscode.Range(doc.positionAt(0), doc.positionAt(raw.length)),
                    draft.source,
                  )
                  changing = true
                  try {
                    if (!(await workspace.applyEdit(edit)))
                      throw Error('Your editor declined the change. Check that the file is writable.')
                    if (doc.getText() !== draft.source)
                      throw Error('The text changed again. Check the buffer.')
                  } finally {
                    changing = false
                  }
                }
                send({ id, result: { source: doc.getText(), version: doc.version } })
                return
              } else throw Error('Unknown operation.')
              check()
              send({ id, result })
            } catch (e) {
              send({ id, error: e.message })
              if (!current()) refresh()
            }
          })
          panel.onDidDispose(() => {
            controller.abort()
            updates.dispose()
            requests.dispose()
            engine?.then(
              (native) => native.dispose(),
              () => {},
            )
          })
          view.html = `<!doctype html><html><head>
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src blob: data:; style-src 'unsafe-inline'; script-src 'nonce-${nonce}'">
<style>
body{padding:12px 14px;--iso-plan-height:clamp(185px,min(96cqw,100vh - 193px),820px);--iso-height:clamp(220px,calc(100vh - 205px),74vh);--iso-text:var(--vscode-foreground);--iso-surface:var(--vscode-editor-background);--iso-font:var(--vscode-font-size)/1.45 var(--vscode-font-family);--iso-selected:var(--vscode-button-background);--iso-on-selected:var(--vscode-button-foreground);--iso-active:var(--vscode-toolbar-activeBackground,#879cbf26);--iso-selection-bg:var(--vscode-list-activeSelectionBackground,#5395dc24);--iso-selection-fg:var(--vscode-list-activeSelectionForeground,var(--vscode-foreground));--iso-focus:var(--vscode-focusBorder)}
[hidden]{display:none!important}header{display:flex;flex-wrap:wrap;align-items:center;gap:8px;padding:0 8px 8px;border-bottom:1px solid var(--vscode-panel-border)}
header strong{margin-right:auto;font-weight:500;color:var(--vscode-descriptionForeground)}#compare{display:flex;align-items:center;gap:7px}#compare::before{content:"";width:10px;height:11px;border:1px solid currentColor;box-shadow:3px -3px 0 -1px var(--vscode-editor-background),3px -3px currentColor}button{font:inherit;padding:6px 9px;background:transparent;color:inherit;border:0;cursor:pointer}button:hover:enabled{background:var(--vscode-toolbar-hoverBackground)}pre:empty{display:none}button:disabled{opacity:.55}
pre{font:inherit;white-space:pre-wrap;overflow-wrap:anywhere}
${exportStyle}
#actions{inset:54px 21px auto auto}
#options{background:var(--vscode-button-secondaryBackground);color:var(--vscode-button-secondaryForeground)}
#options:hover:enabled{background:var(--vscode-button-secondaryHoverBackground)}
button:focus-visible{outline:1px solid var(--vscode-focusBorder);outline-offset:1px}
@media(max-width:450px){header strong{width:100%}#actions{top:80px}#compare{margin-right:auto}}
</style></head><body>
<header><strong>Diagram</strong><button id="compare" title="Compare with Git or choose an original if this file has no history">Review changes</button><button id="reload" hidden>Discard fields and reload</button>
${exportMenu}
</header>
<pre role="status">Opening project…</pre><iso-editor hidden></iso-editor><iso-diff hidden></iso-diff>
<script nonce="${nonce}" src="${script}"></script></body></html>`
        },
      },
      {
        webviewOptions: { retainContextWhenHidden: true },
        supportsMultipleEditorsPerDocument: false,
      },
    ),
  )
}
