import type { DiagramDocument, Engine, Projection } from './index.js'
export interface Change {
  kind: 'structure' | 'layout' | 'labels'
  title: string
  detail: string
  from: string
  to: string
}
export interface DiffOptions {
  before: DiagramDocument
  after: DiagramDocument
  projection?: Projection
  engine?: Engine
  assets?: string
}
export interface IsoDiff extends HTMLElement {
  readonly changes: readonly Change[]
  load(options: DiffOptions): Promise<void>
  step(index: number): void
  play(): void
  pause(): void
  close(): void
  exportSVG(animated?: boolean): string
}
export function defineIsoDiff(tag?: string): { new (): IsoDiff }
