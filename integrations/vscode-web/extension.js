import * as vscode from 'vscode'
export function activate(context) {
  context.subscriptions.push(
    vscode.commands.registerCommand('isotopo.webPreview', () => {
      const doc = vscode.window.activeTextEditor?.document
      if (!doc || !/[.]isotopo[.]json$/i.test(doc.uri.path))
        return vscode.window.showInformationMessage('Open an .isotopo.json project first.')
      const media = vscode.Uri.joinPath(context.extensionUri, 'media')
      const panel = vscode.window.createWebviewPanel(
        'isotopo.webPreview',
        'Diagram · Read-only',
        vscode.ViewColumn.Beside,
        { enableScripts: true, localResourceRoots: [media], enableCommandUris: false },
      )
      const web = panel.webview
      const script = web.asWebviewUri(vscode.Uri.joinPath(media, 'panel.js'))
      const nonce = crypto.randomUUID().replaceAll('-', '')
      let timer
      function send() {
        clearTimeout(timer)
        if (doc.isClosed) return panel.dispose()
        const source = doc.getText()
        if (source.length > 2097152 || new TextEncoder().encode(source).length > 2097152)
          return web.postMessage({
            error: 'This project exceeds 2 MiB. Open it in the desktop app.',
          })
        return web.postMessage({ source, version: doc.version })
      }
      const subscriptions = [
        web.onDidReceiveMessage((event) => {
          if (event === 'ready') void send()
        }),
        vscode.workspace.onDidChangeTextDocument((event) => {
          if (event.document !== doc || !event.contentChanges.length) return
          clearTimeout(timer)
          void web.postMessage({ pending: true })
          timer = setTimeout(send, 200)
        }),
        vscode.workspace.onDidCloseTextDocument((closed) => {
          if (closed === doc) panel.dispose()
        }),
      ]
      panel.onDidDispose(() => {
        clearTimeout(timer)
        subscriptions.forEach((x) => x.dispose())
      })
      web.html = `<!doctype html><html lang="en"><head><meta charset="utf-8">
  <meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src blob:; style-src 'unsafe-inline'; worker-src blob:; script-src 'nonce-${nonce}' 'wasm-unsafe-eval';">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <style>body{padding:12px}p{margin:0 0 10px;line-height:1.5}iso-diagram[hidden]{display:none!important}iso-diagram{--iso-height:calc(100vh - 150px);--iso-text:var(--vscode-foreground);--iso-surface:var(--vscode-editor-background)}</style></head>
  <body><p role="status">Loading the local renderer…</p><iso-diagram controlled hidden></iso-diagram>
  <script nonce="${nonce}" src="${script}"></script></body></html>`
    }),
  )
}
