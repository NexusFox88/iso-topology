import type { DiagramDocument, Engine, Projection } from './index.js'
import type { Commit, Snapshot, SessionEvent } from './session.js'
export interface EditorOptions {
  document: DiagramDocument
  documentId: string
  version: string
  engine?: Engine
  assets?: string
  projection?: Projection
  discard?: boolean
  applyToBuffer?: (
    operations: Parameters<Engine['edit']>[1],
    projection: Projection,
  ) => Promise<{ document: DiagramDocument; version: string }>
  commit?: (request: Readonly<Commit>) => Promise<string | null>
  notify?: (event: Readonly<SessionEvent>) => void
}
export interface IsoEditor extends HTMLElement {
  load(options: EditorOptions): Promise<void>
  snapshot(): Readonly<Snapshot> | undefined
  close(): void
}
export function defineIsoEditor(tag?: string): { new (): IsoEditor }
