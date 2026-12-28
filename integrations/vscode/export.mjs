import { window, workspace, Uri } from 'vscode'

export function decodePNG(image) {
  if (typeof image !== 'string' || image.length > 24000000 || !image.startsWith('iVBORw0KGgo'))
    throw Error('PNG export unavailable. Export SVG instead.')
  return Buffer.from(image, 'base64')
}

export async function saveImage(document, projection, svg, png, current) {
  if (!workspace.isTrusted || document.isClosed || !current()) return
  const ext = png ? '.png' : '.svg'
  const uri = await window.showSaveDialog({
    defaultUri: Uri.file(
      document.fileName.replace(/(\.isotopo)?\.[^.]+$/, '') + '-' + projection + ext,
    ),
    filters: png ? { PNG: ['png'] } : { SVG: ['svg'] },
  })
  if (!uri) return
  if (
    !uri.path.toLowerCase().endsWith(ext) ||
    !workspace.isTrusted || document.isClosed || !current()
  )
    return window.showWarningMessage(
      'The preview or destination changed. Choose the current view and a matching file type.',
    )
  await workspace.fs.writeFile(uri, png ?? Buffer.from(svg))
}
