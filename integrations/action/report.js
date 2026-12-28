import { createHash } from 'node:crypto'

const escape = (s) =>
  String(s).replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;')
const title = (v) => (v.status === 'pass' ? 'Checks passed' : 'Changes required')

function edgeLabel(scene, from, to) {
  const matches = scene.filter((e) => e.fromRef === from && e.toRef === to)
  return matches.length === 1 ? matches[0].label : ''
}

// Explain a single, unambiguous substitution in the offline report. Never
// interpolate proposed identifiers into a CI log or the machine verdict.
function portCorrection(edge, required) {
  if (required?.length !== 1 || !required[0]) return
  const { from, to } = required[0]
  if (![edge.from, edge.to, from, to].every(
    (id) => typeof id === 'string' && /^[a-zA-Z0-9_.-]{1,96}$/.test(id),
  )) return
  if (edge.from !== from && edge.to === to)
    return `Move the source from ${edge.from} to ${from}. Keep the destination at ${to}.`
  if (edge.to !== to && edge.from === from)
    return `Move the destination from ${edge.to} to ${to}. Keep the source at ${from}.`
}

export function displayVerdict(verdict, report, scene, labels = [], required = []) {
  const proposed = report.connections.added
  if (proposed?.length !== 1) return verdict
  const rule = 'Policy failed: connections.add'
  if (verdict.problems.includes(rule)) {
    const correction = portCorrection(proposed[0], required)
    if (correction)
      verdict = { ...verdict, problems: verdict.problems.map((p) => p === rule ? correction : p) }
  }
  if (labels.length !== 1) return verdict
  const { from, to } = proposed[0]
  const label = edgeLabel(scene, from, to)
  const problem = 'Expected exactly one label: ' + labels[0]
  if (
    !verdict.problems.includes(problem) ||
    !label ||
    label === labels[0] ||
    !/^[\p{L}\p{N} ·._-]{1,80}$/u.test(label)
  )
    return verdict
  return {
    ...verdict,
    problems: [
      'Proposed label “' + label + '”. Required label “' + labels[0] + '”.',
      ...verdict.problems.filter((p) => p !== problem),
    ],
  }
}

// The standalone CLI replay has no knowledge of additional rules such as a
// required jack label. Carry the complete host verdict into its presentation.
export function reviewReplay(files, verdict) {
  const manifest = JSON.parse(files['manifest.json'])
  const previous = manifest.timeline.summary
  const summary = [
    title(verdict) + '.',
    ...verdict.problems.map((p) => (p.endsWith('.') ? p : p + '.')),
    verdict.unchanged + ' unchanged routes.',
    verdict.moved + ' moved devices.',
  ].join(' ')
  // Only the generated description changes. Keep all diagram labels, timing
  // and scripts intact, even if a label repeats the original description.
  const describe = (source, tag) => {
    const markup = `<${tag}>${escape(previous)}</${tag}>`
    if (!source.includes(markup)) throw Error('Unexpected change replay format.')
    return source.replace(markup, () => `<${tag}>${escape(summary)}</${tag}>`)
  }
  const output = {
    'player.html': describe(describe(files['player.html'], 'p'), 'desc'),
    'diagram.motion.svg': describe(files['diagram.motion.svg'], 'desc'),
    'steps.txt': files['steps.txt'].replace(previous, () => summary),
  }
  manifest.timeline.summary = summary
  // Only these replay files ship with the review. The source stays private.
  manifest.files = Object.fromEntries(
    Object.entries(output).map(([key, value]) => [
      key,
      createHash('sha256').update(value).digest('hex'),
    ]),
  )
  return { ...output, 'manifest.json': JSON.stringify(manifest, null, 2) + '\n' }
}

function connections(edges, scene) {
  return edges.map(({ from, to }) => {
    const label = edgeLabel(scene, from, to)
    return `<li><bdi>${escape(from)}</bdi> → <bdi>${escape(to)}</bdi>${
      label ? '　<strong><bdi>' + escape(label) + '</bdi></strong>' : ''
    }</li>`
  }).join('')
}

export function reviewPage(verdict, report, scenes, replay, revisions = null) {
  function figure(view, heading, side) {
    const original = side === 'before'
    const edges = original ? report.connections.removed : report.connections.added
    const file = side + '-' + view + '.svg'
    const caption = original ? 'Original' : 'Proposed'
    const revision = revisions && (original ? revisions.base : revisions.head)
    const hash = revision ? ' · ' + escape(revision.slice(0, 8)) : ''
    const legend = view === 'top' && edges?.length ? connections(edges, scenes[side]) : ''
    return `<figure><a href="${file}">${caption}${hash} ↗
<img alt="${heading}, ${caption}" src="${file}"></a>
${legend ? '<figcaption><ul>' + legend + '</ul></figcaption>' : ''}</figure>`
  }
  const pair = (view, heading) => `<section>
<h2>${heading}</h2><div class="pair">${figure(view, heading, 'before')}${figure(view, heading, 'after')}</div></section>`
  const problems = verdict.problems.map((v) => '<li>' + escape(v) + '</li>').join('')
  return `<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src 'self' file:; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'">
<title>${title(verdict)} · Diagram review</title>
<style>
*{box-sizing:border-box}
body{--ink:#17292f;--muted:#4e6069;--paper:#f9f9f7;--rule:#cdd4d4;--ok:#12604f;--error:#ab3513;
background:var(--paper);color:var(--ink);margin:auto;max-width:1400px;padding:clamp(16px,4vw,54px);
font:16px/1.5 "Avenir Next","Segoe UI",sans-serif;overflow-wrap:anywhere}
header,footer{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap;
color:var(--muted);padding-block:10px;border-block:1px solid var(--rule)}
header,footer,figcaption{font:14px/1.55 "SFMono-Regular",Consolas,monospace}
h1{margin:28px 0 6px;letter-spacing:-.04em;font-size:clamp(28px,4vw,46px);line-height:1.15;color:var(--ok)}
.failed h1,.failed figure+figure strong{color:var(--error)}
p{margin:8px 0 16px;font-variant-numeric:tabular-nums}
h2{font-size:21px;letter-spacing:-.025em;margin:0 0 10px}
a{color:inherit;text-underline-offset:.23em}
a:hover,figure a:hover{color:var(--ok);text-decoration:underline}
:focus-visible{outline:2px solid currentColor;outline-offset:4px}
ul{padding-left:1.2em;margin:6px 0}
section{padding:22px 0;border-top:1px solid var(--rule)}
.pair{display:grid;grid-template-columns:1fr 1fr;gap:clamp(16px,2vw,32px);align-items:start}
figure{margin:0;min-width:0}
figure a{display:block;text-decoration:none;color:var(--muted);font-weight:600}
img{width:100%;display:block;height:clamp(240px,32vw,460px);margin-top:6px;object-fit:contain;background:#f4f5f2;border:1px solid var(--rule)}
figcaption ul{list-style:none;padding:0;margin-top:12px}
@media(max-width:720px){.pair{grid-template-columns:1fr}img{height:auto;max-height:70vh}header a,footer a{padding:8px 0}}
@media(prefers-color-scheme:dark){body{--ink:#f0f0ec;--muted:#b3b8bf;--paper:#16181b;--rule:#44484d;--ok:#84d9bd;--error:#ff9a72}}
@media print{section,figure{break-inside:avoid}img{height:auto}}
</style>
<main class="${verdict.status === 'pass' ? 'passed' : 'failed'}">
<header>iso-topology / Diagram review ${replay ? '<a href="player.html">Replay the change →</a>' : ''}</header>
<h1>${title(verdict)}</h1>
${problems ? '<ul>' + problems + '</ul>' : ''}
<p>${verdict.removed} removed · ${verdict.added} added · ${verdict.unchanged} unchanged routes · ${verdict.moved} moved devices</p>
${pair('top', 'Plan')}${pair('iso', 'Isometric')}
<footer><a href="result.json">Review decision</a><a href="verification.json">Topology checks</a>${
  revisions ? '<a href="receipt.json">Commit details</a>' : ''
}</footer>
</main></html>`
}
