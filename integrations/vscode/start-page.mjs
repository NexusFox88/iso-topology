import light from '../../docs/assets/wordmark-light.svg'
import dark from '../../docs/assets/wordmark-dark.svg'
import office from '../../docs/assets/office-network/office-network.png'
import agent from '../../docs/assets/plates/langchain.png'
import pipeline from '../../docs/assets/plates/data-pipeline.png'
import ingress from '../../docs/assets/plates/aws-ingress.png'
import { brandStyle } from './brand.mjs'

// Show the published examples on first paint, before the native renderer starts.
const covers = {
  'office-network': [office, '#f4f5f2'],
  'agent-loop': [agent, '#040a14'],
  'data-pipeline': [pipeline, '#192420'],
  'cloud-ingress': [ingress, '#f8f8f7'],
}

const icon = (path) => `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="${path}"/></svg>`
export function startPage(nonce, templates, resume, prompt) {
  return `<!doctype html><html lang="en"><head>
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src data:; style-src 'unsafe-inline'; script-src 'nonce-${nonce}'">
<style>
${brandStyle}
:root{--line:color-mix(in srgb,currentColor 17%,transparent);--dim:var(--vscode-descriptionForeground)}
*{box-sizing:border-box}
body{margin:0;padding:clamp(18px,4vh,64px) clamp(16px,5vw,90px);font:var(--vscode-font-size)/1.5 var(--vscode-font-family);color:var(--vscode-foreground)}
main{max-width:970px;margin:auto}
header,nav,button,.row,form{display:flex;align-items:center;gap:8px}
header{margin-bottom:20px;font-size:15px;font-weight:600;letter-spacing:-.3px}
header img{width:154px;height:auto;display:block}
header .dark-mark,body:is(.vscode-dark,.vscode-high-contrast) .light-mark{display:none}
body:is(.vscode-dark,.vscode-high-contrast) .dark-mark{display:block}
svg{width:17px;height:17px;fill:none;stroke:currentColor;stroke-width:1.65;stroke-linejoin:round;stroke-linecap:round;flex:none}
button,input{font:inherit;color:inherit;border:0;background:transparent;padding:8px 11px}
button{cursor:pointer;font-weight:500;text-align:left}
button:hover{background:var(--vscode-toolbar-hoverBackground)}
button:focus-visible,input:focus-visible{outline:2px solid var(--iso-focus);outline-offset:2px}
h1{font-size:clamp(23px,3vw,30px);line-height:1.2;letter-spacing:-.8px;font-weight:600;margin:0}
h2{font-size:15px;margin:0;font-weight:600}
nav{margin:17px 0 0;flex-wrap:wrap;gap:6px}
section{margin:19px 0 0;border-block:1px solid var(--line);padding:18px 0 0;border-bottom:0}
.row{justify-content:space-between;flex-wrap:wrap;margin-bottom:16px}
p{margin:0;color:var(--dim)}
#examples{display:grid;grid-template-columns:1fr 1fr;gap:20px 24px}
.sample{display:grid;grid-template-columns:1fr;gap:0;padding:0;min-width:0}
.sample:hover{background:none;color:var(--iso-brand)}
.sample:hover img{outline:2px solid var(--iso-brand);outline-offset:2px}
.sample img{width:100%;display:block;object-fit:contain;height:clamp(122px,21vh,222px);background:var(--vscode-editorWidget-background);padding:6px}
b{margin-top:8px;font-size:14px;font-weight:600;display:flex;align-items:center;gap:8px}
b svg{margin-left:auto;opacity:.7}small{color:var(--dim);font-size:13px;font-weight:400}
.primary,.primary:hover{background:var(--iso-brand);color:var(--iso-on-brand);padding:7px 15px}
.primary:hover{background:var(--iso-hover)}
input,pre{background:var(--vscode-input-background);color:var(--vscode-input-foreground);border:1px solid var(--line)}
input{min-width:120px;flex:1}form{flex-wrap:wrap;margin-top:14px}pre{white-space:pre-wrap;padding:14px;line-height:1.55;user-select:text}
[hidden],:empty[role=status]{display:none}
[role=status]{color:var(--vscode-errorForeground);margin-top:10px}
@media(max-width:620px){#examples{grid-template-columns:1fr}header{margin-bottom:14px}section{margin:14px 0;padding:16px 0}.row{gap:3px}nav{margin-top:12px}.sample img{height:clamp(130px,45vw,220px)}}
</style></head><body><main>
<header><img class="light-mark" src="data:image/svg+xml;base64,${light}" alt="iso-topology"><img class="dark-mark" src="data:image/svg+xml;base64,${dark}" alt="iso-topology"></header>
<h1>Start a diagram</h1>
<nav><button id="resume" class="primary" ${resume ? '' : 'hidden'}>Resume draft</button>
<button id="new" class="${resume ? '' : 'primary'}">${icon('M12 4v16M4 12h16')}New diagram</button>
<button id="open">${icon('M3 18V5h7l2 2h9v3M3 19l3-9h16l-3 9Z')}Open project…</button>
<button id="agent">${icon('M4 5h16v12H10l-5 4v-4H4ZM8 9l2 2-2 2m5 0h3')}Use my agent</button></nav>
<form hidden><label for="name">First node</label><input id="name" placeholder="e.g. Web app" required maxlength="60"><button class="primary">Create diagram</button></form>
<div id="instructions" hidden><pre>${prompt}</pre><button class="primary" id="copy">Copy for your coding agent</button></div>
<p role="status"></p>
<section><div class="row"><h2>Try an example</h2><p>Try an edit before saving a file.</p></div>
<div id="examples">${templates.map((t) => `<button class="sample" id="${t.id}"><img src="data:image/png;base64,${covers[t.id][0]}" style="background-color:${covers[t.id][1]}" alt=""><b>${t.title}${icon('M4 12h16m-6-6 6 6-6 6')}</b><small>${t.hint}</small></button>`).join('')}</div></section>
</main><script nonce="${nonce}">
const api=acquireVsCodeApi(),$=s=>document.querySelector(s)
const post=(action,data={})=>{ $('[role=status]').textContent='';api.postMessage({action,...data}) }
for (const button of document.querySelectorAll('.sample')) button.onclick=()=>post('try',{id:button.id})
for (const name of ['open','resume','copy']) $('#'+name).onclick=()=>post(name)
$('#new').onclick=()=>{ $('#instructions').hidden=true;$('form').hidden=!$('form').hidden;$('#name').focus() }
$('form').onsubmit=e=>{e.preventDefault();post('blank',{label:$('#name').value})}
$('#agent').onclick=()=>{$('form').hidden=true;$('#instructions').hidden=!$('#instructions').hidden}
window.addEventListener('message',({data})=>{
 if(data.error)$('[role=status]').textContent=data.error
 if('resume' in data){$('#resume').hidden=!data.resume;$('#new').classList.toggle('primary',!data.resume)}
 if(data.copied)$('#copy').textContent='Copied · Paste into your coding agent'
})
</script></body></html>`
}
