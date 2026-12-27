import { bindExportMenu, exportMenu, exportStyle, pngData } from './export-menu.mjs'

function icon(path) {
  return `<svg aria-hidden="true" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linejoin="round"><path d="${path}"/></svg>`
}

export function previewHTML(nonce) {
  return `<!doctype html><html lang="en"><head>
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src data:; style-src 'nonce-${nonce}'; script-src 'nonce-${nonce}';">
<style nonce="${nonce}">
body{margin:0;padding:0;color:var(--vscode-foreground);background:var(--vscode-editor-background);font:var(--vscode-font-size) var(--vscode-font-family);display:grid;grid-template-rows:auto minmax(0,1fr) auto auto;height:100vh}
header,footer{padding:8px 12px;display:flex;align-items:center;flex-wrap:wrap;gap:6px;border-bottom:1px solid var(--vscode-panel-border)}
footer{border:0;border-top:1px solid var(--vscode-panel-border);font-size:12px;color:var(--vscode-descriptionForeground)}
button{font:inherit;padding:5px 9px;border:0;color:inherit;background:transparent;cursor:pointer;border-radius:0}
button:hover{background:var(--vscode-toolbar-hoverBackground)}
button[aria-pressed=true]{background:var(--vscode-toolbar-activeBackground,#879cbf26);font-weight:600;outline:1px solid var(--vscode-contrastActiveBorder,transparent)}
button:focus-visible{outline:1px solid var(--vscode-focusBorder)}button:disabled{opacity:.5}
select{background:var(--vscode-dropdown-background);color:var(--vscode-dropdown-foreground);border:1px solid var(--vscode-dropdown-border,transparent);font:inherit;padding:4px;max-width:155px}
[hidden]{display:none!important}
footer span{margin-right:auto}button{min-height:30px;display:inline-flex;align-items:center;gap:6px;white-space:nowrap}button:disabled{cursor:default}
#edit{font-weight:600;color:var(--vscode-button-foreground);background:var(--vscode-button-background);padding:5px 12px}
#edit:hover{background:var(--vscode-button-hoverBackground)}
#fit{color:var(--vscode-descriptionForeground);font-size:12px}
${exportStyle}
header>div{display:flex;align-items:center;gap:inherit}
#code:not(:has(> :not([hidden]))){display:none}
#code{margin-left:auto}
#sourceHint{font-size:12px;color:var(--vscode-descriptionForeground)}
#code+button{margin-left:6px}
#code:not(:has(> :not([hidden])))+button{margin-left:auto}
@media(max-width:650px){header,footer{padding:6px;gap:2px}button{padding:4px 6px}#locate{max-width:122px}#edit{padding:4px 8px}}
@media(max-width:555px){
 header{justify-content:space-between}
 #code{order:1;flex-basis:100%;padding:4px 2px 0;gap:8px}
 #locate{flex:1;max-width:none;min-width:0}
 footer span{width:100%}#head{margin-right:auto}
}
@media(max-width:365px){header svg{display:none}#edit{padding:4px 6px}#code+button{margin-left:0}footer{font-size:11px}}
main{display:flex;overflow:auto;min-height:0;padding:10px}#canvas{position:relative;margin:auto;width:100%;height:100%;flex:none}
#canvas img{display:block;width:100%;height:100%;object-fit:contain}
#canvas.full,#canvas.full img{width:auto;height:auto}
#targets{position:absolute;inset:0;width:100%;height:100%;fill:transparent}
#targets polygon{cursor:pointer}
#targets polygon:hover{fill:#1582fb30}
#targets path{fill:none;stroke:#0969da;stroke-width:2;pointer-events:none;vector-effect:non-scaling-stroke;filter:drop-shadow(0 0 1px white)}
@media(forced-colors:active){#targets path{stroke:Highlight}}
aside{padding:10px 14px;overflow:auto;max-height:25vh;border-top:1px solid var(--vscode-panel-border);overflow-wrap:anywhere;color:var(--vscode-editor-foreground,var(--vscode-foreground));font-size:13px;line-height:1.55}
aside strong{display:block;font-weight:600}
aside pre{margin:5px 0;white-space:pre-wrap;font:12px/1.6 var(--vscode-editor-font-family,monospace)}
aside p{margin:0;white-space:pre-wrap}
#message{padding:16px;line-height:1.6;overflow-wrap:anywhere;margin:auto}
</style></head><body>
<header>
<div>
<button id="iso" aria-pressed="true" title="Show depth and layers">${icon('M12 2 22 7.5V17L12 22 2 17V7.5Z M2 7.5 12 13 22 7.5 M12 13V22')}Isometric</button>
<button id="top" aria-pressed="false" title="Trace connections from above">${icon('M3 3H10V10H3Z M14 14H21V21H14Z M6.5 10V17.5H14 M10 6.5H17.5V14')}Plan</button>
<button id="fit" aria-label="Toggle actual size" title="Toggle actual size and fit to window" disabled>1:1</button>
</div>
<div id="code">
<select aria-label="Go to node in source" id="locate" hidden></select>
<button id="source" hidden>Source</button>
<span id="sourceHint" role="status" hidden>Save project to open source</span>
</div>
<button id="edit" hidden title="Move or rename a device, or reconnect a cable">${icon('M4 16L16 4L20 8L8 20H4Z M13 7L17 11')}Edit diagram</button>
</header>
<main><p id="message">Opening local project…</p><div id="canvas" hidden><img alt="Architecture diagram"><svg id="targets" aria-hidden="true"></svg></div></main>
<aside aria-label="Git review" aria-live="polite" aria-atomic="true" hidden></aside>
<footer><span aria-live="polite">Waiting for local renderer</span>
<button id="head" hidden title="Compare with the last Git commit">Review changes</button>
<button id="studio" disabled title="Edit the saved file in your browser">Open Studio ↗</button>
${exportMenu}</footer>
<script nonce="${nonce}">
const api=acquireVsCodeApi(), $=s=>document.querySelector(s)
const post=action=>api.postMessage({action})
for(const id of ['iso','top','source','save','head','studio']) $('#'+id).onclick=()=>post(id)
const exportsMenu=(${bindExportMenu})()
$('#edit').onclick=()=>api.postMessage({action:'edit',revision})
const locate=$('#locate')
const targets=$('#targets')
function highlight(id){
 locate.value=id
 targets.querySelector('path')?.remove()
 if(!id)return
 const boxes=Array.from(targets.children).filter(f=>f.dataset.id===id).map(f=>f.getBBox())
 if(!boxes.length)return
 // Frame the whole device without outlining its individual faces or its label.
 const left=Math.min(...boxes.map(b=>b.x)),right=Math.max(...boxes.map(b=>b.x+b.width))
 const top=Math.min(...boxes.map(b=>b.y)),bottom=Math.max(...boxes.map(b=>b.y+b.height))
 const size=Math.min(right-left,bottom-top)
 const pad=size*.018,arm=size*.21
 const corners=document.createElementNS(targets.namespaceURI,'path')
 corners.dataset.id=id
 corners.setAttribute('d',[
  [left-pad,top-pad,arm,arm],[right+pad,top-pad,-arm,arm],
  [left-pad,bottom+pad,arm,-arm],[right+pad,bottom+pad,-arm,-arm]
 ].map(([x,y,u,v])=>'M'+(x+u)+' '+y+'h'+(-u)+'v'+v).join(' '))
 targets.append(corners)
}
function jump(id){
 if(locate.disabled)return
 highlight(id)
 if(id && !sourceLocked)api.postMessage({action:'locate',id,revision})
}
locate.onchange=()=>jump(locate.value)
targets.onclick=event=>{
 const face=event.target.closest('polygon')
 if(face)jump(face.dataset.id)
}
function drawTargets(geometry){
 targets.replaceChildren()
 if(!geometry?.viewBox)return
 targets.setAttribute('viewBox',geometry.viewBox)
 const names=new Map(Array.from(locate.options,item=>[item.value,item.text]))
 for(const {id,points} of geometry.faces){
  if(!id||!names.has(id))continue
  const face=document.createElementNS(targets.namespaceURI,'polygon')
  face.dataset.id=id
  face.setAttribute('points',points)
  const title=document.createElementNS(targets.namespaceURI,'title')
  title.textContent='Show '+names.get(id)+' in source'
  face.append(title)
  targets.append(face)
 }
 highlight(locate.value)
}
const img=$('img')
let fit=true,revision,sourceLocked=false
$('#png').onclick=async()=>{
 const captured=revision
 try{
  const image=await (${pngData})(img)
  if(captured===revision)api.postMessage({action:'png',revision,image})
 }catch{if(captured===revision&&!$('#options').disabled)exportsMenu.recover()}
}
$('#fit').onclick=()=>{
 fit=!fit;$('#canvas').classList.toggle('full',!fit)
 $('#fit').textContent=fit?'1:1':'Fit'
}
window.addEventListener('message',({data})=>{
 if(data.selection!==undefined){
  if(revision===data.revision&&!locate.disabled)highlight(data.selection)
  return
 }
 const info=$('aside')
 if(data.review!==undefined){
   if(data.revision!==revision)return
   info.hidden=!data.review
   info.replaceChildren()
   if(typeof data.review==='string')info.textContent=data.review
   else {
     const {heading,connections,summary}=data.review
     for(const [tag,text] of [['strong',heading],['pre',connections],['p',summary]]){
       if(!text)continue
       const row=document.createElement(tag)
       row.textContent=text
       info.append(row)
     }
   }
   info.scrollTop=0
   $('#head').textContent=data.review?'Close review':'Review changes'
   return
 }
 revision=data.revision
 info.hidden=true
 $('#head').textContent='Review changes'
 $('#head').hidden=$('#edit').hidden=!data.project
 $('#edit').disabled=$('#options').disabled=locate.disabled=!data.image
 if(!data.image)exportsMenu.close()
 $('#png').disabled=$('#head').disabled=$('#studio').disabled=!data.image
 $('footer span').textContent=data.status
 sourceLocked=!!data.sourceLocked
 $('#sourceHint').hidden=!sourceLocked
 $('#source').hidden=!data.sourceLabel||sourceLocked
 if(data.sourceLabel)$('#source').textContent=data.sourceLabel
 locate.setAttribute('aria-label',sourceLocked?'Find device':'Go to node in source')
 if(data.nodes){
   const old=locate.value
   locate.replaceChildren(new Option(sourceLocked?'Find device…':'Find in source…',''))
   const names=data.nodes.map(id=>data.labels?.[id]||id)
   data.nodes.forEach((id,i)=>{
     const label=names[i]
     const item=new Option(names.indexOf(label)===names.lastIndexOf(label)?label:label+' · '+id,id)
     item.title=id
     locate.append(item)
   })
   if(data.nodes.includes(old))locate.value=old
   locate.hidden=!data.nodes.length
 }
 $('#iso').setAttribute('aria-pressed',data.projection==='iso')
 $('#top').setAttribute('aria-pressed',data.projection==='top')
 $('#save').disabled=$('#fit').disabled=!data.image
 if(data.busy){targets.replaceChildren();return}
 $('#canvas').hidden=!data.image
 drawTargets(data.image?data.targets:null)
 $('#message').hidden=!!data.image
 $('#message').textContent=data.error||''
 if(data.image){img.src='data:image/svg+xml;base64,'+data.image;img.alt=data.alt}
 else img.removeAttribute('src')
})
post('ready')
</script></body></html>`
}
