// Run with the absolute path to a separately checked-out upstream lib/index.mjs.
// This recipe is authored for iso-topology; no upstream implementation is copied.
import { readFile, writeFile } from 'node:fs/promises';
import { pathToFileURL } from 'node:url';
const { exportMesh } = await import(pathToFileURL(process.argv[2]));
const recipe = `
body = box(4, 2.4, 0.8, z0=0)
  | cut(cyl(0.45, 2, z0=-0.5))
  | mat("slate", color=(0.35, 0.42, 0.5), metallic=0.15, roughness=0.65)
indicator = cyl(0.16, 0.12, z0=0.8)
  | move(1.3, 0.65, 0)
  | mat("ceramic", color=(0.8, 0.58, 0.25), metallic=0, roughness=0.8)
`;
const data = await exportMesh(recipe, 'glb', { scene: true, strict: true });
await writeFile(new URL('device.glb', import.meta.url), data);
await writeFile(new URL('device.pipe', import.meta.url), recipe.trim()+'\n');
console.log(JSON.stringify({bytes: data.length}));

const blades = await readFile(new URL('../../development/visual-benchmarks/data-ai/recipes/prefill-blades.pipe', import.meta.url), 'utf8');
const bladesData = await exportMesh(blades, 'glb', { scene: true, strict: true });
await writeFile(new URL('prefill-blades.glb', import.meta.url), bladesData);
console.log(JSON.stringify({prefillBladesBytes: bladesData.length}));
