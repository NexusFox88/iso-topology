import type { Engine, DiagramDocument, Edit, Options } from './index.js'
interface Identity {
  documentId: string
  revision: number
}
export interface Snapshot extends Identity {
  version: string
  document: DiagramDocument
  selected: string
  dirty: boolean
  canUndo: boolean
  canRedo: boolean
  saving: boolean
}
export interface SessionEvent extends Identity {
  type:
    | 'ready'
    | 'change'
    | 'selectionChange'
    | 'diagnostics'
    | 'saveRequest'
    | 'saved'
    | 'conflict'
    | 'dispose'
  requestId: number
  origin: DiagramDocument['origin']
  document?: DiagramDocument
  code?: string
  message?: string
  version?: string
  id?: string
}
export interface Commit extends Identity {
  expectedVersion: string
  expectedSource: string
  source: string
  requestId: number
}
export interface Session {
  snapshot(): Readonly<Snapshot>
  select(id: string): void
  edit(
    operations: Edit[],
    options?: Options & { expectedRevision?: number },
  ): Promise<Readonly<Snapshot>>
  save(options?: { expectedRevision?: number }): Promise<Readonly<Snapshot>>
  undo(): Readonly<Snapshot>
  redo(): Readonly<Snapshot>
  reload(
    value: DiagramDocument,
    version: string,
    options?: { discard?: boolean },
  ): Readonly<Snapshot>
  dispose(): void
}
export function createSession(options: {
  engine: Pick<Engine, 'edit'>
  documentId: string
  document: DiagramDocument
  version: string
  commit?: (request: Readonly<Commit>) => Promise<string | null>
  notify?: (event: Readonly<SessionEvent>) => void
  historyLimit?: number
}): Session
