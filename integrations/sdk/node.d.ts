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

export interface NativeEngine {
  network(source: string, options?: Options & {
    focus?: string
    failure?: string
    move?: { cable: string; from: string; to: string }
  }): Promise<Record<string, string>>
  views(doc: DiagramDocument, spec: string, options?: Options): Promise<Record<string, string>>
  drift(doc: DiagramDocument, bindings: string, inputs: Options & {
    kubernetes?: string
    terraform?: string
  }): Promise<{ status: 'pass' | 'drift'; ignored: number; unsupported_or_data: number; matched: number; findings: { resource: string; problem: string; part?: string }[] }>
}
