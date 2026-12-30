export type Mode = 'light' | 'dark'
export type Tokens = Record<
  | 'paper'
  | 'ink'
  | 'quiet'
  | 'line'
  | 'edge'
  | 'accent'
  | 'signal'
  | 'face'
  | 'side'
  | 'shade'
  | 'focus'
  | 'alert'
  | 'font'
  | 'mono',
  string
> &
  Record<'weight' | 'size' | 'gap' | 'stroke' | 'duration', number>
export interface Brand {
  version: 1
  base?: Partial<Tokens>
  modes?: Partial<Record<Mode, Partial<Tokens>>>
  host?: Partial<Record<keyof Tokens, string>>
}
export interface Resolved {
  version: 1
  mode: Mode
  tokens: Tokens
  sources: Record<keyof Tokens, string>
  fonts: { body: string[]; mono: string[] }
}
export function resolveBrand(
  pack: Brand,
  mode: Mode,
  options?: {
    variables?: Record<string, string>
    scene?: Partial<Tokens>
    node?: Partial<Tokens>
  },
): Resolved
export function brandStyle(brand: Resolved): Record<string, string>
export function hostValues(
  pack: Brand,
  element: HTMLElement,
): Record<string, string>
