import type { Plugin } from 'vite'
import type { Engine } from './index.js'
export function diagramMarkdown(options: {
  engine: Engine
  root: string
  base?: string
  strict?: boolean
  fingerprint?: string
}): Plugin
