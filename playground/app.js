import {templates} from './templates.js';
const $=id=>document.getElementById(id),source=$('source');
const params=new URLSearchParams(location.search),requested=params.get('example');
const readmeTask=params.get('task')==='readme';
let exportedSVG=null,exportedSource=null;
let worker,ready=false,serial=0,revision=0,current=null,scene=Object.hasOwn(templates,requested)?requested:'service',timer,deadline,blobURL,history=[];
const actions=['node','label','apply','add','delete','from','to','connect','iso','top'];
function lock(){updateExportProgress();for(const id of actions)$(id).disabled=true;$('download-svg').disabled=true;$('download-source').disabled=true;$('canvas').classList.add('stale');}
function message(text){$('status').textContent=text;}
function boot(){
 worker?.terminate();ready=false;lock();$('retry').hidden=true;message('Loading the local drawing engine…');
 clearTimeout(deadline);deadline=setTimeout(()=>fatal('Loading timed out. Reload the engine to try again.'),45000);
 worker=new Worker(new URL('./worker.js',import.meta.url));
 worker.onerror=()=>fatal('The drawing engine stopped. Your source is still here.');
 worker.onmessage=({data})=>{
  if(data.fatal){fatal(data.fatal);return;}
  if(data.ready){clearTimeout(deadline);ready=true;request();return;}
  if(!current||data.id!==current.id)return;
  clearTimeout(deadline);if(current.revision!==revision||current.source!==source.value)return;
  const result=data.result;
  if(result.error){$('loading').hidden=true;message('Needs attention');$('diagnostics').textContent=[result.error,...(result.issues||[]).map(i=>`${i.path}: ${i.message}`)].join('\n');lock();return;}
  if(result.source!==source.value){history.push(source.value);history=history.slice(-30);source.value=result.source;revision++;}
  const added=result.nodes?.find(n=>!accepted?.nodes?.some(old=>old.id===n.id));
  accepted=result;renderResult(result,current.op==='add'?added?.id:null);
 };
}
let accepted=null;
function fatal(text){worker?.terminate();ready=false;clearTimeout(deadline);lock();$('loading').hidden=true;$('retry').hidden=false;message(text);}
function request(op){
 lock();if(!ready)return;clearTimeout(timer);clearTimeout(deadline);
 const id=++serial;current={id,revision,source:source.value,op:op?.kind};message('Rendering your source…');
 deadline=setTimeout(()=>fatal('This scene took too long. Simplify the source, then reload the engine.'),12000);
 worker.postMessage({id,request:{source:source.value,...(op?{op}: {})}});
}
function renderResult(result,selectID){
 const previous=$('node').value;const nodes=result.nodes||[];
 for(const id of ['node','from','to']){const select=$(id),old=select.value;select.replaceChildren(...nodes.map(n=>{const o=document.createElement('option');o.value=n.id;o.textContent=`${n.label||n.id} · ${n.id}`;return o;}));if(nodes.some(n=>n.id===old))select.value=old;}
 if(selectID)$('node').value=selectID;else if(!previous&&nodes.some(n=>n.id==='api'))$('node').value='api';
 if(nodes.length>1&&$('from').value===$('to').value)$('to').selectedIndex=1;
 updateLabel();
 const next=URL.createObjectURL(new Blob([result.svg],{type:'image/svg+xml'}));$('diagram').src=next;if(blobURL)URL.revokeObjectURL(blobURL);blobURL=next;
 $('diagram').hidden=false;$('loading').hidden=true;$('canvas').classList.remove('stale');
 for(const id of actions)$(id).disabled=false;$('delete').disabled=nodes.length<2;
 $('download-svg').disabled=false;$('download-source').disabled=false;$('undo').disabled=!history.length;
 $('diagnostics').textContent=(result.issues||[]).map(i=>`${i.severity} · ${i.path}: ${i.message}`).join('\n');
 updateExportProgress();
 message(`${nodes.length} components · ${result.issues?.length||0} diagnostics · ready`);
 const top=/projection:\s*top\b/.test(result.source);$('iso').setAttribute('aria-pressed',String(!top));$('top').setAttribute('aria-pressed',String(top));
}
function updateLabel(){$('label').value=accepted?.nodes?.find(n=>n.id===$('node').value)?.label||'';}
function replace(text,{remember=true}={}){if(remember)history.push(source.value);source.value=text;revision++;lock();request();}
function download(name,contents,type){if(!accepted||accepted.source!==source.value||$('canvas').classList.contains('stale'))return;const u=URL.createObjectURL(new Blob([contents],{type}));const a=document.createElement('a');a.href=u;a.download=name;a.click();setTimeout(()=>URL.revokeObjectURL(u),1000);return true;}
source.addEventListener('input',()=>{revision++;lock();message('Source changed — updating preview…');clearTimeout(timer);timer=setTimeout(()=>request(),550);});
$('node').addEventListener('change',updateLabel);
$('rename').addEventListener('submit',e=>{e.preventDefault();request({kind:'set-field',target:'node',id:$('node').value,fields:{label:$('label').value}});});
$('add').onclick=()=>request({kind:'add'});
$('delete').onclick=()=>request({kind:'delete',target:'node',id:$('node').value});
$('connect').onclick=()=>request({kind:'add-edge',fields:{from:$('from').value,to:$('to').value}});
for(const id of ['iso','top'])$(id).onclick=()=>request({kind:'set-field',target:'canvas',fields:{projection:id}});
$('undo').onclick=()=>{const prev=history.pop();if(prev!==undefined)replace(prev,{remember:false});};
$('reset').onclick=()=>{if(source.value===templates[scene].source||confirm('Reset to the example? Download your YAML first if you want to keep these edits.'))replace(templates[scene].source);};
for(const button of document.querySelectorAll('[data-template]'))button.onclick=()=>{if(source.value!==templates[scene].source&&!confirm('Switch example? Download your YAML first to keep your changes.'))return;scene=button.dataset.template;for(const b of document.querySelectorAll('[data-template]'))b.setAttribute('aria-pressed',String(b===button));$('scene-name').textContent=templates[scene].name;replace(templates[scene].source);};
$('download-source').onclick=()=>{if(download('architecture.yaml',accepted?.source,'text/yaml')){exportedSource=accepted.source;updateExportProgress();}};
$('download-svg').onclick=()=>{if(download('architecture.svg',accepted?.svg,'image/svg+xml')){exportedSVG=accepted.source;updateExportProgress();}};
function updateExportProgress(){
 const svg=exportedSVG===source.value,yaml=exportedSource===source.value;
 $('export-status').textContent=svg&&yaml?'SVG and YAML downloads started for this version. Keep both files together.':svg?'SVG download started. Save the YAML too, so you can edit this version later.':yaml?'YAML download started. Download the SVG to use it in your README.':exportedSVG!==null||exportedSource!==null?'Your diagram changed. Export both files again to keep them in sync.':'';
 $('step-edit').dataset.complete=String(Boolean(accepted&&accepted.source===source.value&&source.value!==templates[scene].source));
 $('step-export').dataset.complete=String(svg&&yaml);
}
$('copy-markdown').onclick=async()=>{try{await navigator.clipboard.writeText($('readme-markdown').textContent);$('copy-status').textContent='Copied. Paste it into your root README.md.';}catch{$('copy-status').textContent='Select and copy the Markdown above. Clipboard access is unavailable in this browser.';}};
if(readmeTask){
 document.title='Create a README architecture diagram — iso-topology';
 $('task-title').textContent='Your README deserves a system map.';
 $('task-description').textContent='Start with a small service. Make one edit. Take the SVG and source into your repository.';
 $('readme-task').hidden=false;$('readme-handoff').hidden=false;
 const next=document.querySelector('.intro .next');next.href='#readme-handoff';next.textContent='Add it to your README ↓';
}
$('file').onchange=async e=>{const f=e.target.files[0];if(!f)return;if(f.size>65536){$('diagnostics').textContent='Choose a YAML file smaller than 64 KiB.';return;}replace(await f.text());e.target.value='';};
$('retry').onclick=boot;
source.value=templates[scene].source;$('scene-name').textContent=templates[scene].name;for(const b of document.querySelectorAll('[data-template]'))b.setAttribute('aria-pressed',String(b.dataset.template===scene));boot();
fetch('version.json').then(r=>r.json()).then(v=>{$('version').textContent=`Engine ${v.commit.slice(0,7)} · no model calls`;}).catch(()=>{});
window.addEventListener('beforeunload',e=>{if(source.value!==templates[scene].source){e.preventDefault();e.returnValue='';}});
