export const exportMenu = `<button id="options" popovertarget="actions" disabled>Export
<svg aria-hidden="true" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75"><path d="M6 9L12 15L18 9"/></svg></button>
<div id="actions" popover role="group" aria-label="Export current view">
<div role="status" hidden>PNG unavailable</div>
<button id="save">Export SVG</button>
<button id="png">Export PNG</button>
</div>`

export const exportStyle = `
#options{display:inline-flex;align-items:center;gap:5px;color:var(--vscode-foreground)}
#actions{position:fixed;inset:auto 10px 44px auto;margin:0;background:var(--vscode-menu-background,var(--vscode-editorWidget-background));color:var(--vscode-menu-foreground,var(--vscode-foreground));box-shadow:0 2px 10px var(--vscode-widget-shadow);border:1px solid var(--vscode-menu-border,var(--vscode-panel-border));padding:4px;min-width:150px}
#actions [role=status]{padding:5px 9px;color:var(--vscode-descriptionForeground);font-size:12px}
#actions button{display:flex;width:100%;justify-content:flex-start;align-items:center;min-height:30px}
#actions button:hover:enabled,#actions button:focus-visible{color:var(--vscode-menu-selectionForeground);background:var(--vscode-menu-selectionBackground)}
`

// Self-contained functions shared by the inline preview and bundled custom editor.
export function bindExportMenu() {
  const menu = document.querySelector('#actions')
  const items = [...menu.querySelectorAll('button')]
  const failure = menu.querySelector('[role=status]')
  // Close before the handler can reopen the same menu on a failed decode.
  menu.addEventListener('click', (e) => {
    if (e.target.closest('button')) menu.hidePopover()
  }, true)
  menu.addEventListener('beforetoggle', (e) => {
    if (e.newState === 'closed') {
      failure.hidden = true
      items[1].textContent = 'Export PNG'
    }
  })
  menu.addEventListener('toggle', (e) => {
    if (e.newState === 'open') items[0].focus()
  })
  menu.addEventListener('keydown', (e) => {
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return
    e.preventDefault()
    const step = e.key === 'ArrowDown' ? 1 : -1
    items[(items.indexOf(document.activeElement) + step + items.length) % items.length].focus()
  })
  return {
    close: () => menu.hidePopover(),
    recover() {
      failure.hidden = false
      items[1].textContent = 'Retry PNG'
      menu.showPopover()
      items[0].focus()
    },
  }
}

export async function pngData(img) {
  await img.decode()
  const canvas = document.createElement('canvas')
  const scale = Math.min(2, 4096 / Math.max(img.naturalWidth, img.naturalHeight))
  canvas.width = Math.ceil(img.naturalWidth * scale)
  canvas.height = Math.ceil(img.naturalHeight * scale)
  canvas.getContext('2d').drawImage(img, 0, 0, canvas.width, canvas.height)
  const image = canvas.toDataURL('image/png').slice(22)
  if (!image.startsWith('iVBORw0KGgo') || image.length > 24000000)
    throw Error('PNG unavailable')
  return image
}
