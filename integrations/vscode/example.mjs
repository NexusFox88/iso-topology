import { copyFile, constants } from 'node:fs/promises'
import { homedir } from 'node:os'
import { join } from 'node:path'

const example = 'office-network.isotopo.json'

// File > New File and the Command Palette use the same local, editable copy.
// Never open the extension's own copy in an editor or replace a user's project.
export async function createExample({ workspace, window, Uri }, extensionPath, openCopy) {
  if (!workspace.isTrusted) return
  const folder = workspace.workspaceFolders?.find((f) => f.uri.scheme === 'file')?.uri.fsPath
  const target = await window.showSaveDialog({
    title: 'New diagram from the office network example',
    saveLabel: 'Create diagram',
    defaultUri: Uri.file(join(folder ?? homedir(), example)),
    filters: { 'iso-topology project': ['json'] },
  })
  if (!target || !workspace.isTrusted) return
  if (target.scheme !== 'file' || !/\.isotopo\.json$/i.test(target.fsPath))
    return window.showWarningMessage('Choose a local filename ending in .isotopo.json.')
  const template = join(extensionPath, example)
  try {
    await copyFile(template, target.fsPath, constants.COPYFILE_EXCL)
  } catch (error) {
    return window.showErrorMessage(
      error.code === 'EEXIST'
        ? 'That file already exists. Choose a new name to keep the original.'
        : 'Could not create the diagram. Choose a writable local folder.',
    )
  }
  await openCopy(target, template)
}
