export interface WebsiteNode {
  id: string
  name: string
  icon?: string
}
export interface WebsiteItem extends WebsiteNode {
  operation: string
  href: string
}
export interface WebsiteManifest {
  version: 1
  hub: WebsiteNode & { endpoint: string }
  items: WebsiteItem[]
  clients: WebsiteNode[]
  labels?: Partial<
    Record<
      'inspect' | 'title' | 'items' | 'clients' | 'empty' | 'emptyClients',
      string
    >
  >
}
export function renderWebsite(
  map: WebsiteManifest,
  options?: { paths?: boolean },
): string
export function validateMap(map: WebsiteManifest): WebsiteManifest
export function localPath(value: string): string
export interface WebsiteOutline {
  version: 1
  model_sha256: string
  nodes: { id: string; name?: string; parent?: string }[]
  edges: {
    index: number
    from: string
    to: string
    label?: string
    arrow?: string
  }[]
}
export interface WebsiteBindings {
  requireNodes?: string[]
  requireEdges?: WebsiteOutline['edges']

  version: 1
  hub: Omit<WebsiteManifest['hub'], 'name'>
  items: Omit<WebsiteItem, 'name'>[]
  clients: Omit<WebsiteNode, 'name'>[]
  labels?: WebsiteManifest['labels']
}
export function compileWebsite(
  outline: WebsiteOutline,
  spec: WebsiteBindings,
): WebsiteManifest & {
  source: string
  relations: WebsiteOutline['edges']
  membership: { id: string; parent?: string }[]
  outlineOnly: string[]
}
