import * as vscode from 'vscode'
import { randomBytes } from 'node:crypto'
import { homedir } from 'node:os'
import { writeFile } from 'node:fs/promises'
import { templates, firstNode, Practice, projectFilename } from './projects.mjs'
import { startPage } from './start-page.mjs'

const { workspace, commands, window, Uri, ViewColumn } = vscode
const folder = () =>
  workspace.workspaceFolders?.find((f) => f.uri.scheme === 'file')?.uri.fsPath ?? homedir()

export async function saveCopy(doc, current, openDiagram, projection) {
  const selected = await window.showSaveDialog({
    title: 'Save editable diagram',
    saveLabel: 'Save project',
    defaultUri: Uri.file(doc.fileName),
    filters: { 'iso-topology project': ['json'] },
  })
  if (!selected || !current()) return false
  if (selected.scheme !== 'file') throw Error('Choose a local folder for this diagram.')
  const uri = Uri.file(projectFilename(selected.fsPath))
  try {
    await writeFile(uri.fsPath, doc.getText(), { flag: 'wx' })
  } catch (error) {
    throw Error(
      error.code === 'EEXIST'
        ? 'That file already exists. Choose a new name.'
        : 'Could not save the project. Choose a writable folder.',
    )
  }
  if (!current()) return false
  await openDiagram(uri, projection, ViewColumn.Active, doc.template)
  return current()
}

export function registerStart(context, openDiagram, resolve) {
  let home, trial
  const key = 'practiceRecovery'
  const read = () => context.workspaceState.get(key)
  const start = async () => {
    if (!workspace.isTrusted)
      return window.showInformationMessage(
        'Local rendering needs a trusted workspace. You can try a diagram in a new, empty window.',
      )
    if (home) return home.reveal()
    const panel = (home = window.createWebviewPanel(
      'isoTopology.start',
      'Start a diagram',
      ViewColumn.Active,
      { enableScripts: true, retainContextWhenHidden: true, localResourceRoots: [] },
    ))
    const view = panel.webview
    const post = (data) => home === panel && view.postMessage(data)
    const nonce = randomBytes(20).toString('hex')
    let busy = false
    const listener = view.onDidReceiveMessage(async (message) => {
      if (!workspace.isTrusted || home !== panel || busy) return
      try {
        busy = true
        if (message.action === 'open') {
          const [uri] =
            (await window.showOpenDialog({
              title: 'Open an .isotopo.json diagram',
              defaultUri: Uri.file(folder()),
              canSelectMany: false,
              filters: { 'iso-topology project': ['json'] },
            })) ?? []
          if (!uri) return
          if (uri.scheme !== 'file' || !/\.isotopo\.json$/i.test(uri.path))
            throw Error('Choose a local .isotopo.json project.')
          return await openDiagram(uri)
        }
        if (message.action === 'copy') {
          await vscode.env.clipboard.writeText(agentPrompt())
          return post({ copied: true })
        }
        const recovery = read()
        const resume = message.action === 'resume'
        const template = resume
          ? recovery?.template
          : message.action === 'blank'
            ? firstNode(message.label)
            : templates.find((t) => t.id === message.id)
        if (!template) return
        if (resume && trial) return trial.reveal()
        if (recovery && !resume) {
          const action = await window.showWarningMessage(
            'Replace your unsaved practice diagram?',
            { modal: true, detail: 'Resume it and save a project first if you want to keep it.' },
            'Replace draft',
          )
          if (!action || read()?.value !== recovery.value) return
        }
        if (!workspace.isTrusted || home !== panel) return
        trial?.dispose()
        const doc = new Practice(template, folder(), resume ? recovery.value : undefined)
        const example = (trial = window.createWebviewPanel(
          'isoTopology.practice',
          template.title + ' · Draft',
          ViewColumn.Active,
          { enableScripts: true, retainContextWhenHidden: true },
        ))
        example.onDidDispose(() => {
          if (trial === example) trial = undefined
        })
        const backup = (saved = false) => {
          if (trial !== example) return
          const data =
            !saved && (doc.isDirty || template.id === 'diagram')
              ? { template, value: doc.getText() }
              : undefined
          home?.webview.postMessage({ resume: !!data })
          return context.workspaceState.update(key, data)
        }
        resolve(doc, example, backup)
        await backup()
        if (template.id === 'office-network')
          void commands.executeCommand('setContext', 'isoTopology.exampleCreated', true)
        panel.dispose()
      } catch (error) {
        post({ error: error.message })
      } finally {
        busy = false
      }
    })
    panel.onDidDispose(() => {
      home = undefined
      listener.dispose()
    })
    view.html = startPage(nonce, templates, !!read(), agentPrompt())
  }
  context.subscriptions.push(commands.registerCommand('isoTopology.start', start))
  // No unsolicited tabs in an existing editing session.
  if (!context.globalState.get('welcomed') && workspace.isTrusted) {
    void context.globalState.update('welcomed', true)
    if (!window.tabGroups.all.some((group) => group.tabs.length)) void start()
  }
}

export function agentPrompt(file) {
  const task = file
    ? 'Open ' +
      JSON.stringify(file) +
      ' and ask what I want to change. Keep existing IDs, positions and unrelated connections.'
    : 'Ask me what system to draw and which services connect. Create an editable .isotopo.json project in this folder.'
  return (
    task +
    '\nUse iso-topology. If needed, install the CLI with npm install -g @nexusfox88/iso-topology@latest\nCheck the diagram, show me the result and save an SVG alongside the editable project.'
  )
}
