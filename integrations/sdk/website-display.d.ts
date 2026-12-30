export interface DisplayMeasurement {
  version: 1
  width: number
  overflow: number
  nodes: Record<string, unknown>[]
  required?: string[]
  alternatives?: string[]
}
export interface Thresholds {
  primary?: number
  secondary?: number
  contrast?: number
  lineContrast?: number
  hit?: number
  tolerance?: number
}
export function measureWebsite(root: HTMLElement): DisplayMeasurement
export function checkDisplay(
  input: DisplayMeasurement,
  thresholds?: Thresholds,
): {
  version: 1
  status: 'pass' | 'violation' | 'unknown'
  exit: 0 | 1 | 2
  issues: Record<string, unknown>[]
}
