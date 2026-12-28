import { createCompiler } from './markdown.js'
import { createNativeEngine } from './node.js'
import { relative, resolve } from 'node:path'

function element(name, props, children = []) {
  const attributes = Object.entries(props).map(([name, value]) => ({
    type: 'mdxJsxAttribute',
    name,
    value,
  }))
  return { type: 'mdxJsxFlowElement', name, attributes, children }
}

// Compile real MDX code nodes only. Embedding the checked SVG as an image
// keeps the poster independent of the site base, version and active locale.
export default function remarkTopology({ root = process.cwd(), binary, component } = {}) {
  if (component && !/^[A-Z][a-zA-Z0-9]*$/.test(component))
    throw Error('Expected an MDX component name.')
  const dir = resolve(root)
  let compiler
  function getCompiler() {
    compiler ??= createNativeEngine({ binary }).then((engine) =>
      createCompiler({ engine, root: dir }),
    )
    return compiler
  }
  return async function transform(tree, file) {
    async function walk(node) {
      if (node.type !== 'code' || node.lang !== 'isotopo') {
        for (const child of node.children ?? []) await walk(child)
        return
      }
      const path = relative(dir, resolve(file.cwd || dir, file.path))
      const render = async (override) => {
        const { svg, description, dependencies, projection } = await (
          await getCompiler()
        ).block({
          file: path,
          content: node.value,
          caption: node.meta || '',
          projection: override,
        })
        for (const dep of dependencies) file.data.addDependency?.(dep)
        return {
          view: projection,
          src: 'data:image/svg+xml;base64,' + Buffer.from(svg).toString('base64'),
          alt: description,
        }
      }
      try {
        const poster = await render()
        const content = component
          ? element(component, { ...poster, alternate: (await render('other')).src })
          : element('img', { src: poster.src, alt: poster.alt })
        const figure = element('figure', {}, [
          content,
          element('figcaption', {}, [{ type: 'text', value: poster.alt }]),
        ])
        const position = node.position
        for (const key of Object.keys(node)) delete node[key]
        Object.assign(node, figure, { position })
      } catch (error) {
        file.fail(path + ' — ' + error.message, node)
      }
    }
    await walk(tree)
  }
}
