import { readFile } from 'node:fs/promises'
import { join } from 'node:path'
import { isDeepStrictEqual as same } from 'node:util'

// Called only after the exact Office patch, including the label and saved layout, passes.
export async function officeViews(call, { project, scratch, hasIsometric, candidate, baseline }) {
  async function draw(dsl, directory) {
    const report = await call('iso_design', {
      dsl,
      format: project.format,
      previous: project.layout_state,
      output_dir: directory,
    })
    if (report.defects?.length || report.issues?.length || !same(report.layout_state, project.layout_state))
      throw Error('The review view changed the layout or reported a problem.')
  }
  if (!hasIsometric) await draw(project.source, scratch)
  // Only the disposable rendering input overrides the projection.
  const plan = join(scratch, 'plan')
  if (!project.source.startsWith('canvas:\n')) throw Error('Unexpected Office canvas.')
  await draw(project.source.replace(/^canvas:\n/, 'canvas:\n  projection: top\n'), plan)
  const iso = await readFile(join(scratch, 'topology.svg'), 'utf8')
  const top = await readFile(join(plan, 'topology.svg'), 'utf8')
  if (!iso.startsWith('<svg ') || !top.startsWith('<svg ') || iso === top)
    throw Error('Both review views are required.')
  // Explicit opt-in via the workspace file. Never change the user's default editor.
  const workspace = {
    folders: [{ path: '.' }],
    settings: { 'workbench.editorAssociations': { 'candidate.isotopo.json': 'isoTopology.visual' } },
  }
  return {
    'plan.svg': top,
    'isometric.svg': iso,
    'review.html': page(Buffer.from(candidate).toString('base64')),
    'Office.code-workspace': JSON.stringify(workspace, null, 2) + '\n',
    'before.isotopo.json': baseline,
  }
}

// No script, network requests, raw project interpolation or dependency on the editor.
const page = (download) => `<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src 'self' data:; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'">
<title>Review C17 · Office network</title>
<style>
*{box-sizing:border-box}
body{margin:0;background:#f4f5f2;color:#162738;font:16px/1.55 system-ui,sans-serif}
main{max-width:1350px;margin:auto;padding:20px clamp(18px,4vw,60px)}
header,footer,section,nav{display:flex;align-items:center;flex-wrap:wrap;gap:10px 24px}
header,footer{justify-content:space-between;padding:12px 0;font-size:14px}
header{border-bottom:1px solid #c1c9cc}footer{border-top:1px solid #c1c9cc}
h1{font-size:clamp(23px,3.1vw,39px);letter-spacing:-.036em;line-height:1.18;margin:0}
p{margin:6px 0 0;color:#41515e}section{justify-content:space-between;padding:26px 0}
a{color:#145b92;text-underline-offset:4px;text-decoration-thickness:1px}
a:focus-visible{outline:3px solid #196db4;outline-offset:3px}
section a{display:inline-block;padding:10px 17px;background:#17314b;color:white;text-decoration:none;font-weight:600}
section a:hover{background:#135d8d}
.views{display:grid;grid-template-columns:2fr 3fr;gap:0 30px}
figure{margin:0;border-top:1px solid #c1c9cc}
figcaption{display:flex;justify-content:space-between;padding:12px 0;gap:10px}
img{display:block;width:100%;height:clamp(300px,34vw,500px);object-fit:contain;margin-bottom:20px}
small{display:block;color:#536370;margin-top:8px}
@media(max-width:760px){.views{display:block}img{height:auto;max-height:480px}section{gap:18px}nav{gap:8px 16px}}
@media print{section a,nav{display:none}.views{display:grid}img{height:260px}main{padding:0}}
</style>
<main><header><strong>Office network &nbsp;/&nbsp; C17</strong><span>Proposed change · Original untouched</span></header>
<section><div><h1>Reconnect Build 02 to Access B</h1>
<p>Access A, jack 08 → Access B, jack 08. Eight routes unchanged. No devices moved.</p></div>
<a href="player.html">Replay the move →</a></section>
<div class="views">
<figure><figcaption><strong>Trace the cable</strong><a href="plan.svg">Plan SVG ↗</a></figcaption>
<img src="plan.svg" alt="The orange C17 cable runs from Access B to Build 02, labelled B08."></figure>
<figure><figcaption><strong>Check the rack layout</strong><a href="isometric.svg">Isometric SVG ↗</a></figcaption>
<img src="isometric.svg" alt="The same devices in their original positions with C17 reconnected."></figure>
</div>
<footer><nav><a href="data:application/octet-stream;base64,${download}" download="candidate.isotopo.json">Download editable project ↓</a><a href="review.json">View checks</a></nav>
<span>Diagram verified · Site checks pending</span></footer>
<small>Open <strong>Office.code-workspace</strong> with the extension installed. Select <strong>candidate.isotopo.json</strong> → <strong>Review changes</strong> and choose <strong>before.isotopo.json</strong> if prompted. These images show the proposal at export.
Confirm the physical jack, VLAN and connectivity on site.</small></main></html>`
