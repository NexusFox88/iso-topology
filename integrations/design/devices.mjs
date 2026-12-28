import { execFileSync } from 'node:child_process'
import { mkdir, rm, writeFile, mkdtemp, readFile } from 'node:fs/promises'
import { resolve, join } from 'node:path'
import { tmpdir } from 'node:os'
import { fileURLToPath } from 'node:url'
import { createNativeEngine } from '../sdk/node.js'

const binary = process.env.ISOTOPO_BINARY || 'isotopo'
if (!process.argv[2]) throw Error('Use devices.mjs NEW_FOLDER')
const dir = resolve(process.argv[2])
const engine = await createNativeEngine({ binary })
const scratch = await mkdtemp(join(tmpdir(), 'isotopo-devices-'))
const input = (path) => fileURLToPath(new URL(path, import.meta.url))
function run(...args) {
  execFileSync(binary, args, { stdio: 'inherit', timeout: 60000 })
}
try {
  await mkdir(dir, { mode: 0o700 })
  for (const [name, base] of [
    ['devices', './devices'],
    ['layers', '../../samples/motion/projects/layers'],
  ]) {
    const project = join(scratch, name, 'project.isotopo.json')
    run('design', input(base + '.yaml'), join(scratch, name))
    const score = input(
      name === 'layers' ? '../../samples/motion/layers.motion.yaml' : './devices.motion.yaml',
    )
    run('motion', 'export', project, score, join(dir, name), '--frames', '800,1750,3400,5200')
    if (name === 'devices') {
      run('motion', 'export', project, score, join(dir, 'plan'), '--projection', 'top')
      const doc = engine.open(await readFile(project, 'utf8'))
      for (const projection of ['top', 'iso']) {
        const { model, connections, issues } = await engine.render(doc, { projection })
        if (issues?.length) throw Error('Resolve device diagnostics before publishing.')
        const objects = model.map(
          ({ id, w, d, ports, selectionRegions, selectionApproximate }) => ({
            id,
            ports,
            selectionRegions,
            selectionApproximate,
            labelArea: { width: w * 0.65, depth: d * 0.42, center: 'top face' },
            outline:
              projection === 'top'
                ? 'footprint'
                : { rack: 'rack', switch: 'rectangle', ingress: 'hexprism' }[id],
            fallback: 'plan/diagram.svg',
          }),
        )
        await writeFile(
          join(dir, projection + '.json'),
          JSON.stringify({ projection, objects, connections }, null, 2),
        )
      }
    }
  }
  await writeFile(
    join(dir, 'index.html'),
    `<!doctype html><html lang="en"><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Follow the rack uplink</title>
 <style>body{font:17px/1.5 system-ui;margin:4% auto;max-width:1160px;padding:16px;color:#142437}main{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(330px,100%),1fr));gap:20px}img{width:100%;aspect-ratio:1;object-fit:contain}a{color:inherit}h1{letter-spacing:-.03em}</style>
 <h1>Follow the rack uplink</h1><p>Start at Edge. The solid line reaches Leaf 01. The dashed link turns twice on its way to Rack 07. Select a drawing for playback or follow the arrows with motion off.</p>
 <main>${[
   ['devices', 'Rack uplink'],
   ['plan', 'Wiring plan'],
   ['layers', 'Separate the layers'],
 ]
   .map(
     ([folder, title]) =>
       `<section><a href="${folder}/player.html"><img src="${folder}/diagram.svg" alt="${title}"><h2>${title} →</h2></a><a href="${folder}/project.isotopo.json" download>Project ↓</a> · <a href="${folder}/story.motion.yaml" download>Motion ↓</a></section>`,
   )
   .join('')}</main></html>`,
  )
} finally {
  engine.dispose()
  await rm(scratch, { recursive: true, force: true })
}
