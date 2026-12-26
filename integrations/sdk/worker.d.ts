import type { Engine } from './index.js'
export function createWorkerEngine(options: {
  assets: string | URL
  timeout?: number
  onStage?: (stage: string) => void
}): Engine
export function createEmbeddedEngine(options: {
  spawn: () => Worker
  lite: Uint8Array
  timeout?: number
  onStage?: (stage: string) => void
}): Engine
