import {generateNodeAppearance,appearanceEdit} from './appearance-client.js';
import {parseAppearanceDesign,appearanceDesignRequest} from './appearance-design.js';
import {templates} from './templates.js';
import {alignedViews, describeChanges} from './comparison.js';
import {isExercise, loadExercise, readEdit} from './exercises.js';
const $=id=>document.getElementById(id),source=$('source');
const params=new URLSearchParams(location.search),requested=params.get('example');
const readmeTask=params.get('task')==='readme'&&!isExercise(requested);
const starter = $('starter');
const firstScene = isExercise(requested) || Object.hasOwn(templates,requested) ? requested : 'service';
starter.src = firstScene + (isExercise(firstScene) ? '.png' : '.svg');
starter.hidden = false;
starter.onerror = () => { starter.hidden = true; };
const earlyWorker = new Worker(new URL('./worker.js', import.meta.url));
// Buffer ready and failure messages while the YAML request is in flight.
const pending = [];
earlyWorker.onmessage = event => pending.push(event);
earlyWorker.onerror = () => pending.push({data:{fatal:'The drawing engine stopped.'}});
let exercise;
if(!readmeTask){
 try{
  exercise=await loadExercise(requested);
  if(exercise)templates[requested]=exercise;
 }catch{
  earlyWorker.terminate();starter.hidden=true;
  $('loading').hidden=true;
  $('status').textContent='Example unavailable. Reload or choose another example.';
  $('retry').hidden=false;
  $('retry').onclick=()=>location.reload();
  for(const button of document.querySelectorAll('[data-template]'))button.onclick=()=>location.assign('?example='+button.dataset.template);
  throw new Error('Unable to load the selected exercise.');
 }
}
let exportedSVG=null,exportedSource=null,exportedProject=null,initialRevision=null;
function projectRevision(){return JSON.stringify({source:source.value,layout_state:layoutState});}
function hasChanges(){return initialRevision===null?source.value!==templates[scene].source:projectRevision()!==initialRevision;}
function renderedRevision(){return accepted&&accepted.source===source.value&&!$('canvas').classList.contains('stale')?JSON.stringify({source:accepted.source,layout_state:accepted.layout_state}):null;}
let worker,ready=false,serial=0,revision=0,current=null,scene=Object.hasOwn(templates,requested)?requested:'service',timer,deadline,blobURL,history=[],redoHistory=[],layoutState=null;
const practice = () => scene === requested && exercise?.check;
let topView = false, previewURLs = [];
const actions=['original','make-edit','till','switch','zoom','switch-read','node','label','apply','add','delete','from','to','connect','iso','top','reflow','purpose','appearance-brief','appearance-copy','appearance-file','appearance-reset'];
function lock(){$('difference').replaceChildren();if(revision||accepted)starter.hidden=true;cancelAppearance('The diagram changed. Generate again when the preview is ready.');$('appearance-generate').disabled=true;for(const id of actions)$(id).disabled=true;$('download-svg').disabled=true;$('download-source').disabled=true;$('download-project').disabled=true;$('undo').disabled=true;$('redo').disabled=true;$('canvas').classList.add('stale');$('open-svg').removeAttribute('href');$('open-svg').setAttribute('aria-disabled','true');updateExportProgress();}
function message(text){$('status').textContent=text;}
function boot(engine){
 worker?.terminate();ready=false;lock();$('retry').hidden=true;message('Loading the local drawing engine…');
 clearTimeout(deadline);deadline=setTimeout(()=>fatal('Loading timed out. Reload the engine to try again.'),45000);
 worker=engine || new Worker(new URL('./worker.js',import.meta.url));
 const session=worker;
 worker.onerror=()=>fatal('The drawing engine stopped. Your source is still here.');
 worker.onmessage=({data})=>{
  if(session!==worker)return;
  if(data.stage){
   performance.mark(data.stage,{startTime:Math.max(0,data.at-performance.timeOrigin)});
   message(data.stage+'…');
   return;
  }
  if(data.fatal){fatal(data.fatal);return;}
  if(data.ready){clearTimeout(deadline);ready=true;request();return;}
  if(!current||data.id!==current.id)return;
  clearTimeout(deadline);if(current.revision!==revision||current.source!==source.value)return;
  const result=data.result;
  if(result.error&&current.op&&accepted?.source===source.value){renderResult(accepted);message('Edit not applied');$('diagnostics').textContent=result.error;if(current.op==='set-appearance')$('appearance-status').textContent='Appearance not applied: '+result.error;return;}
  if(result.error){$('loading').hidden=true;message('Needs attention');$('diagnostics').textContent=[result.error,...(result.issues||[]).map(i=>`${i.path}: ${i.message}`)].join('\n');lock();$('undo').disabled=!history.length&&!(accepted&&accepted.source!==source.value);$('redo').disabled=!redoHistory.length;return;}
  if(!current.history&&accepted&&accepted.source!==result.source){history.push({source:accepted.source,layout_state:accepted.layout_state});history=history.slice(-30);redoHistory=[];}
  if(result.source!==source.value){source.value=result.source;revision++;}
  layoutState=result.layout_state;
  if(initialRevision===null&&source.value===templates[scene].source)initialRevision=projectRevision();
  const added=result.nodes?.find(n=>!accepted?.nodes?.some(old=>old.id===n.id));
  accepted=result;renderResult(result,current.op==='add'?added?.id:null);if(current.op==='set-appearance')$('appearance-status').textContent='Appearance applied. Save the project to keep this geometry.';
 };
}
let accepted=null;
function fatal(text){worker?.terminate();ready=false;clearTimeout(deadline);lock();$('loading').hidden=true;$('retry').hidden=false;message(text);}
function request(op,{reflow=false,purpose,history:restoring=false,apply=false}={}){
 lock();if(!ready)return;clearTimeout(timer);clearTimeout(deadline);
 const id=++serial;current={id,revision,source:source.value,op:apply?'exercise':op?.kind,history:restoring};message('Rendering your source…');
 deadline=setTimeout(()=>fatal('This scene took too long. Simplify the source, then reload the engine.'),45000);
 const check = practice();
 const trial = check ? {exercise:{...check, apply, top:topView, device:$('till').value, switch:$('switch').value}} : {};
 worker.postMessage({id,request:{source:source.value,previous:layoutState,reflow,purpose,...trial,...(op?{op}: {})}});
}
function showOriginal(original) {
 $('original').setAttribute('aria-pressed',String(original));
 for(const id of ['download-project','download-svg','download-source'])$(id).disabled=original;
 if(original)$('open-svg').href=previewURLs[0];else $('open-svg').href=blobURL;
 $('original').textContent=original?'Show edit':'Show original';
 $('diagram').src=original?previewURLs[0]:previewURLs[1]||blobURL;
 $('diagram').alt=original?'Original project before your edit':'Your current architecture diagram';
 $('scene-name').textContent=templates[scene].name+(original?' · Original':'');
}
$('original').onclick=()=>{
 showOriginal($('original').getAttribute('aria-pressed')!=='true');
 if(!matchMedia('(prefers-reduced-motion: reduce)').matches) $('diagram').animate([{opacity:0.68},{opacity:1}],{duration:150});
};
document.addEventListener('keydown',event=>{
 if(event.key==='Escape'&&!$('original').disabled&&$('original').getAttribute('aria-pressed')==='true')showOriginal(false);
});
$('make-edit').onclick=()=>{if(practice()&&renderedRevision())request(null,{apply:true});};

function renderResult(result,selectID){
 starter.hidden=true;
 $('purpose').value=result.layout_state?.purpose||'overview';
 const previous=$('node').value;const nodes=result.nodes||[];
 for(const id of ['node','from','to']){const select=$(id),old=select.value;select.replaceChildren(...nodes.map(n=>{const o=document.createElement('option');o.value=n.id;o.textContent=`${n.label||n.id} · ${n.id}`;return o;}));if(nodes.some(n=>n.id===old))select.value=old;}
 if(selectID)$('node').value=selectID;else if(!previous&&nodes.some(n=>n.id==='api'))$('node').value='api';
 if(nodes.length>1&&$('from').value===$('to').value)$('to').selectedIndex=1;
 restoreAppearance();updateLabel();
 const next=URL.createObjectURL(new Blob([result.svg],{type:'image/svg+xml'}));$('diagram').src=next;if(blobURL)URL.revokeObjectURL(blobURL);blobURL=next;$('open-svg').href=next;$('open-svg').setAttribute('aria-disabled','false');
 $('diagram').hidden=false;$('loading').hidden=true;$('canvas').classList.remove('stale');
 for(const id of actions)$(id).disabled=false;syncAppearance();$('delete').disabled=nodes.length<2;
 previewURLs.forEach(url=>URL.revokeObjectURL(url));
 previewURLs=[];
 $('original').hidden=true;
 if(practice()&&result.comparison){
  const unchanged=projectRevision()===initialRevision;
  describeChanges(practice(),result,unchanged);
  $('make-edit').disabled=scene!=='store'&&result.comparison.verdict?.status==='pass';
  if(!unchanged&&result.comparison.original){
   previewURLs=alignedViews(result.comparison.original,result.svg,result.comparison.verdict?.report.connections).map(svg=>URL.createObjectURL(new Blob([svg],{type:'image/svg+xml'})));
   $('original').hidden=false;
  }
  showOriginal(false);
 }
 if(scene==='replica'){
  const edit=readEdit(result.source);
  const button=$('switch-read');
  button.disabled=!edit;
  button.textContent=edit?'Read from '+edit.target:'Read path edited in YAML';
 }
 $('download-svg').disabled=false;$('download-source').disabled=false;$('download-project').disabled=false;$('undo').disabled=!history.length;$('redo').disabled=!redoHistory.length;
 const notes=(result.issues||[]).map(i=>`${i.severity} · ${i.path}: ${i.message}`);
 const quality=result.report?.readability,display=result.report?.display;
 for(const defect of result.report?.defects||[]){if(['content-fragmentation','content-tower','content-missing','content-weight','content-word-break','composition-aspect'].includes(defect.kind))notes.push(defect.message);if(defect.kind==='connector-space'){const index=Number((defect.location||'').split(':')[1]);notes.push(`Connection ${Number.isFinite(index)?index+1:'—'} has little space before its arrow. View at full size or recompose.`);}}
 if(quality&&(quality.occlusions+quality.body_occlusions+quality.tunnels+quality.overlaps)>0)notes.push('Some content or routes still need attention. Inspect the diagram before exporting.');
 displayStatus={count:nodes.length,notes,width:display?.recommended_width};
 syncZoom();
 updateExportProgress();
 const top=practice()?topView:/projection:\s*top\b/.test(result.source);$('iso').setAttribute('aria-pressed',String(!top));$('top').setAttribute('aria-pressed',String(top));
}
function updateLabel(){$('label').value=accepted?.nodes?.find(n=>n.id===$('node').value)?.label||'';syncAppearance();}
function replace(text,{remember=true,state=null}={}){if(remember){history.push({source:source.value,layout_state:layoutState});history=history.slice(-30);redoHistory=[];}source.value=text;layoutState=state;revision++;lock();request(null,{history:true});}
function download(name,contents,type){if(!accepted||accepted.source!==source.value||$('canvas').classList.contains('stale'))return;const u=URL.createObjectURL(new Blob([contents],{type}));const a=document.createElement('a');a.href=u;a.download=name;a.click();setTimeout(()=>URL.revokeObjectURL(u),1000);return true;}
source.addEventListener('input',()=>{revision++;lock();message('Source changed — updating preview…');clearTimeout(timer);timer=setTimeout(()=>request(),550);});
$('node').addEventListener('change',()=>{cancelAppearance('');appearanceDesign=null;$('appearance-design').hidden=true;$('appearance-generate').disabled=true;$('appearance-status').textContent='';restoreAppearance();updateLabel();});
$('rename').addEventListener('submit',e=>{e.preventDefault();request({kind:'set-field',target:'node',id:$('node').value,fields:{[accepted?.nodes?.find(n=>n.id===$('node').value)?.label_field||'label']:$('label').value}});});
$('add').onclick=()=>request({kind:'add'});
$('delete').onclick=()=>request({kind:'delete',target:'node',id:$('node').value});
$('connect').onclick=()=>request({kind:'add-edge',fields:{from:$('from').value,to:$('to').value}});
for(const id of ['iso','top'])$(id).onclick=()=>{
 if(practice()){topView=id==='top';request();return;}
 request({kind:'set-field',target:'canvas',fields:{projection:id}});
};
$('undo').onclick=()=>{const prev=$('canvas').classList.contains('stale')&&accepted&&accepted.source!==source.value?{source:accepted.source,layout_state:accepted.layout_state}:history.pop();if(prev){redoHistory.push({source:source.value,layout_state:layoutState});replace(prev.source,{remember:false,state:prev.layout_state});}};
$('redo').onclick=()=>{const next=redoHistory.pop();if(next){history.push({source:source.value,layout_state:layoutState});replace(next.source,{remember:false,state:next.layout_state});}};
$('purpose').onchange=()=>{history.push({source:source.value,layout_state:layoutState});redoHistory=[];revision++;request(null,{purpose:$('purpose').value,history:true});};
$('reflow').onclick=()=>{history.push({source:source.value,layout_state:layoutState});redoHistory=[];request(null,{reflow:true,history:true});};
$('switch-read').onclick=()=>{
 if(scene!=='replica'||!renderedRevision())return;
 const edit=readEdit(source.value);
 if(edit)replace(edit.source,{state:layoutState});
};
// Move the existing controls so every download uses the same revision guards.
const exerciseBar=document.querySelector('.exercise-exports');
const delivery=document.querySelector('.delivery');
const slots=[$('undo').parentElement,$('download-svg'),$('download-project'),$('download-source')].map(control=>{
 const marker=document.createComment('control location');
 control.before(marker);
 return {control,marker};
});
function placeControls(active){
 for(const {control,marker} of slots){
  if(!active)marker.after(control);
  else if(control.id==='download-source')document.querySelector('.source-heading .exports').append(control);
  else $('exercise-saved').before(control);
 }
 exerciseBar.hidden=!active;
 delivery.hidden=Boolean(active);
}
$('more-tools').onclick=()=>{
 const expanded=$('more-tools').getAttribute('aria-expanded')==='true';
 $('more-tools').setAttribute('aria-expanded',String(!expanded));
 $('more-tools').textContent=expanded?'More controls ↓':'Fewer controls ↑';
};
let displayStatus;
function syncZoom(){
 if(!displayStatus||$('canvas').classList.contains('stale'))return;
 const {count,notes,width}=displayStatus;
 const narrow=width>$('canvas').clientWidth;
 const available=scene===requested&&exercise&&narrow;
 $('zoom').hidden=!available;
 if(available)$('canvas').style.setProperty('--reading-width',width+'px');
 else if($('canvas').classList.contains('zoomed'))zoomDiagram(false);
 const zoomed=$('canvas').classList.contains('zoomed');
 const issues=notes.slice();
 if(narrow&&!zoomed)issues.push(`Small text: view at approximately ${width}px wide or use a smaller subgraph.`);
 $('diagnostics').textContent=issues.join('\n');
 if(available&&!notes.length){message(`${count} components · ${zoomed?'Pan to inspect':'Zoom for labels'}`);return;}
 message(`${count} components · ${issues.length} diagnostic${issues.length===1?'':'s'} · ${zoomed?'Pan to inspect':'ready'}`);
}
let lastCanvasWidth=0;
new ResizeObserver(()=>{
 const width=$('canvas').clientWidth;
 if(width!==lastCanvasWidth){
  lastCanvasWidth=width;
  if(exercise&&scene===requested)syncZoom();
 }
}).observe($('canvas'));
function zoomDiagram(expanded){
 const canvas=$('canvas');
 canvas.classList.toggle('zoomed',expanded);
 $('zoom').setAttribute('aria-pressed',String(expanded));
 $('zoom').textContent=expanded?'Fit diagram':'Zoom in';
 if(expanded){
  canvas.tabIndex=0;
  canvas.scrollLeft=(canvas.scrollWidth-canvas.clientWidth)/2;
  canvas.scrollTop=(canvas.scrollHeight-canvas.clientHeight)/2;
 }else{
  canvas.removeAttribute('tabindex');
  canvas.scrollTo(0,0);
 }
}
$('zoom').onclick=()=>{zoomDiagram(!$('canvas').classList.contains('zoomed'));syncZoom();};
function showExercise(){
 const active=scene===requested&&exercise;
 document.body.classList.toggle('exercise',Boolean(active));
 placeControls(active);
 zoomDiagram(false);
 $('more-tools').hidden=!active;
 $('more-tools').setAttribute('aria-expanded','false');
 const guided=Boolean(practice());
 document.body.classList.toggle('guided',guided);
 $('trial').hidden=!guided;
 $('wiring').hidden=scene!=='store';
 if(guided){
  $('trial').dataset.scene=scene;
  $('make-edit').textContent=exercise.action;
  $('download-project').textContent='Editable project ↓';
  $('download-svg').textContent='SVG image ↓';
  $('download-project').after($('download-svg'));
  document.querySelector('.panel-heading h2').textContent='Your edit';
 }
 $('download-svg').classList.toggle('primary',!guided);
 $('switch-read').hidden=scene!=='replica';
 for(const link of document.querySelectorAll('[data-exercise]')){
  if(link.dataset.exercise===scene)link.setAttribute('aria-current','page');
  else link.removeAttribute('aria-current');
 }
 if(!exercise)return;
 $('task-title').textContent=active?exercise.title:'Edit an architecture diagram.';
 $('task-description').textContent=active?exercise.description:'Edit the diagram. Keep the source. Continue in your own project.';
 $('example-hint').textContent=active?exercise.hint||'':'Try renaming API to Public API.';
 const next=document.querySelector('.intro .next');
 next.href='https://iso-topology.beauty/'+(active?exercise.guide:'guides/studio');
 next.textContent=active?'Open walkthrough →':'Continue in Studio →';
}
$('reset').onclick=()=>{if(!hasChanges()||confirm('Reset to the example? Save a project first to keep both your source and layout.')){initialRevision=null;replace(templates[scene].source,{state:practice()?.before.layout_state??null});}};
for(const button of document.querySelectorAll('[data-template]'))button.onclick=()=>{if(hasChanges()&&!confirm('Switch example? Save a project first to keep both your source and layout.'))return;initialRevision=null;scene=button.dataset.template;showExercise();for(const b of document.querySelectorAll('[data-template]'))b.setAttribute('aria-pressed',String(b===button));$('scene-name').textContent=templates[scene].name;replace(templates[scene].source);};
$('download-project').onclick=()=>{if(download('architecture.isotopo.json',JSON.stringify({version:1,format:"yaml",source:accepted.source,layout_state:accepted.layout_state},null,2),'application/json')){exportedProject=renderedRevision();updateExportProgress();}};
$('download-source').onclick=()=>{if(download('architecture.yaml',accepted?.source,'text/yaml')){exportedSource=accepted.source;updateExportProgress();}};
$('download-svg').onclick=()=>{if(download('architecture.svg',accepted?.svg,'image/svg+xml')){exportedSVG=renderedRevision();updateExportProgress();}};
function updateExportProgress(){
 if(exportedProject)$('project-status').textContent=exportedProject===renderedRevision()?'Project download started. Reopen this file to restore source and layout together.':'Source or layout changed. Save a new project to keep this revision.';
 $('exercise-saved').textContent=exportedProject&&exportedProject===renderedRevision()?'Project download started. Reopen it with Open file below.':exportedSVG&&exportedSVG===renderedRevision()?'SVG download started.':'';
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

let appearanceJob=null,appearanceDesign=null,appearanceRead=0;
function appearanceKey(){return JSON.stringify([revision,serial,$('node').value,source.value]);}
function cancelAppearance(text){
 appearanceRead++;$('appearance-error').hidden=true;
 if(!appearanceJob)return;
 appearanceJob.abort();appearanceJob=null;$('appearance-cancel').hidden=true;
 $('appearance-status').textContent=text;
}
function restoreAppearance(){const current=accepted?.nodes?.find(n=>n.id===$('node').value)?.appearance;$('appearance-current').textContent=current?('Current: '+(current.name||'Custom appearance')):'Basic shape';$('appearance-brief').value=current?.brief||'';}
function syncAppearance(){$('appearance-generate').disabled=!appearanceDesign||$('appearance-brief').value!==appearanceDesign.brief||Boolean(appearanceJob)||$('canvas').classList.contains('stale');}
$('appearance-brief').addEventListener('input',()=>{cancelAppearance('');syncAppearance();if(appearanceDesign&&$('appearance-brief').value!==appearanceDesign.brief)$('appearance-status').textContent='Description changed. Copy the request to your Agent and open its revised design.';});
$('appearance-copy').onclick=async()=>{
 try{const text=appearanceDesignRequest({node:$('node').value,label:$('label').value,brief:$('appearance-brief').value,source:source.value});await navigator.clipboard.writeText(text);$('appearance-status').textContent='Copied. Give this to your Agent, then open the returned design file here.';}
 catch(error){$('appearance-status').textContent=error.message;}
};
$('appearance-file').onchange=async e=>{
 cancelAppearance('');appearanceDesign=null;$('appearance-design').hidden=true;syncAppearance();
 const file=e.target.files[0],token=appearanceRead,key=appearanceKey();if(!file)return;
 try{if(file.size>128*1024)throw Error('Choose a node appearance design under 128 KiB.');const design=parseAppearanceDesign(await file.text());if(token!==appearanceRead||key!==appearanceKey())return;
 appearanceDesign=design;$('appearance-name').textContent=design.name||'Custom node appearance';$('appearance-description').textContent=design.brief;$('appearance-brief').value=design.brief;$('appearance-design').hidden=false;$('appearance-status').textContent='Design ready. Generate to apply it to the selected component.';syncAppearance();
 }catch(error){if(token===appearanceRead)$('appearance-status').textContent=error.message;}finally{e.target.value='';}
};
$('appearance-generate').onclick=async()=>{
 if(!appearanceDesign||$('appearance-brief').value!==appearanceDesign.brief||$('canvas').classList.contains('stale'))return;
 cancelAppearance('');const job=new AbortController();appearanceJob=job;const key=appearanceKey(),node=$('node').value;
 $('appearance-generate').disabled=true;$('appearance-cancel').hidden=false;$('appearance-status').textContent='Generating the node appearance locally…';
 try{const result=await generateNodeAppearance(appearanceDesign,{signal:job.signal});const op=await appearanceEdit(node,result);
 if(job.signal.aborted||appearanceJob!==job||key!==appearanceKey())return;
 appearanceJob=null;$('appearance-cancel').hidden=true;$('appearance-status').textContent='Geometry generated. Checking the updated diagram…';request(op);
 }catch(error){if(appearanceJob===job){$('appearance-status').textContent='The design could not be built. Your diagram is unchanged. Share the details with your Agent to revise it.';$('appearance-error').hidden=false;$('appearance-error').querySelector('pre').textContent=error.message;}}
 finally{if(appearanceJob===job){appearanceJob=null;$('appearance-cancel').hidden=true;syncAppearance();}}
};
$('appearance-cancel').onclick=()=>{cancelAppearance('Generation cancelled. Your diagram is unchanged.');syncAppearance();};
$('appearance-reset').onclick=()=>request({kind:'set-appearance',target:'node',id:$('node').value,fields:{asset:''}});

$('retry').onclick=()=>boot();
showExercise();layoutState=practice()?.before.layout_state??null;source.value=templates[scene].source;$('scene-name').textContent=templates[scene].name;for(const b of document.querySelectorAll('[data-template]'))b.setAttribute('aria-pressed',String(b.dataset.template===scene));boot(earlyWorker);
for(const event of pending)earlyWorker.onmessage(event);
pending.length=0;
fetch('version.json').then(r=>r.json()).then(v=>{$('version').textContent=`Engine ${v.commit.slice(0,7)} · no model calls`;}).catch(()=>{});
window.addEventListener('beforeunload',e=>{if(hasChanges()&&projectRevision()!==exportedProject){e.preventDefault();e.returnValue='';}});
