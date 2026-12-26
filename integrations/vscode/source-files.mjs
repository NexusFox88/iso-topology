import * as vscode from 'vscode'
import { basename } from 'node:path'
import { envelope } from './source.mjs'

// Virtual source files are opened only by the preview that owns the project.
// The text document handles edits and undo. Save is one checked WorkspaceEdit.
export class Sources {
  entries = new Map()
  events = new vscode.EventEmitter()
  onDidChangeFile = this.events.event
  watch() {
    return new vscode.Disposable(() => {})
  }
  readDirectory() {
    return []
  }
  createDirectory() {
    throw vscode.FileSystemError.NoPermissions()
  }
  delete() {
    throw vscode.FileSystemError.NoPermissions()
  }
  rename() {
    throw vscode.FileSystemError.NoPermissions()
  }
  entry(uri) {
    const entry = this.entries.get(uri.toString())
    if (!entry || entry.document.isClosed) throw vscode.FileSystemError.FileNotFound(uri)
    return entry
  }
  stat(uri) {
    const { modified, parsed } = this.entry(uri)
    return {
      type: vscode.FileType.File,
      ctime: 0,
      mtime: modified,
      size: Buffer.byteLength(parsed.source),
    }
  }
  readFile(uri) {
    const entry = this.entry(uri)
    const raw = entry.document.getText()
    entry.parsed = envelope(raw)
    entry.base = raw
    return Buffer.from(entry.parsed.source)
  }
  async writeFile(uri, content) {
    const entry = this.entry(uri)
    const { document, base, parsed } = entry
    if (!vscode.workspace.isTrusted || document.getText() !== base || document.isDirty)
      throw vscode.FileSystemError.Unavailable(
        'The parent project changed. Save a copy of this draft or reload the source.',
      )
    const next = parsed.replace(new TextDecoder('utf-8', { fatal: true }).decode(content))
    if (next === base) return
    if (Buffer.byteLength(next) > 2097152)
      throw vscode.FileSystemError.Unavailable('The project exceeds 2 MiB.')
    const edit = new vscode.WorkspaceEdit()
    edit.replace(
      document.uri,
      new vscode.Range(document.positionAt(0), document.positionAt(base.length)),
      next,
    )
    entry.writing = true
    try {
      if (
        !(await vscode.workspace.applyEdit(edit)) ||
        document.getText() !== next ||
        !(await document.save()) ||
        document.getText() !== next
      )
        throw vscode.FileSystemError.Unavailable(
          'Save failed. Check the project tab and keep your draft.',
        )
      entry.base = next
      entry.parsed = envelope(next)
      entry.modified = Date.now()
    } finally {
      entry.writing = false
    }
  }
  async show(document, column) {
    if (document.uri.scheme !== 'file' || !vscode.workspace.isTrusted)
      throw Error('Use a trusted local project.')
    const base = document.getText()
    const parsed = envelope(base)
    const uri = document.uri.with({
      scheme: 'isotopo-source',
      path: document.uri.path + '.' + parsed.format,
    })
    const key = uri.toString()
    if (!this.entries.has(key)) {
      if (document.isDirty) throw Error('Save the parent project before editing its source.')
      this.entries.set(key, { document, uri, parsed, base, modified: Date.now() })
    }
    const file = await vscode.workspace.openTextDocument(uri)
    return vscode.window.showTextDocument(file, { viewColumn: column, preview: false })
  }
  find(document) {
    return [...this.entries.values()].find((e) => e.document === document)
  }
  current(document) {
    const entry = this.find(document)
    const file =
      entry && vscode.workspace.textDocuments.find((d) => d.uri.toString() === entry.uri.toString())
    if (!file?.isDirty || entry.writing) return { raw: document.getText(), editor: document }
    if (document.getText() !== entry.base)
      throw Error('Conflicting project change. Keep the draft and compare the parent project.')
    return { raw: entry.parsed.replace(file.getText()), editor: file }
  }
  changed(document) {
    const entry = this.find(document)
    if (!entry || entry.writing) return
    const file = vscode.workspace.textDocuments.find(
      (d) => d.uri.toString() === entry.uri.toString(),
    )
    if (file?.isDirty) return
    entry.modified = Date.now()
    this.events.fire([{ type: vscode.FileChangeType.Changed, uri: entry.uri }])
  }
  close(document) {
    const entry = this.find(document)
    if (entry) this.entries.delete(entry.uri.toString())
    this.entries.delete(document.uri.toString())
  }
  dispose() {
    this.entries.clear()
    this.events.dispose()
  }
}
