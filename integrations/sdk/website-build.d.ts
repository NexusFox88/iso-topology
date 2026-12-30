interface SceneReport {
  key: string
  dependencies: Record<string, string>
  warnings: string[]
}
export function buildSite(
  file: string,
  output: string,
  options?: { only?: string; onStage?: (id: string) => void },
): {
  version: string
  previous: string | null
  rebuilt: string[]
  scenes: Record<string, SceneReport>
}
export function verifySite(root: string): {
  version: 1
  scenes: Record<string, SceneReport>
  files: Record<string, string>
}
