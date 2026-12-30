import { nodeTargets } from '../sdk/targets.js'
import { decodePNG, saveImage } from './export.mjs'
import { previewHTML } from './preview.mjs'
import { registerVisualEditor } from './visual.mjs'
import * as vscode from 'vscode'
import { randomBytes } from 'node:crypto'
import { basename, join } from 'node:path'
import { createNativeEngine } from '../sdk/node.js'

import { compareHead } from './head.mjs'
import { Sources } from './source-files.mjs'
import { nodeLocations, problemRanges } from './source.mjs'
const allowed = () => vscode.workspace.isTrusted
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
  registerVisualEditor(context, binary, sources)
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
  async function save(s, image) {
    if (!allowed() || !s?.result || s.version !== s.document.version) return
    const current = s.result
    return saveImage(s.document, s.projection, current.svg, image,
      () => s.result === current && s.version === s.document.version)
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
  async function preview(document, showSource = false) {
    if (!allowed() || document?.isClosed || document?.uri.scheme !== 'file') return
    const key = document.uri.toString()
    const format = /\.isotopo\.json$/i.test(document.fileName)
      ? 'project'
      : /\.json$/i.test(document.fileName)
        ? 'json'
        : 'yaml'
    const name = basename(document.fileName)
    const column =
      window.visibleTextEditors.find((editor) => editor.document === document)?.viewColumn ??
      ViewColumn.Active
    if (showSource && format === 'project') {
      // A source tab has its own save lifecycle. Never create one from a dirty parent.
      if (!document.isDirty) {
        try {
          await sources.show(document, column)
        } catch (error) {
          window.showWarningMessage(error.message)
        }
      }
      if (document.isClosed || !allowed()) return
    }
    if (sessions.has(key)) return sessions.get(key).panel.reveal(ViewColumn.Beside, true)
    const panel = window.createWebviewPanel(
      'isoTopology.preview',
      'Preview · ' + name,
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
    let activeReview
    const notify = (payload) =>
      panel.webview.postMessage({
        ...payload,
        revision: request,
        project: format === 'project',
        projection: s.projection,
      })
    async function review() {
      if (activeReview) {
        activeReview = undefined
        notify({ review: '' })
        return
      }
      if (!allowed() || !s.result || format !== 'project') return
      // Closing and reopening the review can reuse the same diagram revision.
      const reviewId = (activeReview = Symbol())
      const current = () => !closed && activeReview === reviewId
      const signal = controller.signal
      notify({ review: 'Comparing with Git HEAD…' })
      try {
        const draft = sources.current(document).raw
        const result = await compareHead(document.fileName, await engine, draft, signal)
        if (current()) notify({ review: result.preview })
      } catch (error) {
        if (current()) notify({ review: error.message })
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
      activeReview = undefined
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
            sourceLocked: format === 'project' && document.isDirty,
            sourceLabel:
              format === 'project'
                ? JSON.parse(raw).format === 'json'
                  ? 'Edit JSON'
                  : 'Edit YAML'
                : undefined,
            nodes: view.nodes,
            targets: nodeTargets(view),
            labels: view.labels,
            image: Buffer.from(view.svg).toString('base64'),
            alt: name + ' · ' + s.projection,
            status:
              view.nodes.length +
              (view.nodes.length === 1 ? ' node  ·  ' : ' nodes  ·  ') +
              (editor.isDirty ? 'Unsaved' : 'Saved'),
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
        if (action === 'edit' && format === 'project' && s.result && request === revision) {
          try {
            if (sources.current(document).editor !== document)
              throw Error('Save the source tab first so the diagram includes your edits.')
            commands
              .executeCommand('isoTopology.openDiagram', document.uri, s.projection, panel.viewColumn)
              .then(undefined, (e) => window.showErrorMessage(e.message))
          } catch (error) {
            window.showWarningMessage(error.message)
          }
        }
        if (action === 'head') review()
        if (action === 'studio') studio(s).catch((e) => window.showErrorMessage(e.message))
        if (action === 'png' && request === revision && s.result) {
          try {
            save(s, decodePNG(image)).catch((e) => window.showErrorMessage(e.message))
          } catch (e) {
            window.showWarningMessage(e.message)
          }
        }
        if (action === 'locate') {
          if (!s.result || request !== revision || s.version !== document.version) return
          if (!s.result.nodes.includes(id)) return
        }
        if (action === 'source' || action === 'locate') {
          if (format === 'project' && document.isDirty) return
          locate(action === 'source' ? undefined : id).catch((e) => window.showErrorMessage(e.message))
        }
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
      s.result = undefined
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
    panel.webview.html = previewHTML(randomBytes(20).toString('hex'))
  }
  context.subscriptions.push(
    diagnostic,
    commands.registerCommand('isoTopology.preview', () => preview(window.activeTextEditor?.document)),
    commands.registerCommand('isoTopology.previewSource', (key) => {
      // A lens has its document before the workbench publishes editor focus.
      // Never substitute another file when that document has just closed.
      const uri = key instanceof Uri ? key.toString() : key
      const document =
        typeof uri === 'string'
          ? workspace.textDocuments.find((doc) => doc.uri.toString() === uri)
          : window.activeTextEditor?.document
      if (/\.isotopo\.json$/i.test(document?.fileName)) return preview(document, true)
    }),
    commands.registerCommand('isoTopology.export', () => save(selected())),
    {
      dispose() {
        for (const s of sessions.values()) s.panel.dispose()
      },
    },
  )
}
