// Both the component and the desktop preview display SVG as an image. Copy only
// geometry into the interaction layer, never authored SVG markup or attributes.
export function sceneViewport(svg) {
  const head = svg.slice(0, svg.indexOf('>') + 1)
  const attr = (name) => head.match(new RegExp(' ' + name + '="([^"]+)"'))?.[1]
  const tx = Number(attr('data-scene-tx') ?? 0)
  const ty = Number(attr('data-scene-ty') ?? 0)
  return { viewBox: attr('viewBox'), tx, ty }
}

export function nodeTargets({ svg, model }) {
  const { viewBox, tx, ty } = sceneViewport(svg)
  const faces = []
  for (const part of model ?? []) {
    for (const points of part.selectionRegions ?? []) {
      faces.push({ id: part.id, points: points.map(([x, y]) => x + tx + ',' + (y + ty)).join(' ') })
    }
  }
  return { viewBox, faces }
}
