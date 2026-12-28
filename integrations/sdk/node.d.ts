import type { Engine, DiagramDocument, Options } from './index.js'
export interface Report {
  nodes: {
    moved?: { id: string; before: number[]; after: number[] }[]
    added?: string[]
    removed?: string[]
  }
  connections: {
    added?: { from: string; to: string }[]
    removed?: { from: string; to: string }[]
    preserved: number
  }
  routes: { unchanged: number; changed?: unknown[]; unverified?: unknown[] }
}
export interface NativeEngine extends Engine {
  version: string
  review(before: DiagramDocument, after: DiagramDocument, options?: Options): Promise<Report>
  verify(
    before: DiagramDocument,
    after: DiagramDocument,
    expect: object,
    options?: Options,
  ): Promise<{
    status: 'pass' | 'violation'
    violations: { rule: string; object: string; actual: unknown; expected: unknown }[]
    unverified: unknown[]
    report: Report
  }>
  animateChanges(
    before: DiagramDocument,
    after: DiagramDocument,
    options?: Options,
  ): Promise<{ manifest: unknown; files: Record<string, string> }>
}
export function createNativeEngine(options?: {
  binary?: string
  version?: string
  timeout?: number
}): Promise<NativeEngine>
