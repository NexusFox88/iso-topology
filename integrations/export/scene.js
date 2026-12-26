// A deliberately one-way, Y-up glTF scene. An authored world unit maps to 1 cm.
const unit = 0.01
const vec = (x, y, z) => [unit * x, unit * z, unit * y]
const scale = (v, n) => v.map((x) => n * x)
const plus = (...vs) => vs.reduce((a, b) => a.map((x, i) => x + b[i]))
const attributes = (tag) =>
  Object.fromEntries(Array.from(tag.matchAll(/([\w-]+)="([^"]*)"/g), (m) => [m[1], m[2]]))
function rgb(hex) {
  return (hex.match(/^#[a-fA-F0-9]{6}$/) ? hex : '#47536a')
    .slice(1)
    .match(/../g)
    .map((x) => {
      const s = parseInt(x, 16) / 255
      return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
    })
}
// Faces use private vertices so the imported box has hard edges.
const corners = [
  [-1, -1, -1],
  [1, -1, -1],
  [1, 1, -1],
  [-1, 1, -1],
  [-1, -1, 1],
  [1, -1, 1],
  [1, 1, 1],
  [-1, 1, 1],
]
const box = [
  [0, 3, 2, 1],
  [4, 5, 6, 7],
  [0, 4, 7, 3],
  [1, 2, 6, 5],
  [0, 1, 5, 4],
  [3, 7, 6, 2],
].flatMap(([a, b, c, d]) => [a, b, c, a, c, d].map((i) => scale(corners[i], 0.5)))

export function gltf(view, parts) {
  const head = attributes(view.svg.split('>', 1)[0])
  const [left, top, width, height] = head.viewBox.split(/\s+/).map(Number)
  const tx = Number(head['data-scene-tx'] ?? 0),
    ty = Number(head['data-scene-ty'] ?? 0)
  const root = {
    asset: { version: '2.0', generator: 'iso-topology' },
    scene: 0,
    scenes: [{ nodes: [] }],
    nodes: [],
    meshes: [],
    materials: [],
    cameras: [],
    accessors: [],
    bufferViews: [],
    buffers: [],
  }
  const warnings = [
    'Box geometry only. Rounded edges, artwork, text, port decorations, dash patterns and animation are omitted.',
    'Cables use sampled route centerlines. The drawing does not specify physical cable length or bend radius.',
  ]
  const blocks = []
  let byteOffset = 0
  function geometry(points) {
    const values = points.flat()
    if (!values.every(Number.isFinite) || !values.length) throw Error('Invalid vertex data')
    const bytes = Buffer.alloc(values.length * 4)
    values.forEach((v, i) => bytes.writeFloatLE(v, i * 4))
    blocks.push(bytes)
    const bufferView =
      root.bufferViews.push({ buffer: 0, byteOffset, byteLength: bytes.length, target: 34962 }) - 1
    byteOffset += bytes.length
    const axis = (i) => points.map((p) => Math.fround(p[i]))
    return (
      root.accessors.push({
        bufferView,
        componentType: 5126,
        count: points.length,
        type: 'VEC3',
        min: [0, 1, 2].map((i) => Math.min(...axis(i))),
        max: [0, 1, 2].map((i) => Math.max(...axis(i))),
      }) - 1
    )
  }
  function add(node) {
    root.scenes[0].nodes.push(root.nodes.push(node) - 1)
  }
  function mesh(position, mode, color) {
    const material =
      root.materials.push({
        pbrMetallicRoughness: {
          baseColorFactor: [...rgb(color), 1],
          metallicFactor: 0,
          roughnessFactor: 0.8,
        },
      }) - 1
    return (
      root.meshes.push({ primitives: [{ attributes: { POSITION: position }, material, mode }] }) - 1
    )
  }
  const cube = geometry(box)
  for (const obj of view.model) {
    const part = parts.find((p) => p.id === obj.id)
    if (!part || part.shape !== 'rectangle' || obj.container || obj.parentId)
      throw Error('Expected a flat composite of rectangular devices: ' + obj.id)
    const { x, y, w, d, h } = obj
    const z = part.offset?.wz ?? 0
    if (![x, y, z, w, d, h].every(Number.isFinite) || Math.min(w, d, h) <= 0)
      throw Error('Check device dimensions.')
    add({
      name: obj.id,
      mesh: mesh(cube, 4, part.style?.palette?.top ?? '#889bab'),
      translation: vec(x + w / 2, y + d / 2, z + h / 2),
      scale: vec(w, d, h),
      extras: { device: obj.id, label: view.labels[obj.id], base: z },
    })
  }
  const pathTags = new Map(
    Array.from(view.svg.matchAll(/<path [^>]*data-connector="(\d+)"[^>]*>/g), ([tag, i]) => [
      +i,
      attributes(tag),
    ]),
  )
  for (const link of view.connections) {
    const tag = pathTags.get(link.index)
    const points = tag?.['data-route']
      ?.trim()
      .split(/\s+/)
      .map((item) => {
        const [sx, sy, x, y] = item.split(',').map(Number)
        if (
          ![sx, sy, x, y].every(Number.isFinite) ||
          Math.abs(sx - (tx + (Math.sqrt(3) * (x - y)) / 2)) > 0.025
        )
          throw Error('Route lacks a consistent isometric position.')
        const z = (x + y) / 2 + ty - sy
        return vec(x, y, Math.abs(z) < 0.01 ? 0 : z)
      })
    if (!points || points.length < 2) {
      warnings.push('No route samples for ' + link.index)
      continue
    }
    add({
      name: 'wire-' + link.index,
      mesh: mesh(geometry(points), 3, tag.stroke ?? '#40506b'),
      extras: { from: link.fromRef, to: link.toRef, index: link.index },
    })
  }
  const k = unit * Math.sqrt(2 / 3)
  const right = scale([1, 0, -1], 1 / Math.sqrt(2)),
    up = scale([-1, 2, -1], 1 / Math.sqrt(6)),
    back = scale([1, 1, 1], 1 / Math.sqrt(3))
  const distance = 4 * unit * Math.max(width, height)
  const eye = plus(
    scale(right, k * (left + width / 2 - tx)),
    scale(up, -k * (top + height / 2 - ty)),
    scale(back, distance),
  )
  root.cameras.push({
    type: 'orthographic',
    orthographic: {
      xmag: (k * width) / 2,
      ymag: (k * height) / 2,
      znear: 0.001,
      zfar: distance * 2,
    },
  })
  add({ name: 'Isometric', camera: 0, matrix: [...right, 0, ...up, 0, ...back, 0, ...eye, 1] })
  root.buffers.push({
    byteLength: byteOffset,
    uri: 'data:application/octet-stream;base64,' + Buffer.concat(blocks).toString('base64'),
  })
  root.extras = { warnings, metersPerUnit: unit, viewport: [width, height] }
  return root
}
