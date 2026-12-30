import type { Graph, Edge, Group } from './website-topology.js'
export interface Port {
  axis: 'x' | 'y'
  sign: number
  world: number[]
  at: number[]
}
export interface Layout {
  mode: 'plan' | 'iso'
  viewBox: number[]
  issues: { id: string; crossing?: string; obstacle?: string }[]
  edges: (Edge & { points: number[][]; start: Port; end: Port })[]
  stages: (Group & {
    center: number[]
    rx: number
    ry: number
    ports: Port[]
  })[]
}
export function project(x: number, y: number, z?: number): [number, number]
export function layoutTopology(graph: Graph, mode?: 'plan' | 'iso'): Layout
