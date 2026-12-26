import { relative, sep, isAbsolute } from 'node:path'
import { createCompiler } from './markdown.js'

// Compile Markdown before VitePress converts it into Vue. Keep generated
// files in the build output only. Mounting a guide never writes source files.
export function diagramMarkdown({ engine, root, base = '/', strict = true, fingerprint }) {
  const compiler = createCompiler({ engine, root, base: base + 'diagrams/', strict, fingerprint })
  const files = new Map()
  let dev = false
  return {
    name: 'iso-topology:markdown',
    enforce: 'pre',
    buildStart() {
      files.clear()
    },
    configureServer(server) {
      dev = true
      server.middlewares.use((req, res, next) => {
        const path = req.url?.split('?')[0]
        if (!path?.startsWith(base + 'diagrams/')) return next()
        const svg = files.get(path.slice(base.length))
        if (!svg) return next()
        res.setHeader('Content-Type', 'image/svg+xml')
        res.end(svg)
      })
    },
    async transform(code, request) {
      const file = request.split('?')[0]
      if (!file.endsWith('.md') || !code.includes('isotopo')) return
      const local = relative(root, file)
      if (isAbsolute(local) || local === '..' || local.startsWith('..' + sep)) return
      const page = await compiler.compile(local.split(sep).join('/'), code)
      for (const issue of page.issues) this.warn(issue.message)
      for (const dep of page.dependencies) this.addWatchFile(dep)
      if (!page.assets.size) return
      let output = page.markdown
      for (const [name, svg] of page.assets) {
        const fileName = 'diagrams/' + name
        if (!files.has(fileName)) {
          files.set(fileName, svg)
          if (!dev) this.emitFile({ type: 'asset', fileName, source: svg })
        }
        // A literal Vue binding preserves the configured deployment prefix.
        const url = base + fileName
        output = output.replaceAll('src="' + url + '"', ':src="&quot;' + url + '&quot;"')
      }
      return { code: output, map: null }
    },
  }
}
