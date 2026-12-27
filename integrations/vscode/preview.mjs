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
#edit{margin-left:auto;font-weight:600;color:var(--vscode-button-foreground);background:var(--vscode-button-background);padding:5px 12px}
#edit:hover{background:var(--vscode-button-hoverBackground)}
#fit{color:var(--vscode-descriptionForeground);font-size:12px}
${exportStyle}
#locate{margin-left:6px}
@media(max-width:600px){header,footer{padding:6px;gap:2px}button{padding:4px 6px}#locate{margin:0;max-width:125px}}
@media(max-width:520px){#locate{order:2;margin-top:3px}#source{order:3}#edit{order:1}footer span{width:100%}#head{margin-right:auto}}
@media(max-width:355px){header svg{display:none}#edit{padding:4px 6px}}
main{display:flex;overflow:auto;min-height:0;padding:10px}img{margin:auto;max-height:100%;max-width:100%;object-fit:contain}
aside{padding:10px 14px;overflow:auto;max-height:25vh;border-top:1px solid var(--vscode-panel-border);white-space:pre-wrap;overflow-wrap:anywhere;font:12px/1.6 var(--vscode-editor-font-family)}aside[data-state="pass"]{color:var(--vscode-testing-iconPassed)}aside[data-state="violation"]{color:var(--vscode-editorWarning-foreground)}#message{padding:16px;line-height:1.6;overflow-wrap:anywhere;margin:auto}
</style></head><body>
<header>
<button id="iso" aria-pressed="true" title="Show depth and layers">${icon('M12 2 22 7.5V17L12 22 2 17V7.5Z M2 7.5 12 13 22 7.5 M12 13V22')}Isometric</button>
<button id="top" aria-pressed="false" title="Trace connections from above">${icon('M3 3H10V10H3Z M14 14H21V21H14Z M6.5 10V17.5H14 M10 6.5H17.5V14')}Plan</button>
<button id="fit" aria-label="Toggle actual size" title="Toggle actual size and fit to window" disabled>1:1</button>
<select aria-label="Go to node in source" id="locate" hidden></select>
<button id="source" hidden>Source</button>
<button id="edit" hidden title="Rename a device, move it or reconnect a line in VS Code">${icon('M4 16L16 4L20 8L8 20H4Z M13 7L17 11')}Edit diagram</button>
</header>
<main><p id="message">Opening local project…</p><img hidden alt="Architecture diagram"></main>
<aside aria-live="polite" hidden></aside>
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
locate.onchange=()=>api.postMessage({action:'locate',id:locate.value})
const img=$('img')
let fit=true,revision
$('#png').onclick=async()=>{
 const captured=revision
 try{
  const image=await (${pngData})(img)
  if(captured===revision)api.postMessage({action:'png',revision,image})
 }catch{if(captured===revision&&!$('#options').disabled)exportsMenu.recover()}
}
$('#fit').onclick=()=>{
 fit=!fit;img.style.maxWidth=img.style.maxHeight=fit?'100%':'none'
 img.style.flexShrink=fit?'1':'0'
 $('#fit').textContent=fit?'1:1':'Fit'
}
window.addEventListener('message',({data})=>{
 if(data.selection!==undefined){locate.value=data.selection;return}
 const info=$('aside')
 if(data.review!==undefined){
   if(data.revision!==revision)return
   info.hidden=!data.review
   info.textContent=data.review
   info.dataset.state=data.verdict||''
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
 if(data.sourceLabel){$('#source').textContent=data.sourceLabel;$('#source').hidden=false}
 if(data.nodes){
   const old=locate.value
   locate.replaceChildren(new Option('Go to node…',''))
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
 if(data.busy)return
 img.hidden=!data.image
 $('#message').hidden=!!data.image
 $('#message').textContent=data.error||''
 if(data.image){img.src='data:image/svg+xml;base64,'+data.image;img.alt=data.alt}
 else img.removeAttribute('src')
})
post('ready')
</script></body></html>`
}
