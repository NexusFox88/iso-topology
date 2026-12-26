export type Format = 'project' | 'yaml' | 'json'
export type Origin = 'file' | 'block' | 'reference'
export type Projection = 'iso' | 'top'
export interface DiagramDocument {
  readonly source: string
  readonly format: Format
  readonly origin: Origin
  readonly readOnly: boolean
  readonly version?: number
}
export interface Issue {
  severity: string
  message: string
  path: string
}
export interface Capabilities {
  operations: string[]
  formats: Format[]
  projections: Projection[]
  maxSourceBytes: number
  maxNodes: number
}
export interface NodeGeometry {
  id: string
  x: number
  y: number
  z?: number
  w: number
  d: number
  h?: number
  selectionRegions: [number, number][][] | null
  ports?: { name: string }[]
  anchors?: { name: string }[]
}
export interface RenderResult {
  svg: string
  nodes: string[]
  labels?: Record<string, string>
  connections?: {
    index: number
    fromRef: string
    toRef: string
    from: string
    to: string
    label?: string
  }[]
  model: NodeGeometry[]
  issues?: Issue[]
}
export interface Edit {
  kind: string
  target?: 'node' | 'edge' | 'canvas'
  id?: string
  ids?: string[]
  ci?: number
  fields?: Record<string, string>
  dwx?: number
  dwy?: number
  snap?: number
  waypoints?: [number, number][]
}
export class DiagramError extends Error {
  constructor(code: string, message: string, path?: string)
  code: string
  path: string
  issues?: Issue[]
}
export interface Options {
  signal?: AbortSignal
}
export function open(
  source: string,
  options?: { format?: Format; origin?: Origin },
): DiagramDocument
export interface Engine {
  open: typeof open
  capabilities(options?: Options): Promise<Capabilities>
  render(
    document: DiagramDocument,
    options?: Options & { projection?: Projection },
  ): Promise<RenderResult>
  edit(
    document: DiagramDocument,
    operations: Edit[],
    options?: Options & { expectedSource?: string },
  ): Promise<DiagramDocument>
  review(before: DiagramDocument, after: DiagramDocument, options?: Options): Promise<unknown>
  verify(
    before: DiagramDocument,
    after: DiagramDocument,
    expect: object,
    options?: Options,
  ): Promise<unknown>
  animateChanges(
    before: DiagramDocument,
    after: DiagramDocument,
    options?: Options,
  ): Promise<unknown>
  dispose(): void
}
export function createClient(transport: {
  send(request: unknown, signal?: AbortSignal): Promise<unknown>
  dispose(): void
}): Engine
export function unwrap(response: unknown): unknown
