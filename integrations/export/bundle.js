import { mkdir, writeFile, readFile } from 'node:fs/promises'
import { join } from 'node:path'
import { createHash } from 'node:crypto'
import { createNativeEngine } from '../sdk/node.js'
import { extract, drawio, excalidraw } from './shapes.js'
export const hash = (content) => createHash('sha256').update(content).digest('hex')
export function canReplace(record, source, previousSVG) {
  return (
    !!record?.sourceSha256 &&
    !!source &&
    !!previousSVG &&
    record.sourceSha256 === hash(source) &&
    record.svgSha256 === hash(previousSVG)
  )
}
export async function bundle(engine, source, before) {
  const project = engine.open(source)
  const flat = await engine.render(project, { projection: 'top' })
  const iso = await engine.render(project)
  const shapes = extract(flat)
  const sourceHash = hash(source)
  const files = {
    'project.isotopo.json': source,
    'plan.svg': flat.svg,
    'isometric.svg': iso.svg,
    'plan.drawio': drawio(shapes, sourceHash),
    'plan.excalidraw': JSON.stringify(excalidraw(shapes, sourceHash), null, 2),
  }
  const graphics = ['plan.svg', 'isometric.svg']
  if (before) {
    const { files: replay } = await engine.animateChanges(engine.open(before), project)
    files['baseline.isotopo.json'] = before
    Object.assign(files, replay)
    graphics.push('before.svg', 'diagram.svg')
  }
  const json = (data) => JSON.stringify(data, null, 2) + '\n'
  const layers = shapes.nodes
    .map((n) => ({ id: n.id, key: n.key }))
    .concat(shapes.links.map((e) => ({ id: e.key, from: e.from.id, to: e.to.id })))
  files['layers.json'] = json({
    version: 1,
    source: 'project.isotopo.json',
    sourceSha256: sourceHash,
    layers,
    frames: graphics
      .slice(0, 2)
      .map((file) => ({
        file,
        sourceSha256: sourceHash,
        svgSha256: hash(files[file]),
        layerId: 'iso-topology/' + file,
      })),
  })
  const native = {
    nodes: 'editable rectangles',
    labels: 'editable text',
    ids: 'mapped in layers.json',
    ports: 'lost',
    lineStyle: 'approximation',
    position: 'flat view',
    groups: 'flattened',
    fonts: 'substituted',
    brand: 'approximate fill only',
    animation: 'lost',
    source: 'reference only',
    reverseSync: false,
  }
  const staticView = {
    nodes: 'appearance only',
    labels: 'appearance only',
    ids: 'mapped in layers.json',
    ports: 'appearance only',
    lineStyle: 'appearance only',
    position: 'appearance only',
    groups: 'flattened',
    fonts: 'appearance only',
    brand: 'appearance only',
    animation: 'lost',
    source: 'project.isotopo.json',
    reverseSync: false,
  }
  files['handoff.json'] = json({
    version: 1,
    sourceHash,
    objects: layers,
    warnings: shapes.warnings,
    formats: {
      drawio: {
        ...native,
        projection: 'plan only',
        reference: 'Root object isoSource and isoSha256 identify the exported revision.',
      },
      excalidraw: { ...native, groups: 'shared parent IDs' },
      figma: staticView,
      svg: staticView,
      html: staticView,
      ...(before
        ? {
            motion: { ...staticView, animation: 'revision playback' },
            html: { ...staticView, animation: 'revision playback' },
          }
        : {}),
    },
  })
  files['index.html'] =
    `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Diagram review</title>
 <style>body{max-width:1260px;margin:3vw auto;padding:18px;font:16px/1.5 system-ui;color:#183044;background:#fafafa}main{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(440px,100%),1fr));gap:22px}img{width:100%;aspect-ratio:1.3;object-fit:contain;background:#f4f5f2}figure{margin:0}a{color:#11585f}nav{display:flex;flex-wrap:wrap;gap:20px;margin:16px 0}h1{letter-spacing:-.035em}</style>
 <h1>Diagram review</h1><nav>${before ? '<a href="player.html">Play the change →</a>' : ''}<a href="project.isotopo.json" download>Editable project ↓</a><a href="plan.drawio" download>draw.io ↓</a><a href="plan.excalidraw" download>Excalidraw ↓</a><a href="handoff.json">Export details</a></nav>
 <p>Use the project in Studio to change both views. Edits in draw.io and Excalidraw stay in separate copies.</p>
 <main>${graphics.map((file, i) => `<figure><h2>${['Plan', 'Isometric', 'Before', 'After'][i]}</h2><a href="${file}"><img src="${file}" alt="${['Plan view', 'Isometric view', 'Previous revision', 'Current revision'][i]}"></a></figure>`).join('')}</main></html>`
  return files
}
export async function writeBundle(dir, source, base) {
  const engine = await createNativeEngine({ binary: process.env.ISOTOPO_BINARY })
  try {
    const files = await bundle(
      engine,
      await readFile(source, 'utf8'),
      base ? await readFile(base, 'utf8') : undefined,
    )
    await mkdir(dir, { mode: 0o700 })
    for (const [file, body] of Object.entries(files))
      await writeFile(join(dir, file), body, { mode: 0o600, flag: 'wx' })
  } finally {
    engine.dispose()
  }
}
