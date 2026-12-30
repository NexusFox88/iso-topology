import type { ReactElement, ReactNode, ElementType } from 'react'
import type { WebsiteManifest, WebsiteNode } from './website.js'
export function WebsiteMap(props: {
  map: WebsiteManifest
  Link?: ElementType
  renderIcon?: (n: WebsiteNode) => ReactNode
  paths?: boolean
  selectedPath?: string | null
  onPathChange?: (id: string | null) => void
  selected?: string
  onSelect?: (id: string) => void
}): ReactElement
