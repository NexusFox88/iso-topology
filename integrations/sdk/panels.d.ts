import type { DiffOptions, Change } from './diff.js'
import type { EditorOptions } from './editor.js'
export type EditorProps = EditorOptions & {
  readOnly?: boolean
  onGuard?: (active: boolean) => void
  onError?: (message: string) => void
}
export type DiffProps = DiffOptions & {
  onError?: (message: string) => void
  onStep?: (event: { index: number; change: Change }) => void
  onCompared?: (event: { projection: 'iso' | 'top'; changes: Change[] }) => void
}
