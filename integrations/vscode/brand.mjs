// Keep the desktop controls on the same palette as the homepage and gallery.
// Canvas colors follow the diagram paper independently of the IDE theme.
export const brandStyle = `
body{
  --iso-brand:#006857;--iso-on-brand:#fff;--iso-hover:#005446;
  --iso-active:color-mix(in srgb,var(--iso-brand) 12%,transparent);
  --iso-selected:var(--iso-brand);--iso-on-selected:var(--iso-on-brand);
  --iso-selection-bg:var(--iso-active);--iso-selection-fg:var(--iso-brand);
  --iso-focus:var(--iso-brand);--iso-ghost:#00967a47;
}
body.vscode-dark{--iso-brand:#81e1ce;--iso-on-brand:#111214;--iso-hover:#a4efdf}
body:is(.vscode-high-contrast,.vscode-high-contrast-light){
  --iso-brand:var(--vscode-button-background);--iso-on-brand:var(--vscode-button-foreground);
  --iso-focus:var(--vscode-focusBorder);--iso-hover:var(--vscode-button-hoverBackground);
  --iso-selection-bg:var(--vscode-list-activeSelectionBackground);
  --iso-selection-fg:var(--vscode-list-activeSelectionForeground);
}
::selection{background:color-mix(in srgb,var(--iso-brand) 25%,transparent)}
`

export function paperColor(svg) {
  return svg.match(/<rect data-layer="canvas-bg"[^>]* fill="(#[0-9a-f]{6})"/i)?.[1]
}

export function darkPaper(svg) {
  const hex = paperColor(svg)
  if (!hex) return false
  const [r, g, b] = hex
    .slice(1)
    .match(/../g)
    .map((v) => parseInt(v, 16))
  return 0.2126 * r + 0.7152 * g + 0.0722 * b < 138
}
