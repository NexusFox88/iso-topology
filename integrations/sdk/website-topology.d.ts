import type { WebsiteManifest, WebsiteOutline, WebsiteNode } from './website.js'
export interface Edge {
  id: string
  from: string
  to: string
  kind: 'navigation' | 'physical' | 'call'
  label?: string
}
export interface HubGraph {
  version: 1
  nodes: (WebsiteNode & { side: 'left' | 'right' | 'hub' })[]
  hub: string
  edges: Edge[]
}
export interface Stage {
  id: string
  slot?: [number, number]
  planSlot?: [number, number]
  note?: string
  shape?: string
}
export interface Group extends Stage {
  name: string
  children: (WebsiteNode & { operation?: string })[]
}
export interface Graph {
  version: 1
  groups: Group[]
  hub: string
  edges: Edge[]
  source: string
}
export interface Evidence {
  model: string
  from: string
  to: string
  source: string
  edge: string
}
export function capabilityGraph(map: WebsiteManifest): HubGraph
export function hubPorts(graph: HubGraph): {
  version: 1
  routes: (Edge & {
    side: string
    node: string
    port: number
    points: number[][]
    d: string
  })[]
  collapsed: { side: string; edges: string[] }[]
}
export function graphFromOutline(
  outline: WebsiteOutline,
  map: WebsiteManifest & { source: string },
  stages: Stage[],
): Graph
export function tracePath(
  graph: Graph,
  id?: string | null,
  proof?: Evidence,
): { nodes: string[]; edges: string[] }
