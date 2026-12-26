import type { RenderResult } from './index.js'
export interface IsoViewer extends HTMLElement {
  selected: string
  viewport: { x: number; y: number; scale: number }
  result?: RenderResult
  source?: string
  select(id: string, focus?: boolean): void
  zoom(direction: -1 | 0 | 1): void
}
export function defineIsoDiagram(tag?: string): { new (): IsoViewer }
