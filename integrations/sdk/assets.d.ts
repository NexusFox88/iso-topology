export interface AssetOptions {
  icons?: Record<string, { path: string; sha256?: string }>
  aliases?: Record<string, string>
  fonts?: string[]
}
export function createAssetResolver(
  root: string,
  options?: AssetOptions,
): Promise<{
  icon(id: string): Promise<{ sha256: string; uri: string }>
  font(family: string): string
}>
