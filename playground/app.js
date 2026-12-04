import {templates} from './templates.js';
const $=id=>document.getElementById(id),source=$('source');
const params=new URLSearchParams(location.search),requested=params.get('example');
const readmeTask=params.get('task')==='readme';
let exportedSVG=null,exportedSource=null,exportedProject=null,initialRevision=null;
function projectRevision(){return JSON.stringify({source:source.value,layout_state:layoutState});}
function hasChanges(){return initialRevision===null?source.value!==templates[scene].source:projectRevision()!==initialRevision;}
function renderedRevision(){return accepted&&accepted.source===source.value&&!$('canvas').classList.contains('stale')?JSON.stringify({source:accepted.source,layout_state:accepted.layout_state}):null;}
let worker,ready=false,serial=0,revision=0,current=null,scene=Object.hasOwn(templates,requested)?requested:'service',timer,deadline,blobURL,history=[],redoHistory=[],layoutState=null;
const actions=['node','label','apply','add','delete','from','to','connect','iso','top','reflow','purpose'];
function lock(){for(const id of actions)$(id).disabled=true;$('download-svg').disabled=true;$('download-source').disabled=true;$('download-project').disabled=true;$('undo').disabled=true;$('redo').disabled=true;$('canvas').classList.add('stale');$('open-svg').removeAttribute('href');$('open-svg').setAttribute('aria-disabled','true');updateExportProgress();}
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
  if(result.error){$('loading').hidden=true;message('Needs attention');$('diagnostics').textContent=[result.error,...(result.issues||[]).map(i=>`${i.path}: ${i.message}`)].join('\n');lock();$('undo').disabled=!history.length&&!(accepted&&accepted.source!==source.value);$('redo').disabled=!redoHistory.length;return;}
  if(!current.history&&accepted&&accepted.source!==result.source){history.push({source:accepted.source,layout_state:accepted.layout_state});history=history.slice(-30);redoHistory=[];}
  if(result.source!==source.value){source.value=result.source;revision++;}
  layoutState=result.layout_state;
  if(initialRevision===null&&source.value===templates[scene].source)initialRevision=projectRevision();
  const added=result.nodes?.find(n=>!accepted?.nodes?.some(old=>old.id===n.id));
  accepted=result;renderResult(result,current.op==='add'?added?.id:null);
 };
}
let accepted=null;
function fatal(text){worker?.terminate();ready=false;clearTimeout(deadline);lock();$('loading').hidden=true;$('retry').hidden=false;message(text);}
function request(op,{reflow=false,purpose,history:restoring=false}={}){
 lock();if(!ready)return;clearTimeout(timer);clearTimeout(deadline);
 const id=++serial;current={id,revision,source:source.value,op:op?.kind,history:restoring};message('Rendering your source…');
 deadline=setTimeout(()=>fatal('This scene took too long. Simplify the source, then reload the engine.'),45000);
 worker.postMessage({id,request:{source:source.value,previous:layoutState,reflow,purpose,...(op?{op}: {})}});
}
function renderResult(result,selectID){
 $('purpose').value=result.layout_state?.purpose||'overview';
 const previous=$('node').value;const nodes=result.nodes||[];
 for(const id of ['node','from','to']){const select=$(id),old=select.value;select.replaceChildren(...nodes.map(n=>{const o=document.createElement('option');o.value=n.id;o.textContent=`${n.label||n.id} · ${n.id}`;return o;}));if(nodes.some(n=>n.id===old))select.value=old;}
 if(selectID)$('node').value=selectID;else if(!previous&&nodes.some(n=>n.id==='api'))$('node').value='api';
 if(nodes.length>1&&$('from').value===$('to').value)$('to').selectedIndex=1;
 updateLabel();
 const next=URL.createObjectURL(new Blob([result.svg],{type:'image/svg+xml'}));$('diagram').src=next;if(blobURL)URL.revokeObjectURL(blobURL);blobURL=next;$('open-svg').href=next;$('open-svg').setAttribute('aria-disabled','false');
 $('diagram').hidden=false;$('loading').hidden=true;$('canvas').classList.remove('stale');
 for(const id of actions)$(id).disabled=false;$('delete').disabled=nodes.length<2;
 $('download-svg').disabled=false;$('download-source').disabled=false;$('download-project').disabled=false;$('undo').disabled=!history.length;$('redo').disabled=!redoHistory.length;
 const notes=(result.issues||[]).map(i=>`${i.severity} · ${i.path}: ${i.message}`);
 const quality=result.report?.readability,display=result.report?.display;
 for(const defect of result.report?.defects||[]){if(['content-fragmentation','content-tower','content-missing','content-weight','content-word-break','composition-aspect'].includes(defect.kind))notes.push(defect.message);if(defect.kind==='connector-space'){const index=Number((defect.location||'').split(':')[1]);notes.push(`Connection ${Number.isFinite(index)?index+1:'—'} has little space before its arrow. View at full size or recompose.`);}}
 if(quality&&(quality.occlusions+quality.body_occlusions+quality.tunnels+quality.overlaps)>0)notes.push('Some content or routes still need attention. Inspect the diagram before exporting.');
 if(display?.recommended_width>$('canvas').clientWidth)notes.push(`Small text: view at approximately ${display.recommended_width}px wide or use a smaller subgraph.`);
 $('diagnostics').textContent=notes.join('\n');
 updateExportProgress();
 message(`${nodes.length} components · ${notes.length} diagnostics · ready`);
 const top=/projection:\s*top\b/.test(result.source);$('iso').setAttribute('aria-pressed',String(!top));$('top').setAttribute('aria-pressed',String(top));
}
function updateLabel(){$('label').value=accepted?.nodes?.find(n=>n.id===$('node').value)?.label||'';}
function replace(text,{remember=true,state=null}={}){if(remember){history.push({source:source.value,layout_state:layoutState});history=history.slice(-30);redoHistory=[];}source.value=text;layoutState=state;revision++;lock();request(null,{history:true});}
function download(name,contents,type){if(!accepted||accepted.source!==source.value||$('canvas').classList.contains('stale'))return;const u=URL.createObjectURL(new Blob([contents],{type}));const a=document.createElement('a');a.href=u;a.download=name;a.click();setTimeout(()=>URL.revokeObjectURL(u),1000);return true;}
source.addEventListener('input',()=>{revision++;lock();message('Source changed — updating preview…');clearTimeout(timer);timer=setTimeout(()=>request(),550);});
$('node').addEventListener('change',updateLabel);
$('rename').addEventListener('submit',e=>{e.preventDefault();request({kind:'set-field',target:'node',id:$('node').value,fields:{[accepted?.nodes?.find(n=>n.id===$('node').value)?.label_field||'label']:$('label').value}});});
$('add').onclick=()=>request({kind:'add'});
$('delete').onclick=()=>request({kind:'delete',target:'node',id:$('node').value});
$('connect').onclick=()=>request({kind:'add-edge',fields:{from:$('from').value,to:$('to').value}});
for(const id of ['iso','top'])$(id).onclick=()=>request({kind:'set-field',target:'canvas',fields:{projection:id}});
$('undo').onclick=()=>{const prev=$('canvas').classList.contains('stale')&&accepted&&accepted.source!==source.value?{source:accepted.source,layout_state:accepted.layout_state}:history.pop();if(prev){redoHistory.push({source:source.value,layout_state:layoutState});replace(prev.source,{remember:false,state:prev.layout_state});}};
$('redo').onclick=()=>{const next=redoHistory.pop();if(next){history.push({source:source.value,layout_state:layoutState});replace(next.source,{remember:false,state:next.layout_state});}};
$('purpose').onchange=()=>{history.push({source:source.value,layout_state:layoutState});redoHistory=[];revision++;request(null,{purpose:$('purpose').value,history:true});};
$('reflow').onclick=()=>{history.push({source:source.value,layout_state:layoutState});redoHistory=[];request(null,{reflow:true,history:true});};
$('reset').onclick=()=>{if(!hasChanges()||confirm('Reset to the example? Save a project first to keep both your source and layout.')){initialRevision=null;replace(templates[scene].source);}};
for(const button of document.querySelectorAll('[data-template]'))button.onclick=()=>{if(hasChanges()&&!confirm('Switch example? Save a project first to keep both your source and layout.'))return;initialRevision=null;scene=button.dataset.template;for(const b of document.querySelectorAll('[data-template]'))b.setAttribute('aria-pressed',String(b===button));$('scene-name').textContent=templates[scene].name;replace(templates[scene].source);};
$('download-project').onclick=()=>{if(download('architecture.isotopo.json',JSON.stringify({version:1,format:"yaml",source:accepted.source,layout_state:accepted.layout_state},null,2),'application/json')){exportedProject=renderedRevision();$('project-status').textContent='Project download started. Reopen this file to restore source and layout together.';}};
$('download-source').onclick=()=>{if(download('architecture.yaml',accepted?.source,'text/yaml')){exportedSource=accepted.source;updateExportProgress();}};
$('download-svg').onclick=()=>{if(download('architecture.svg',accepted?.svg,'image/svg+xml')){exportedSVG=renderedRevision();updateExportProgress();}};
function updateExportProgress(){
 if(exportedProject)$('project-status').textContent=exportedProject===renderedRevision()?'Project download started. Reopen this file to restore source and layout together.':'Source or layout changed. Save a new project to keep this revision.';
 const svg=exportedSVG!==null&&exportedSVG===renderedRevision(),yaml=exportedSource===source.value;
 $('export-status').textContent=svg&&yaml?'SVG and YAML downloads started for this version. Keep both files together.':svg?'SVG download started. Save the YAML too, so you can edit this version later.':yaml?'YAML download started. Download the SVG to use it in your README.':exportedSVG!==null||exportedSource!==null?'Your diagram or layout changed. Export both files again to keep them in sync.':'';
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
$('file').onchange=async e=>{const f=e.target.files[0];if(!f)return;try{if(f.size>6*1024*1024)throw new Error('Choose a project under 6 MiB or YAML under 2 MiB.');const text=await f.text();if(f.name.endsWith('.json')){const project=JSON.parse(text);if(project.format&&project.format!=='yaml'&&project.format!=='json')throw new Error('Open D2 projects in local Studio; this playground edits YAML and JSON.');if(project.version!==1||typeof project.source!=='string'||!project.layout_state)throw new Error('Expected an iso-topology project with source and layout state.');replace(project.source,{state:project.layout_state});}else{if(f.size>2*1024*1024)throw new Error('Choose YAML under 2 MiB.');replace(text);}}catch(error){$('diagnostics').textContent=error.message;}e.target.value='';};
$('retry').onclick=boot;
source.value=templates[scene].source;$('scene-name').textContent=templates[scene].name;for(const b of document.querySelectorAll('[data-template]'))b.setAttribute('aria-pressed',String(b.dataset.template===scene));boot();
fetch('version.json').then(r=>r.json()).then(v=>{$('version').textContent=`Engine ${v.commit.slice(0,7)} · no model calls`;}).catch(()=>{});
window.addEventListener('beforeunload',e=>{if(hasChanges()&&projectRevision()!==exportedProject){e.preventDefault();e.returnValue='';}});
