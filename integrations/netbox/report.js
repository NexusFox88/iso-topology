// Offline handoff. Use only local, fixed asset names and escape all inventory values.
const text = (value) =>
  String(value ?? '')
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
export function reportPage(data, changes, views, ticket) {
  const names = new Map([...data.devices, ...data.vlans].map((node) => [node.key, node.label]))
  const ports = new Map(data.devices.flatMap((d) => d.interfaces.map((i) => [i.id, i.name])))
  function endpoint(key, id) {
    return text(names.get(key)) + (id ? ' / ' + text(ports.get(id)) + ' (#' + id + ')' : '')
  }
  function row(link) {
    const cable = link.id !== undefined
    const a = cable ? link.interfaces[0] : undefined,
      b = cable ? link.interfaces[1] : undefined
    return `<tr><th>${text(cable ? link.label : link.key)}</th><td>${endpoint(link.from, a)}</td><td>${endpoint(link.to, b)}</td><td>${cable ? 'Cable #' + link.id : link.interfaces.map((i) => text(ports.get(i.id)) + ' · ' + i.mode + ' #' + i.id).join('<br>')}</td></tr>`
  }
  function section(layer, title, note) {
    const rows = data[layer]
    const images = ['top', 'iso']
      .map((view) => {
        const file = layer + '-' + view + '.svg'
        const name = view === 'top' ? 'Plan' : 'Isometric'
        return `<figure><a href="./${file}" aria-label="Enlarge ${title}, ${name}"><img alt="${title}, ${name}" src="./${file}"></a><figcaption><a download href="./${file}">${name} SVG ↓</a></figcaption></figure>`
      })
      .join('')
    const issues = ['iso', 'top'].flatMap((v) =>
      views[layer + '-' + v + '.svg'].issues.map((i) => v + ' · ' + text(i.message)),
    )
    return `<section><header><h2>${title}</h2><a download href="./${layer}.isotopo.json">Editable project ↓</a></header><p>${note}</p><div class="views">${images}</div>
   ${issues.map((issue) => '<p>' + issue + '</p>').join('')}
   ${rows.length ? '<details open><summary>' + rows.length + ' records</summary><table><thead><tr><th>Record</th><th>Endpoint</th><th>Peer or VLAN</th><th>Source</th></tr></thead><tbody>' + rows.map(row).join('') + '</tbody></table></details>' : '<p>No explicit connections in this scope.</p>'}</section>`
  }
  const changesList = changes.map((item) => {
    const name = text(item.after.key)
    if (item.kind !== 'physical' || !item.before) return text(item.change) + ' · ' + name
    const pair = (l) => endpoint(l.from, l.interfaces[0]) + ' ↔ ' + endpoint(l.to, l.interfaces[1])
    return text(item.after.label) + ' · ' + pair(item.before) + ' → ' + pair(item.after)
  })
  const sites = [...new Set(data.devices.map((d) => d.site?.name).filter(Boolean))]
  return `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
 <meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src 'self' file:; style-src 'unsafe-inline'; base-uri 'none'">
 <title>Network inventory · ${text(sites.join(', '))}</title>
 <style>
 *{box-sizing:border-box}body{margin:0 auto;max-width:1360px;padding:3vw 4vw 6vw;color:#182e40;background:#fff;font:16px/1.55 system-ui,sans-serif;overflow-wrap:anywhere}
 header,.views{display:flex;align-items:center;gap:18px;justify-content:space-between;flex-wrap:wrap}header{gap:8px}
 h1,h2{margin:0;line-height:1.2;letter-spacing:-.035em}h1{font-size:clamp(25px,3vw,44px);font-weight:640}h2{font-size:24px}a{color:#085d71;text-decoration:none;font-weight:550}
 a:hover{color:#0c3d43}figure a:first-child{display:block;cursor:zoom-in}p{margin:8px 0 16px}section{border-top:1px solid #cad4da;margin-top:28px;padding-top:22px}figure{flex:1;margin:0;min-width:0}img{width:100%;height:auto;aspect-ratio:1.68;object-fit:contain;display:block;background:#f4f6f5}section+section img{background:#f6f5fb}
 summary{cursor:pointer;font-weight:600}figcaption,details{margin-top:12px}table{width:100%;border-collapse:collapse;text-align:left;font-size:14px}th,td{padding:9px 8px;border-bottom:1px solid #d5dce1}
 @media(max-width:720px){.views{display:block}figure{margin:20px 0}body{padding:24px 16px}table{font-size:12px;table-layout:fixed}td,th{padding:6px 3px}}
 body{overflow-wrap:anywhere}
 @media(prefers-color-scheme:dark){body{color:#f2f6fc;background:#131c29}a{color:#8be6d8}p,figcaption,summary{color:#c4d3e3}th,td{border-color:#34465b}}
 @media print{body{color:#172b3a;background:white;padding:0}section{break-before:page}tr{break-inside:avoid}a{color:inherit}p,summary,figcaption{color:inherit}}
 </style><main><header><h1>${text(sites.join(', ') || 'Network')} / ${data.devices.length} devices</h1><a href="./inventory.json" download>Inventory ↓</a></header>
 <p>${ticket ? text(ticket.label) + ' matches the requested inventory change. ' : ''}Site verification pending. <a href="./cables.drawio" download>Open the port list in draw.io ↓</a></p>
 ${changesList.length ? '<p>' + changesList.join('<br>') + '</p>' : ''}
 ${data.warnings.length ? '<details open><summary>Check source records</summary>' + data.warnings.map((n) => '<p>' + text(n) + '</p>').join('') + '</details>' : ''}
 ${section('physical', 'Physical cabling', 'Solid lines connect two recorded interface IDs. Check the port names below before moving a cable.')}
 ${section('logical', 'VLAN membership', 'Dashed lines show explicit interface assignments. A device without a line has no mapped VLAN here.')}
 <p><a href="./changes.json" download>Changes ↓</a> · <a href="./views.json" download>View sources ↓</a></p></main></html>`
}
