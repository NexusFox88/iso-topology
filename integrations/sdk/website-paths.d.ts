export interface PathOptions {
  selected?: string | null
  onChange?: (id: string | null, reason: string) => void
  onPreview?: (event: {
    current: string | null
    pinned: string | null
    reason: string
  }) => void
  announce?: (removed: string) => void
}
export function bindPaths(
  root: HTMLElement,
  options?: PathOptions,
): {
  select: (id: string | null) => void
  readonly selected: string | null
  clearPreview: () => void
  dispose: () => void
}
