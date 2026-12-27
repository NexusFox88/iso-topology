
// The comparison window owns no editor state. Its two pictures are replayed
// from inline snapshots, independent of the live SVG and selection handles.
(function setupRevisionReview() {
  const trigger = document.getElementById('compare-project');
  if (!trigger || !DESIGN_MODE || !location.protocol.startsWith('http')) return;
  trigger.hidden = false;
  trigger.onclick = openReview;

  function openReview() {
    const t = (en, zh) => UILANG === 'zh' ? zh : en;
    const dialog = document.createElement('dialog');
    dialog.id = 'revision-review';
    dialog.setAttribute('aria-labelledby', 'review-heading');
    const add = (parent, tag, label, cls) => {
      const el = document.createElement(tag);
      if (label) el.textContent = label;
      if (cls) el.className = cls;
      parent.append(el);
      return el;
    };
    const button = (parent, label, action) => {
      const el = add(parent,'button',label);
      el.type = 'button';
      el.onclick = action;
      return el;
    };
    const bar = add(dialog,'div','','review-head');
    add(bar,'h2',t('Compare versions','比较两个版本')).id = 'review-heading';
    add(bar,'span',t('Read only','只读'));
    button(bar,t('Close','关闭'),()=>dialog.close());
    const grid = add(dialog,'div','','review-grid');
    const inspector = add(grid,'section','','review-index');
    const sheet = add(grid,'section','','review-sheet');
    const controls = add(sheet,'div','','review-actions');
    const picture = add(sheet,'div','','review-picture');
    const img = add(picture,'img');
    img.hidden = true;
    const caption = add(sheet,'p');
    caption.textContent = t('Choose a baseline to locate changes in the drawings.','选择基线工程，查看每处改动。');
    const choose = (label, id) => {
      const row = add(inspector,'label',label);
      const input = add(row,'input');
      input.id = id;
      input.type = 'file';
      input.accept = '.json,application/json';
      input.onchange = compare;
      return input;
    };
    const baseline = choose(t('Original project','基线工程'),'review-before');
    add(inspector,'p',t('Current edit · ','当前修改 · ')+FILENAME);
    const policy = choose(t('Expected changes (optional)','预期变更规则（可选）'),'review-rule');
    const status = add(inspector,'h3',t('No comparison yet','尚未比较'));
    status.setAttribute('role','status');
    const restore=button(inspector,t('Save original as a new project…','将基线恢复为新工程…'),()=>{});
    const replay=button(inspector,t('Download change replay','下载变更回放'),()=>{});
    replay.className='download-replay';
    replay.hidden=true;
    restore.className='restore-copy';
    restore.hidden=true;
    const changes = add(inspector,'div','','review-changes');
    inspector.append(restore);
    const details = add(inspector,'details');
    details.hidden = true;
    let side = 1, projection = VIEWMODE === 'top' ? 'top' : 'iso';
    let answer, selected, url, controller, sequence = 0, zoom = 1;
    const old = button(controls,t('Original','原图'),()=>{side=0; draw();});
    const edited = button(controls,t('Current','修改稿'),()=>{side=1; draw();});
    const view = button(controls,'',()=>{projection=projection==='iso'?'top':'iso';draw();});
    const magnify = button(controls,'',()=>{zoom=zoom===1?2:1;draw();});
    const current = {version:1, format:LANG, ...snapshot()};
    const version = designRevision;
    const stillCurrent = () => version===designRevision && current.source===srcEl.value &&
      JSON.stringify(current.layout_state)===stateKey() && designIsCurrent();
    const wipe = () => {
      controller?.abort();
      sequence++;
      answer=selected=null;
      changes.replaceChildren();
      details.hidden=true;
      details.replaceChildren();
      controls.hidden=img.hidden=restore.hidden=replay.hidden=true;
      img.removeAttribute('src');
      if (url) URL.revokeObjectURL(url);
      url=null;
      caption.textContent='';
    };
    const stale = () => {
      wipe();
      status.textContent=t('The edit changed. Close and compare again.','工程已修改，请关闭并重新比较。');
    };
    const watch=()=>{if(!stillCurrent())stale();};
    srcEl.addEventListener('input',watch);
    document.addEventListener('studio-rendered',watch);
    dialog.addEventListener('keydown',e=>e.stopPropagation());
    dialog.onclose=()=>{
      wipe();
      srcEl.removeEventListener('input',watch);
      document.removeEventListener('studio-rendered',watch);
      dialog.remove();
      document.querySelector('#file-menu summary').focus();
    };
    document.body.append(dialog);
    controls.hidden=true;
    dialog.showModal();
    if(!stillCurrent()||selectionSession?.pending()||saveState==='saving'){
      status.textContent=t('Finish the pending edit or save before comparing.','请先完成当前编辑或保存，再比较。');
      baseline.disabled=policy.disabled=true;
    }

    async function compare(){
      wipe();
      if(!stillCurrent())return stale();
      const file=baseline.files[0],rule=policy.files[0];
      if(!file){ status.textContent=t('Choose the original project.','请选择基线工程。');return; }
      const id=sequence;
      controller=new AbortController();
      const signal=controller.signal;
      const active=()=>dialog.open&&id===sequence&&!signal.aborted;
      status.textContent=t('Replaying both projects…','正在重放两个工程…');
      try{
        // Send the original JSON. In particular, never silently discard
        // duplicate policy keys by parsing and reserializing a rules file.
        if(file.size>32*1024*1024 || rule?.size>1024*1024)throw Error(t('Choose a smaller file.','文件过大，请选择较小的文件。'));
        const [a,b]=await Promise.all([file.text(),rule?.text()]);
        const original=JSON.parse(a);
        if(rule)JSON.parse(b);
        if(!active())return;
        const body='{"before":'+a+',"after":'+JSON.stringify(current)+(rule?',"expect":'+b:'')+'}';
        const response=await studioRequest('/api/review',{method:'POST',headers:{'Content-Type':'application/json'},body,signal});
        if(!response.ok)throw Error(await response.text());
        const data=await response.json();
        if(!active())return;
        if(!stillCurrent())return stale();
        answer=data;
        restore.hidden=false;
        restore.onclick=()=>{
          if(!active()||!stillCurrent())return stale();
          saveNewProject(original,file.name.replace(/\.isotopo\.json$/i,'')+'-restored.isotopo.json',true);
        };
        const changes=(data.result.report||data.result).connections;
        replay.hidden=!(changes.added?.length||changes.removed?.length);
        replay.disabled=false;
        replay.onclick=async()=>{
          if(!active()||!stillCurrent())return stale();
          replay.disabled=true;
          try{
            const file=await studioRequest('/api/review?download=changes',{method:'POST',headers:{'Content-Type':'application/json'},body,signal});
            if(!file.ok)throw Error((await file.text()).trim());
            const zip=await file.blob();
            if(active()&&stillCurrent())downloadBlob(zip,'changes.zip');
          }catch(e){
            if(active())caption.textContent=e.message;
          }finally{if(active())replay.disabled=false}
        };
        list(data.result);
      }catch(err){
        if(!active())return;
        wipe();
        status.textContent=t('Cannot compare. ','无法比较。')+err.message;
      }
    }

    function list(result){
      const report=result.report||result, edges=report.connections;
      const arrow=e=>e.from+' → '+e.to;
      const items=[];
      const names=new Map();
      for(const svg of answer.views.iso){
        const frame=new DOMParser().parseFromString(svg,'image/svg+xml');
        for(const node of frame.querySelectorAll('[data-part-id]')){
          const text=node.querySelector('text')?.textContent.trim();
          if(text)names.set(node.dataset.partId,text);
        }
      }
      function name(ref){
        const id=ref.split('.port-')[0].split('/').pop();
        return names.get(id)||id;
      }
      function item(title,key,which=1,explanation=''){
        items.push({title,key,which,explanation});
      }
      const missing = issue => issue.rule.startsWith('connections.') && issue.expected>issue.actual;
      const violations = [...(result.violations||[])].sort((a,b)=>Number(missing(a))-Number(missing(b)));
      for(const issue of violations){
        // First locate an actual unexpected connection. Never draw a
        // missing expected endpoint as though it were present.
        const removed=issue.rule==='connections.remove';
        const mismatch=missing(issue);
        const explain=value=>typeof value==='object'&&value!==null?t('changed','有变化'):String(value);
        const detail=t('Expected ','预期 ')+explain(issue.expected)+t(' · Actual ',' · 实际 ')+explain(issue.actual);
        const trace=issue.object.split(' → ').map(name).join(' → ');
        const title=({
          'connections.remove':mismatch?t('Still connected','仍然连接'):t('Unexpected removal','意外移除'),
          'connections.add':mismatch?t('Missing link','缺少连线'):t('Unexpected link','意外接线'),
          'preserve.routes':t('Route changed','路线变化'),
          'preserve.positions':t('Position changed','位置变化'),
          'nodes.labels':t('Different label','标签不符'),
        })[issue.rule]||issue.rule;
        item(title+' · '+trace,issue.object,Number(removed===mismatch),detail);
      }
      const reported = key=>items.some(row=>row.key===key);
      for(const e of edges.added||[])if(!reported(arrow(e)))item(t('+ Connected','＋ 新增连线'),arrow(e));
      for(const e of edges.removed||[])if(!reported(arrow(e)))item(t('− Disconnected','− 移除连线'),arrow(e),0);
      for(const e of edges.changed||[])item(t('Style changed','连线样式修改'),arrow(e));
      for(const id of report.nodes.added||[])item(t('+ Added','＋ 新增节点'),id);
      for(const id of report.nodes.removed||[])item(t('− Removed','− 移除节点'),id,0);
      for(const node of report.nodes.changed||[])item(node.fields.join(', '),node.id);
      for(const node of report.nodes.moved||[])item(t('Moved','位置改变'),node.id);
      for(const field of report.project_fields||[])item(t('Project','工程'),field);
      for(const e of report.routes.changed||[])if(!reported(arrow(e)))item(t('Rerouted','重新布线'),arrow(e));
      for(const e of report.routes.unverified||[])item(t('Not verified','未核验'),arrow(e),1,e.reason);
      status.textContent=({
        pass:t('Matches the rule','符合规则'),
        violation:t('Outside the rule','超出规则范围'),
        unverified:t('Incomplete evidence','证据不足')
      })[result.status]||(items.length?t('Changes','变更'):t('No changes','没有变更'));
      add(details,'summary',t('Preserved links and diagnostics','保留的连线与诊断'));
      add(details,'p',String(edges.preserved)+t(' connections preserved',' 条连线保留'));
      for(const [key,label] of [['before',t('Original','基线')],['after',t('Current','当前')]]){
        for(const issue of [...(report[key].issues||[]),...(report[key].defects||[])])add(details,'p',label+' · '+issue.message);
      }
      details.hidden=false;
      controls.hidden=false;
      for(const entry of items){
        const row=button(changes,entry.title,()=>{
          selected=entry; side=entry.which; draw();
        });
        add(row,'code',entry.key);
        if(entry.explanation)add(row,'small',entry.explanation);
        entry.row=row;
      }
      if(items.length)items[0].row.click();else draw();
    }

    function draw(){
      if(!answer||!stillCurrent())return stale();
      const views=answer.views[projection];
      old.setAttribute('aria-pressed',String(!side));
      edited.setAttribute('aria-pressed',String(!!side));
      view.textContent=projection==='iso'?t('Top view','平面图'):t('Isometric','等距图');
      magnify.textContent=zoom===1?t('Zoom in','放大'):t('Fit','适应窗口');
      for(const node of changes.children)node.setAttribute('aria-pressed',String(node===selected?.row));
      img.hidden=true;
      if(!views.every(Boolean)){
        caption.textContent=t('No comparable geometry for this view. See the endpoint list.','此视图没有可比较的几何信息，请查看端点列表。');
        return;
      }
      const frames=views.map(text=>{
        const svg=new DOMParser().parseFromString(text,'image/svg+xml').documentElement;
        const [x,y,w,h]=svg.getAttribute('viewBox').trim().split(/[ ,]+/).map(Number);
        const tx=Number(svg.getAttribute('data-scene-tx')),ty=Number(svg.getAttribute('data-scene-ty'));
        return {svg,tx,ty,x:x-tx,y:y-ty,w,h};
      });
      const {svg,tx,ty}=frames[side];
      const left=Math.min(...frames.map(f=>f.x)),top=Math.min(...frames.map(f=>f.y));
      const width=Math.max(...frames.map(f=>f.x+f.w))-left,height=Math.max(...frames.map(f=>f.y+f.h))-top;
      const bounds=[left+tx,top+ty,width,height];
      svg.setAttribute('viewBox',bounds.join(' '));
      svg.setAttribute('width',width);
      svg.setAttribute('height',height);
      const bg=svg.querySelector('[data-layer="canvas-bg"]');
      if(bg)['x','y','width','height'].forEach((name,i)=>bg.setAttribute(name,bounds[i]));
      const key=selected?.key||'';
      const [from,to]=key.split(' → ').map(k=>k.split('.port-')[0].split('/').pop());
      const paths=[...svg.querySelectorAll('path[data-connector]')];
      const matched=paths.filter(path=>path.dataset.from===from&&path.dataset.to===to);
      const nodes=[...svg.querySelectorAll('[data-part-id]')];
      const found=to?matched.length===1:nodes.some(node=>node.dataset.partId===from);
      const focal = found && to ? matched[0] : null;
      let centerX=0.5, centerY=0.5, scale=zoom;
      if (focal && zoom>1) {
        const coords=focal.getAttribute('d').match(/-?\d+(?:\.\d+)?/g)?.map(Number)||[];
        const xs=coords.filter((_,i)=>i%2===0), ys=coords.filter((_,i)=>i%2===1);
        if(xs.length && ys.length){
          centerX=(.5*(Math.min(...xs)+Math.max(...xs))-bounds[0])/width;
          centerY=(.5*(Math.min(...ys)+Math.max(...ys))-bounds[1])/height;
          scale=Math.min(zoom,width/(Math.max(...xs)-Math.min(...xs)+width*.22),height/(Math.max(...ys)-Math.min(...ys)+height*.22));
          scale=Math.max(1.15,scale);
        }
      }
      if(found){
        for(const path of paths){
          if(path===matched[0]){
            // Preserve the size of markers whose dimensions are stroke-relative.
            if(path.hasAttribute('marker-end')){
              const halo=path.cloneNode(false);
              halo.removeAttribute('marker-end');
              halo.removeAttribute('data-connector');
              halo.setAttribute('stroke-width',String(Number(path.getAttribute('stroke-width'))+6));
              halo.setAttribute('opacity','0.32');
              path.before(halo);
              if(!side)path.setAttribute('stroke-dasharray','18 9');
              continue;
            }
            const stroke=Number(path.getAttribute('stroke-width'));
            path.setAttribute('stroke-width',Math.max(7,stroke*1.55));
            if(!side)path.setAttribute('stroke-dasharray','24 14');
          }else path.setAttribute('opacity','0.44');
        }
        for(const node of nodes)if(![from,to].includes(node.dataset.partId))node.setAttribute('opacity','0.46');
      }
      caption.textContent=(side?t('Current','修改稿'):t('Original','基线'))+
        (key?' · '+key:'')+(key&&!found?t(' · No unique match in this view',' · 此图中没有唯一匹配对象'):'');
      img.alt=caption.textContent;
      img.style.width=scale*100+'%';
      img.style.height=scale*100+'%';
      const next=URL.createObjectURL(new Blob([new XMLSerializer().serializeToString(svg)],{type:'image/svg+xml'}));
      if(url)URL.revokeObjectURL(url);
      url=next;
      img.onload=()=>{
        if(url!==next)return;
        const ratio=Math.min(img.clientWidth/width,img.clientHeight/height);
        picture.scrollLeft=(img.clientWidth-picture.clientWidth)/2+(centerX-.5)*width*ratio;
        picture.scrollTop=(img.clientHeight-picture.clientHeight)/2+(centerY-.5)*height*ratio;
      };
      img.src=next;
      img.hidden=false;
    }
  }
})();
