import type { DefineComponent } from 'vue'
import type { Format, Projection } from './index.js'
export const IsoViewer: DefineComponent<{
  src: string
  assets: string
  alt: string
  poster: string
  format?: Format
  projection?: Projection
  defer?: boolean
  'onUpdate:projection'?: (view: Projection) => void
  onSelect?: (id: string) => void
  onError?: (message: string) => void
  onRendered?: (event: { view: Projection; nodes: string[] }) => void
}>
