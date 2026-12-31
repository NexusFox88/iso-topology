// The authoring session owns only a score, never the source diagram. Every
// accepted frame comes from the same local renderer as the CLI.
let motionDraft='',motionScene='';
const motionOpen=document.getElementById('motion-open');
if(motionOpen&&DESIGN_MODE&&location.protocol.startsWith('http')){
  motionOpen.hidden=false;
  motionOpen.textContent=UILANG==='zh'?'动效演示…':'Motion…';
  motionOpen.onclick=()=>openMotion(null);
}

// A speed-based step takes a different time on each projected route.
// Use the most recently started active step as the playhead's anchor.
// Events can change order across projections, so match by track and step.
function motionViewTime(frame,next){
  const {timeline,at}=frame;
  if(timeline.id!==next.id)return 0;
  if(timeline.projection===next.projection||at>=timeline.duration_ms)return at;
  const match=step=>next.events.find(e=>e.track===step.track&&e.step===step.step);
  let active,previous,following;
  for(const e of timeline.events){
    if(e.start_ms>at){following=e;break}
    if(e.until_ms>at){
      if(!active||e.start_ms>active.start_ms)active=e;
    }else if(!previous||e.until_ms>previous.until_ms)previous=e;
  }
  if(active){
    const target=match(active);
    if(!target)return at;
    // A hold is a real time interval independent of the route length.
    if(at>=active.arrival_ms)return target.arrival_ms+(at-active.arrival_ms);
    const progress=(at-active.start_ms)/(active.arrival_ms-active.start_ms);
    return target.start_ms+progress*(target.arrival_ms-target.start_ms);
  }
  // In a quiet gap, preserve the pause between the adjacent steps.
  const start=previous?.until_ms??0;
  const end=following?.start_ms??timeline.duration_ms;
  const left=previous?match(previous)?.until_ms:0;
  const right=following?match(following)?.start_ms:next.duration_ms;
  if(!(left<right)||end<=start)return at;
  return left+(at-start)/(end-start)*(right-left);
}


async function openMotion(target){
  if(selectionSession&&!await selectionSession.flush())return;
  if(!DESIGN_MODE||!designIsCurrent()||document.querySelector('#motion-editor'))return;
  const t=(en,zh)=>UILANG==='zh'?zh:en;
  const rev=designRevision;
  const project={version:1,format:LANG,requirements:projectRequirements||undefined,...snapshot()};
  document.getElementById('export-menu').open=false;
  const dialog=document.createElement('dialog');
  dialog.id='motion-editor';
  dialog.setAttribute('aria-labelledby','motion-title');
  function add(parent,tag,text,cls){
    const el=document.createElement(tag);
    if(text)el.textContent=text;
    if(cls)el.className=cls;
    parent.append(el);
    return el;
  }
  function button(parent,text,fn){
    const b=add(parent,'button',text);
    b.type='button';
    b.onclick=fn;
    return b;
  }
  function select(parent,label,entries){
    const control=add(parent,'select');
    control.setAttribute('aria-label',label);
    for(const [key,text] of entries)control.add(new Option(text,key));
    return control;
  }
  const head=add(dialog,'div','','motion-head');
  add(head,'h2',t('Motion','动效演示')).id='motion-title';
  const projection=select(head,t('Projection','视图'),[['iso',t('Isometric','等距图')],['top',t('Top view','平面图')]]);
  projection.value=isTopView()?'top':'iso';
  const save=button(head,t('Download ZIP','下载 ZIP'),()=>submit(source.value,{download:true}));
  save.className='motion-primary';
  button(head,t('Close','关闭'),()=>dialog.close());
  const body=add(dialog,'div','','motion-body');
  const stage=add(body,'section','','motion-stage');
  const screen=add(stage,'iframe');
  screen.setAttribute('sandbox','allow-same-origin');
  screen.title=t('Animated diagram','动效预览');
  const caption=add(stage,'div','','motion-caption');
  const transport=add(stage,'div','','motion-transport');
  const play=button(transport,t('Play','播放'),()=>running?stop():start());
  const back=button(transport,'←',()=>step(-1));
  const forward=button(transport,'→',()=>step(1));
  back.setAttribute('aria-label',t('Previous step','上一步'));
  forward.setAttribute('aria-label',t('Next step','下一步'));
  const seek=add(transport,'input');
  seek.type='range';seek.min=0;seek.step=1;seek.value=0;
  seek.setAttribute('aria-label',t('Time in milliseconds','时间，毫秒'));
  const time=add(transport,'output','0.00 s');
  const speed=select(transport,t('Speed','速度'),[['0.5','0.5×'],['1','1×'],['1.5','1.5×'],['2','2×']]);
  speed.value='1';
  const panel=add(body,'section','','motion-panel');
  const actions=add(panel,'div','','motion-buttons');
  const input=add(panel,'input');
  input.type='file';input.accept='.yaml,.yml,.json';input.hidden=true;
  button(actions,t('Open score','打开编排'),()=>input.click());
  const undo=button(actions,t('Undo','撤销'),()=>history(-1));
  const redo=button(actions,t('Redo','重做'),()=>history(1));
  const status=add(panel,'p','','motion-status');
  status.setAttribute('role','status');
  const scene=select(panel,t('Scene','场景'),[]);
  const manage=add(panel,'details');
  manage.hidden=true;
  add(manage,'summary',t('Manage scenes','管理场景'));
  const sceneName=add(manage,'input');
  sceneName.setAttribute('aria-label',t('Scene name','场景名称'));
  sceneName.maxLength=240;
  const controls=add(manage,'div','','motion-buttons');
  function organize(action){
    const original=preview.timeline.title;
    const title=action==='copy'&&sceneName.value===original?original+t(' (copy)','（副本）'):sceneName.value;
    submit(source.value,{organize:{action,title},record:true});
  }
  button(controls,t('Rename','改名'),()=>organize('rename'));
  button(controls,t('Duplicate','复制'),()=>organize('copy'));
  const earlier=button(controls,'↑',()=>organize('earlier'));
  const later=button(controls,'↓',()=>organize('later'));
  earlier.setAttribute('aria-label',t('Move scene earlier','场景前移'));
  later.setAttribute('aria-label',t('Move scene later','场景后移'));
  const chapters=add(panel,'div','','motion-buttons');
  let chapterEnd=0;
  const list=add(panel,'div','','motion-steps');
  const form=add(panel,'div','','motion-create');
  add(form,'label',t('Add a connection','添加连线')).htmlFor='motion-edge';
  const edge=select(form,t('Connection','连线'),[]);
  edge.id='motion-edge';
  const effect=select(form,t('Effect','动效'),[['trace',t('Trace','描绘路径')],['cube',t('Isometric cube','等距立方体')],['dashes',t('Dashes','移动短划')],['dot',t('Dot','圆点')],['ring',t('Ring','圆环')],['diamond',t('Diamond','菱形')]]);
  const append=button(form,t('Add step','添加步骤'),()=>addStep(edge.value));
  const editor=add(panel,'details');
  add(editor,'summary',t('Edit motion score','编辑编排源文件'));
  const source=add(editor,'textarea');
  source.spellcheck=false;
  source.setAttribute('aria-label',t('Motion source','编排源码'));
  button(editor,t('Apply score','应用编排'),()=>{scene.value='';submit(source.value,{record:true})});
  const saveScore=button(editor,t('Save score','下载编排'),()=>downloadBlob(new Blob([source.value],{type:'text/plain'}),'story.motion.yaml'));
  button(panel,t('Remove animation','移除动效'),()=>{scene.value='';submit('',{record:true})});
  add(panel,'p',t('Changes stay in this tab. Download the project and score together before leaving.','改动暂存在当前标签页。离开前请下载包含工程与编排的 ZIP。'));
  let running=false,frame=0,started=0,clock=0,request=0,controller,svg,preview,url='',links=[];
  let lastFrame;
  let scores=[{text:motionDraft,id:motionScene}],cursor=0;
  const reduced=matchMedia('(prefers-reduced-motion: reduce)').matches;
  const valid=id=>dialog.open&&request===id&&rev===designRevision&&project.source===srcEl.value&&designIsCurrent();
  const syncButtons=()=>{
    undo.disabled=cursor===0;redo.disabled=cursor===scores.length-1;
    for(const el of [play,seek,back,forward,speed,save])el.disabled=!preview||!svg;
  };
  function stop(){
    cancelAnimationFrame(frame);
    chapterEnd=0;
    running=false;
    play.textContent=t('Play','播放');
  }
  function jump(ms,manual=false){
    if(!preview||!svg)return;
    if(manual)enablePlayback();
    clock=Math.min(preview.timeline.duration_ms,Math.max(0,ms));
    lastFrame={timeline:preview.timeline,at:clock,manual:svg.classList.contains('manual-motion')};
    svg.setCurrentTime(clock/1000);
    time.textContent=(clock/1000).toFixed(2)+' s';
    seek.value=clock;
    const active=new Set();
    for(const [i,e] of preview.timeline.events.entries()){
      const current=clock>=e.start_ms&&clock<e.until_ms;
      list.children[i]?.setAttribute('aria-current',current);
      if(current)active.add(e.attempt&&clock<e.arrival_ms?t('Sending attempt '+e.attempt+'…','正在尝试第 '+e.attempt+' 次…'):e.caption);
    }
    caption.textContent=[...active].join('  ')||preview.timeline.summary;
  }
  function tick(now){
    if(!valid(request)||!svg){stop();return}
    const next=(now-started)*Number(speed.value);
    if(chapterEnd&&next>=chapterEnd){jump(chapterEnd-1);stop();return}
    jump(next);
    if(clock>=Number(seek.max)){stop();return}
    frame=requestAnimationFrame(tick);
  }
  function enablePlayback(){
    svg.classList.add('manual-motion');
    svg.querySelectorAll('.isotopo-motion').forEach(g=>g.style.setProperty('display','inline','important'));
  }
  function start(){
    if(!svg||running)return;
    if(clock>=Number(seek.max))clock=0;
    enablePlayback();
    started=performance.now()-clock/Number(speed.value);
    running=true;play.textContent=t('Pause','暂停');
    frame=requestAnimationFrame(tick);
  }
  function step(dir){
    stop();
    const marks=preview.timeline.events.map(e=>e.start_ms);
    jump(dir===1?marks.find(x=>x>clock)??Number(seek.max):marks.reverse().find(x=>x<clock)??0,true);
  }
  seek.oninput=()=>{stop();jump(Number(seek.value),true)};
  speed.onchange=()=>{started=performance.now()-clock/Number(speed.value)};
  function history(delta){
    const index=cursor+delta;
    if(index<0||index>=scores.length)return;
    submit(scores[index].text,{index,scene:scores[index].id});
  }
  function addStep(key,node=''){
    const c=links[Number(key)];
    if(!node&&!c)return;
    const entry=node?{node,caption:node}:{from:c.from,to:c.to,caption:c.from+' → '+c.to};
    const step={...entry,duration_ms:1200,hold_ms:600};
    let score;
    if(preview){
      const position=Math.max(...preview.timeline.events.map(e=>e.until_ms));
      submit(source.value,{add:{effect:effect.value,steps:[step]},record:true,position,autoplay:true});
      return;
    }else{
      score={version:1,scenes:[{id:'walkthrough',title:t('Walkthrough','演示'),summary:entry.caption,duration_ms:2400,tracks:[{id:'first',effect:node?'pulse':effect.value,start_ms:250,steps:[step]}]}]};
    }
    submit(JSON.stringify(score,null,2),{record:true,autoplay:true});
  }
  function steps(data){
    chapters.replaceChildren();
    const sections=data.timeline.events.filter(e=>e.chapter);
    for(const [i,e] of sections.entries()){
      button(chapters,'▷ '+e.chapter,()=>{
        stop();jump(e.start_ms,true);
        chapterEnd=sections[i+1]?.start_ms??data.timeline.duration_ms;
        start();
      });
    }
    list.replaceChildren();
    for(const e of data.timeline.events){
      const row=add(list,'div','','motion-row');
      const go=button(row,e.segment||e.caption,()=>{stop();jump(e.start_ms,true)});
      go.title=e.from?e.from+' → '+e.to:e.node;
      const stamp=(e.start_ms/1000).toFixed(2)+' s';
      add(go,'small',e.segment?stamp+' · '+e.track:stamp);
      const label=add(row,'label',t('Hold · ms','停顿 · 毫秒'));
      const hold=add(label,'input');hold.type='number';hold.min=0;hold.step=1;
      hold.setAttribute('aria-label',label.textContent+' · '+(e.segment||e.caption)+' · '+e.track);
      hold.value=e.until_ms-e.arrival_ms;
      hold.onchange=()=>{
        if(!hold.checkValidity()||!hold.value){hold.reportValidity();hold.value=e.until_ms-e.arrival_ms;return}
        submit(source.value,{change:{track:e.track,step:e.step,hold_ms:Number(hold.value)},record:true,position:e.arrival_ms+Math.min(80,Math.max(0,Number(hold.value)-1))});
      };
    }
  }
  function clear(keepFrame=false){
    stop();
    if(!keepFrame)lastFrame=null;
    svg=null;preview=null;manage.hidden=true;chapters.replaceChildren();
    if(url)URL.revokeObjectURL(url);
    url='';screen.removeAttribute('src');screen.onload=null;
    syncButtons();
  }
  async function submit(score,params={}){
    const id=++request;
    controller?.abort();controller=new AbortController();
    const revision=preview?.revision;
    const patch=params.change||params.add||params.organize;
    if(patch)stop();
    else if(!params.download)clear(params.reproject);
    save.disabled=true;append.disabled=true;
    const options={projection:projection.value,scene:params.scene??scene.value};
    status.textContent=t('Checking…','正在检查…');
    try{
      const response=await studioRequest('/api/motion',{method:'POST',headers:{'Content-Type':'application/json'},signal:controller.signal,
        body:JSON.stringify({project,score,options,revision,download:params.download,change:params.change,add:params.add,organize:params.organize})});
      if(!response.ok)throw new Error((await response.text()).trim());
      if(params.download){
        const file=await response.blob();
        if(valid(id)){downloadBlob(file,'motion.zip');status.textContent=t('ZIP prepared','ZIP 已生成')}
        return;
      }
      const data=await response.json();
      if(!valid(id))return;
      if(patch)clear();
      links=data.edges;
      const prior=edge.value;
      edge.replaceChildren();
      links.forEach((c,i)=>edge.add(new Option(c.from+' → '+c.to,i)));
      if(prior!=='')edge.value=prior;
      form.hidden=!links.length;
      motionDraft=source.value=data.score||'';
      if(params.index!==undefined)cursor=params.index;
      motionScene=data.timeline?.id||'';
      if(params.record&&scores[cursor].text!==motionDraft){
        scores.splice(cursor+1);scores.push({text:motionDraft,id:motionScene});
        if(scores.length>40)scores.shift();
        cursor=scores.length-1;
      }
      scores[cursor].id=motionScene;
      list.replaceChildren();scene.replaceChildren();scene.hidden=true;manage.hidden=!score;
      if(!score){
        caption.textContent=t('Choose a connection or open a motion score.','选择一条连线，或打开编排文件。');
        status.textContent=t('Static project','静态工程');
        const initial=zoomer.querySelector('svg');
        if(initial)showImage(new XMLSerializer().serializeToString(initial),id,null);
        return;
      }
      preview=data;
      for(const c of data.scenes)scene.add(new Option(c.title,c.id));
      scene.value=data.timeline.id;
      scene.hidden=data.scenes.length<2;
      sceneName.value=data.timeline.title;
      earlier.disabled=scene.selectedIndex<=0;
      later.disabled=scene.selectedIndex===data.scenes.length-1;
      steps(data);
      seek.max=data.timeline.duration_ms;
      status.textContent=(data.timeline.fallbacks||[]).join(' ')||data.timeline.title;
      showImage(data.svg,id,params);
    }catch(err){
      if(!valid(id))return;
      status.textContent=err.message;
      if(patch&&preview){
        steps(preview);
      }else if(!params.download){
        list.replaceChildren();
        source.value=score;
        motionDraft=score;
        editor.open=true;
        caption.textContent=t('Fix the score or open another file.','请修正编排或打开其他文件。');
      }
    }finally{if(valid(id)){syncButtons();append.disabled=!!source.value&&!preview}}
  }
  function showImage(markup,id,params){
    const href=URL.createObjectURL(new Blob([markup],{type:'image/svg+xml'}));url=href;
    screen.onload=()=>{
      if(!valid(id)||screen.contentDocument?.URL!==href)return;
      const root=screen.contentDocument.documentElement;
      if(root.localName!=='svg')return;
      root.setAttribute('width','100%');root.setAttribute('height','100%');
      if(!params)return;
      root.pauseAnimations();
      // WebKit initializes the standalone SVG clock after the iframe load event.
      // Seek once that clock exists, unless another score has taken its place.
      requestAnimationFrame(()=>{
        if(!valid(id)||screen.contentDocument?.documentElement!==root)return;
        svg=root;
        const from=params.reproject&&lastFrame;
        jump(from?motionViewTime(from,preview.timeline):params.position??0,from?.manual);
        syncButtons();
        if(params.autoplay&&!reduced)start();
      });
    };
    screen.src=href;
  }
  input.onchange=async()=>{
    const file=input.files[0];if(!file)return;
    input.value='';
    if(file.size>262144){status.textContent=t('Choose a score under 256 KiB.','请选择小于 256 KiB 的文件。');return}
    const id=++request;
    const text=await file.text();
    if(!valid(id))return;
    scene.value='';submit(text,{record:true});
  };
  scene.onchange=()=>submit(source.value,{});
  projection.onchange=()=>submit(source.value,{reproject:true});
  source.oninput=()=>{request++;controller?.abort();clear();list.replaceChildren();append.disabled=true;motionDraft=source.value;motionScene='';status.textContent=t('Apply to preview.','应用后预览。')};
  dialog.onkeydown=e=>{e.stopPropagation();if(e.code==='Space'&&e.target===dialog){e.preventDefault();play.click()}};
  // The open score is still useful if a new project revision arrives.
  // Discard the old frame, including a pending re-projection or download.
  function checkProject(){
    if(rev===designRevision&&project.source===srcEl.value&&designIsCurrent())return;
    request++;
    controller?.abort();
    clear();
    list.replaceChildren();
    caption.textContent=t('Diagram changed. Reopen Motion to check this score.','图已修改。重新打开动效演示，检查当前编排。');
    status.textContent=t('You can still save the score.','仍可下载当前编排。');
    for(const control of panel.querySelectorAll('button,select,input'))control.disabled=control!==saveScore;
    projection.disabled=true;
    source.readOnly=true;
    editor.open=true;
  }
  srcEl.addEventListener('input',checkProject);
  document.addEventListener('studio-rendered',checkProject);
  dialog.onclose=()=>{
    request++;controller?.abort();clear();
    srcEl.removeEventListener('input',checkProject);
    document.removeEventListener('studio-rendered',checkProject);
    dialog.remove();
  };
  document.body.append(dialog);
  dialog.showModal();
  await submit(motionDraft,{scene:motionScene});
  if(dialog.open&&target&&!motionDraft){
    if(target.kind==='node')addStep('',target.key);
    else if(links[target.key]){edge.value=target.key;addStep(target.key)}
  }
}
