export const esc = (x) =>
  String(x)
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
export function page({ title, intro, summary = [], pages, warnings = [], more = '' }) {
  return `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
 <meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src 'self' file:; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'">
 <title>${esc(title)}</title>
 <style>
 :root{color-scheme:light dark;--bg:#fff;--ink:#142339;--sub:#495a71;--line:#ccd4de;--accent:#03685d}
 @media(prefers-color-scheme:dark){:root{--bg:#121821;--ink:#edf4fb;--sub:#b6c2d0;--line:#3e4755;--accent:#65e4c6}}
 *{box-sizing:border-box}body{max-width:1220px;margin:auto;padding:clamp(17px,4vw,60px);font:16px/1.55 system-ui,sans-serif;background:var(--bg);color:var(--ink);overflow-wrap:anywhere}
 p,small{color:var(--sub)}small{display:block;font:13px/1.55 ui-monospace,monospace;white-space:pre-wrap}
 h1,h2{letter-spacing:-.035em;line-height:1.15;margin:0 0 16px}h1{font-size:clamp(29px,4vw,46px)}
 a{color:var(--accent);text-underline-offset:4px}a:focus-visible,summary:focus-visible{outline:2px solid currentColor;outline-offset:4px}
 nav{display:flex;gap:8px 21px;flex-wrap:wrap;margin:15px 0;font-size:14px}
 section,details{margin:32px 0 0;padding-top:24px;border-top:1px solid var(--line)}
 article{display:grid;grid-template-columns:minmax(0,1.35fr) minmax(0,1fr);gap:28px}
 img{width:100%;display:block;background:#fafbfd}
 ol{padding:0;list-style:none;margin:0}li{padding:10px 0;border-bottom:1px solid var(--line);break-inside:avoid}
 b{color:var(--accent);font-weight:600}summary{cursor:pointer}header p{max-width:76ch}strong{white-space:pre-line}
 @media(max-width:840px){article{display:block}}
 @media print{body{padding:0;font-size:11pt;--bg:white;--ink:black;--accent:#044a45;--sub:#1c2836}article{display:block}img{max-height:10cm;object-fit:contain}nav{display:none}section{break-before:page}}
 </style><header id="start"><h1>${esc(title)}</h1><p>${esc(intro)}</p>${summary.map((x) => `<div>${esc(x)}</div>`).join('')}
 <nav><a href="evidence.json">Evidence JSON</a>${pages.map(({ key, title }, i) => `<a href="#${key}">${esc(title)} · ${i + 1}</a>`).join('')}</nav></header>
 ${warnings.length ? `<details open><summary>Check these references (${warnings.length})</summary>${warnings.map((t) => `<p>${esc(t)}</p>`).join('')}</details>` : ''}
 ${pages
   .map(
     ({
       title,
       key,
       hint,
       rows,
       projection,
       isoOnly,
     }) => `<section id="${key}"><h2>${esc(title)}</h2><p>${esc(hint)}</p>
 <article><div><a href="${key}-${projection}.svg"><img src="${key}-${projection}.svg" alt="Enlarge ${esc(title)}. Full labels follow."></a>
 <nav>${isoOnly ? '' : `<a href="${key}-top.svg">Plan SVG</a>`}<a href="${key}-iso.svg">Isometric SVG</a><a href="${key}.isotopo.json" download>Studio project</a></nav></div>
 <ol>${rows.map((r) => `<li id="${r.id}"><b>${esc(r.tag)}</b><br><strong>${esc(r.fullFrom ?? r.from)} ${r.undirected ? '—' : '→'} ${esc(r.fullTo ?? r.to)}</strong><small>${esc(r.note)}</small></li>`).join('')}</ol></article>
 <nav><a href="#start">Back to index</a></nav></section>`,
   )
   .join('')}${more}</html>`
}
