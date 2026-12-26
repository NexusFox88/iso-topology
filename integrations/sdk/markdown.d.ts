import type { Engine, Format, Projection } from './index.js'
export interface Fence {
  file: string
  content: string
  caption?: string
}
export interface CompiledFence {
  html: string
  name: string
  svg: string
  dependencies: string[]
  hit: boolean
  description: string
}
export function loadFence(input: Fence & { root: string }): Promise<{
  source: string
  format: Format
  projection: Projection
  alt: string
  dependencies: string[]
}>
export function createCompiler(options: {
  engine: Engine
  root: string
  base?: string
  strict?: boolean
  fingerprint?: string
  cache?: Map<string, { svg: string; description: string }>
}): {
  block(input: Fence): Promise<CompiledFence>
  compile(
    file: string,
    text: string,
  ): Promise<{
    markdown: string
    assets: Map<string, string>
    dependencies: string[]
    hits: number
    issues: { file: string; line: number; message: string }[]
  }>
}
