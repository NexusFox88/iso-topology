import { fileURLToPath } from 'node:url'
import { diagramMarkdown } from '@nexusfox88/iso-topology-sdk/vite'
import { createNativeEngine } from '@nexusfox88/iso-topology-sdk/node'

export default async () => {
  const root = fileURLToPath(new URL('../', import.meta.url))
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  const base = '/field-guide/'
  return {
    title: 'Network field guide',
    base,
    vite: { plugins: [diagramMarkdown({ root, engine, base })] },
    buildEnd: () => engine.dispose(),
  }
}
