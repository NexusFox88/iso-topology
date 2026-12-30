import type { Graph, Evidence } from './website-topology.js'
import type { Resolved } from './website-brand.js'
import type { Layout } from './website-layout.js'
export function renderTopology(
  graph: Graph,
  options: {
    mode: 'iso' | 'plan'
    brand: Resolved
    icons?: Record<string, { project: boolean; data: string }>
    nodes?: Record<string, Resolved>
    selection?: string | null
    proof?: Evidence
    edge?: string
    labels?: Record<string, string>
    title?: string
    prefix?: string
  },
): { svg: string; layout: Layout; trace: { nodes: string[]; edges: string[] } }
