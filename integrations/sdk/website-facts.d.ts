import type { WebsiteManifest } from './website.js'
export interface Scope {
  deployment: string
  role: string
  endpoint: string
}
export interface Capture extends Scope {
  authorized?: boolean
  complete: boolean
  at: string
  sha256?: string
  pages: {
    cursor?: string
    nextCursor?: string
    tools: { name: string; access: 'read' | 'write' }[]
  }[]
}
export interface Inventory {
  version: 1
  captures: Capture[]
}
export interface Clock {
  asOf: string
  maxAgeMs: number
}
export interface Report {
  version: 1
  status: 'pass' | 'violation' | 'unknown'
  exit: 0 | 1 | 2
  issues?: Record<string, unknown>[]
  semantic?: string
  source?: string
  readCount?: number
  featured?: number
  scope?: string[]
  proposedPatch?: { op: 'test' | 'replace'; path: string; value: number }[]
}
export function inventory(snapshot: Inventory, policy: Clock): Report
export function checkFacts(input: {
  snapshot: Inventory
  policy: Clock
  map: WebsiteManifest
  routes: Record<string, string[] | null>
  rules: Scope & {
    count?: number
    required?: {
      id: string
      name?: string
      operation?: string
      href?: string
    }[]
    claims?: { from: string; to: string }[]
    evidence?: (Scope & { from: string; to: string; source: string })[]
  }
}): Report
