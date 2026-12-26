import type { Engine } from './index.js'
export function createWorkerEngine(options: {
  assets: string | URL
  timeout?: number
  onStage?: (stage: string) => void
}): Engine
