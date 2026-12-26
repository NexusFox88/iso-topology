import type { ReactElement } from 'react'
import type { Format, Projection } from './index.js'
export interface ViewerProps {
  src: string
  assets: string
  alt: string
  poster: string
  format?: Format
  projection?: Projection
  defer?: boolean
  onProjectionChange?: (view: Projection) => void
  onSelect?: (id: string) => void
  onError?: (message: string) => void
  onRendered?: (event: { view: Projection; nodes: string[] }) => void
}
export function IsoViewer(props: ViewerProps): ReactElement
