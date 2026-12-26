import * as vscode from 'vscode'
import { randomBytes } from 'node:crypto'
import { basename } from 'node:path'
import { createNativeEngine } from '../sdk/node.js'
import { compareHead } from './head.mjs'

const type = 'isoTopology.visual'
const trusted = (doc) =>
  vscode.workspace.isTrusted &&
  !doc.isClosed &&
  doc.uri.scheme === 'file' &&
  /\.isotopo\.json$/i.test(doc.fileName)

export function registerVisualEditor(context, binary) {
  const { window, workspace, commands, Uri, ViewColumn } = vscode
  context.subscriptions.push(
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
            send({ source, version: doc.version, name: basename(doc.fileName) })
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
              else if (action === 'compare') {
                const { original, title } = await compareHead(doc.fileName, native, raw, signal)
                check()
                baseline = { version, original }
                result = { title, source: original.source }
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
                      throw Error('VS Code rejected the edit.')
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
body{padding:12px 14px;--iso-text:var(--vscode-foreground);--iso-surface:var(--vscode-editor-background);--iso-selected:var(--vscode-textLink-foreground)}
[hidden]{display:none!important}header{display:flex;flex-wrap:wrap;align-items:center;gap:12px;margin-bottom:10px}
button{padding:6px 10px;background:var(--vscode-button-secondaryBackground);color:var(--vscode-button-secondaryForeground);border:0;cursor:pointer}button:disabled{opacity:.55}
pre{font:inherit;white-space:pre-wrap;overflow-wrap:anywhere}
</style></head><body>
<header><button id="compare">Compare with HEAD</button><button id="reload" hidden>Discard fields and reload</button>
<span>Apply updates the text buffer. Save and undo in VS Code.</span></header>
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
