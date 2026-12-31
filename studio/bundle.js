// Project delivery is a snapshot. A late response may never replace a newer
// preview or authorize the download of a different route.
(function setupBundle(){
  const trigger=document.getElementById('bundleexport');
  if(!trigger||!DESIGN_MODE||!location.protocol.startsWith('http'))return;
  const t=(en,zh)=>UILANG==='zh'?zh:en;
  trigger.hidden=false;
  trigger.textContent=t('Both views + project…','两种视图与工程…');
  trigger.onclick=async()=>{
    if(selectionSession&&!await selectionSession.flush())return;
    if(!designIsCurrent()||document.getElementById('bundle-preview'))return;
    document.getElementById('export-menu').open=false;
    const project={version:1,format:LANG,requirements:projectRequirements||undefined,source:srcEl.value,layout_state:structuredClone(layoutState)};
    const revision=designRevision;
    const modal=document.createElement('dialog');
    modal.id='bundle-preview';
    modal.setAttribute('aria-labelledby','bundle-title');
    const add=(parent,tag,txt,cls)=>{
      const el=document.createElement(tag);
      if(txt)el.textContent=txt;
      if(cls)el.className=cls;
      parent.append(el);
      return el;
    };
    const button=(parent,text,fn)=>{
      const b=add(parent,'button',text);
      b.type='button';
      b.onclick=fn;
      return b;
    };
    const header=add(modal,'div','','review-head');
    add(header,'h2',t('Export project','导出工程')).id='bundle-title';
    const download=button(header,t('Download ZIP','下载 ZIP'),()=>request(true));
    download.className='bundle-download';
    button(header,t('Close','关闭'),()=>modal.close());
    const grid=add(modal,'div','','review-grid');
    const sidebar=add(grid,'section','','review-index');
    const sheet=add(grid,'section','','review-sheet');
    const actions=add(sheet,'div','','review-actions');
    const picture=add(sheet,'div','','review-picture');
    const img=add(picture,'img');
    const status=add(sheet,'p');
    status.setAttribute('role','status');
    let mode=VIEWMODE==='top'?'top':'iso',zoom=1,link='',generation=0,preview=null,controller,timer;
    const iso=button(actions,t('Isometric','等距图'),()=>show('iso'));
    const top=button(actions,t('Top view','平面图'),()=>show('top'));
    const fit=button(actions,t('Fit','适应窗口'),()=>scale(1));
    const smaller=button(actions,'−',()=>scale(zoom/1.4));
    const larger=button(actions,'+',()=>scale(zoom*1.4));
    larger.setAttribute('aria-label',t('Zoom in','放大'));
    smaller.setAttribute('aria-label',t('Zoom out','缩小'));
    const viewer=add(picture,'iframe');
    viewer.setAttribute('sandbox','allow-scripts');
    viewer.title=t('Follow an object between views','跨视图定位对象');
    const locate=button(actions,t('Follow object','定位对象'),()=>{
      if(!preview?.locator)return;
      img.hidden=true;
      viewer.hidden=false;
      viewer.srcdoc=preview.locator;
      locate.setAttribute('aria-pressed','true');
      for(const b of [top,iso])b.setAttribute('aria-pressed','false');
      fit.disabled=smaller.disabled=larger.disabled=true;
    });
    viewer.hidden=locate.hidden=true;
    picture.tabIndex=0;
    function scale(z){
      zoom=Math.max(1,Math.min(6,z));
      img.style.width=img.style.height=(100*zoom)+'%';
      smaller.disabled=fit.disabled=zoom<=1;
      larger.disabled=zoom>=6;
      picture.scrollTo((picture.scrollWidth-picture.clientWidth)/2,(picture.scrollHeight-picture.clientHeight)/2);
    }
    const audience=add(sidebar,'select');
    audience.id='audience-view';
    audience.setAttribute('aria-label',t('Audience view','读者视图'));
    audience.hidden=true;
    audience.onchange=()=>show(audience.value?'view-'+audience.value:'iso');
    const rules=add(sidebar,'details');
    add(rules,'summary',t('Add audience views','添加读者视图'));
    add(rules,'p',t('Choose what to show. The ZIP keeps the full project. Share just the SVG with your audience.','选择要展示的内容。ZIP 包含完整工程，对外分享时可单独发送 SVG。'));
    const projection=add(rules,'select');
    projection.setAttribute('aria-label',t('View type','视图类型'));
    projection.add(new Option(t('Isometric','等距图'),'iso'));
    projection.add(new Option(t('Top view','平面图'),'top'));
    const items=add(rules,'div','','view-parts');
    const custom=add(rules,'details');
    add(custom,'summary',t('Edit or paste views.yaml','编辑或粘贴 views.yaml'));
    const spec=add(custom,'textarea');
    spec.id='audience-spec';
    spec.setAttribute('aria-label',t('View definitions','视图定义'));
    spec.rows=7;
    spec.placeholder='version: 1\nviews:\n  - name: briefing\n    projection: iso';
    spec.oninput=()=>update(450);
    const create=button(rules,t('Add view','添加视图'),()=>{
      const include=[...items.querySelectorAll('input:checked')].map(box=>box.value);
      const views=Object.keys(preview?.named||{});
      let n=views.length+1;
      while(views.includes('audience-'+n))n++;
      const name='audience-'+n;
      const title=t('View ','视图 ')+n;
      const existing=spec.value.trim();
      // Only append to our generated block format. Handwritten YAML stays
      // verbatim and can always be edited directly in the advanced input.
      if(existing&&existing!==generated){custom.open=true;spec.focus();return}
      const selection=include.length&&include.length!==items.children.length?'\n    include: '+JSON.stringify(include):'';
      generated=(existing||'version: 1\nviews:')+'\n  - name: '+name+'\n    title: '+title+'\n    projection: '+projection.value+selection;
      spec.value=generated;
      mode='view-'+name;
      update();
    });
    let generated='';
    items.onchange=()=>{create.disabled=!items.querySelector('input:checked')};
    let originalSummary='';
    function show(view){
      mode=view;
      viewer.hidden=true;
      viewer.removeAttribute('srcdoc');
      locate.setAttribute('aria-pressed','false');
      locate.hidden=!preview?.locator;
      iso.setAttribute('aria-pressed',mode==='iso');
      top.setAttribute('aria-pressed',mode==='top');
      if(!preview)return;
      const name=mode.startsWith('view-')?mode.slice(5):'';
      audience.value=name;
      const selected=preview.manifest.audiences?.[name];
      status.textContent=selected?selected.title+' · '+selected.nodes.length+t(' objects',' 个对象')+' · '+selected.connections.length+t(' connections',' 条连接'):originalSummary;
      if(link)URL.revokeObjectURL(link);
      link=URL.createObjectURL(new Blob([name?preview.named[name]:preview[mode]],{type:'image/svg+xml'}));
      img.src=link;
      img.alt=status.textContent;
      img.hidden=false;
      scale(1);
    }
    add(sidebar,'label',t('Highlight a route','突出一条路径')).htmlFor='route-choice';
    const choice=add(sidebar,'select');
    choice.id='route-choice';
    choice.add(new Option(t('Whole diagram','全图'),'all'));
    choice.add(new Option(t('Start and end','选择起点与终点'),'auto'));
    choice.add(new Option(t('Pick connections in order','按顺序选择连线'),'manual'));
    const auto=add(sidebar,'div','','route-endpoints');
    const from=add(auto,'select'),to=add(auto,'select');
    from.setAttribute('aria-label',t('Start','起点'));
    to.setAttribute('aria-label',t('End','终点'));
    const manual=add(sidebar,'div','','route-manual');
    const next=add(manual,'select');
    next.setAttribute('aria-label',t('Next connection','下一条连线'));
    let links=[],steps=[];
    const back=button(manual,t('Undo last connection','撤销上一条'),()=>{steps.pop();update()});
    const path=add(manual,'ol');
    choice.onchange=()=>{steps=[];update()};
    from.onchange=to.onchange=()=>update();
    next.onchange=()=>{if(next.value!==''){steps.push(Number(next.value));update()}};
    add(sidebar,'label',t('What changed?','改了什么？')).htmlFor='bundle-note';
    const note=add(sidebar,'textarea');
    note.id='bundle-note';
    note.rows=3;
    note.maxLength=400;
    note.placeholder=t('Optional note for the reader','可选，写给接手的人');
    note.oninput=()=>update(350);
    const details=add(sidebar,'details');
    const files=add(details,'summary');
    const list=add(details,'div','','bundle-list');
    const findings=add(sidebar,'details');
    const count=add(findings,'summary');
    const issues=add(findings,'div');

    add(sidebar,'p',t('Includes both original views. A route follows the connections you drew.','保留两张完整原图。路径仅表示图中已声明的连接。'));
    function selection(){
      if(choice.value==='manual')return {edges:steps};
      if(choice.value==='auto')return {from:from.value,to:to.value};
      return {};
    }
    function reset(){
      generation++;
      clearTimeout(timer);
      controller?.abort();
      download.disabled=true;
      preview=null;
      audience.hidden=true;
      create.disabled=true;
      viewer.hidden=locate.hidden=img.hidden=true;
      viewer.removeAttribute('srcdoc');
      details.hidden=findings.hidden=true;
    }
    function update(wait=0){
      reset();
      auto.hidden=choice.value!=='auto';
      manual.hidden=choice.value!=='manual';
      if(!manual.hidden){
        path.replaceChildren();
        for(const i of steps)add(path,'li',links[i].from+' → '+links[i].to);
        back.disabled=!steps.length;
        const last=steps.length?links[steps.at(-1)].target:'';
        next.replaceChildren(new Option(t('Choose a connection…','选择一条连线…'),''));
        for(const e of links)if(!last||last===e.source)next.add(new Option('#'+e.index+'  '+e.from+' → '+e.to,e.index));
        next.disabled=next.options.length===1;
        if(!steps.length){status.textContent=t('Select the first connection.','请选择第一条连线。');return}
      }
      if(!auto.hidden&&(!from.value||!to.value)){status.textContent=t('Choose both endpoints.','请选择起点和终点。');return}
      status.textContent=t('Checking both views…','正在检查两张图…');
      timer=setTimeout(()=>request(false),wait);
    }
    function current(id){
      return modal.open&&id===generation&&revision===designRevision&&project.source===srcEl.value&&designIsCurrent();
    }
    async function request(save){
      const id=++generation;
      controller?.abort();
      controller=new AbortController();
      download.disabled=true;
      try{
        const response=await studioRequest('/api/bundle',{method:'POST',headers:{'Content-Type':'application/json'},
          body:JSON.stringify({project:{...project,source:fileBinding.sourceForDisk(project.source)},views:spec.value.trim()?spec.value:undefined,selection:selection(),note:note.value,approved:save?preview.revision:''}),signal:controller.signal});
        if(!response.ok)throw new Error((await response.text()).trim());
        if(save){
          const file=await response.blob();
          if(current(id))downloadBlob(file,FILENAME.replace(/\.isotopo\.json$/i,'')+'-views.zip');
          return;
        }
        const data=await response.json();
        if(!current(id))return;
        preview=data;
        const m=data.manifest;
        const graph=m.views.top;
        const label=id=>graph.labels[id]||id;
        if(!links.length){
          links=data.links;
          choice.disabled=!links.length;
          const ids=[...new Set(links.flatMap(e=>[e.source,e.target]))];
          for(const [el,placeholder] of [[from,t('Start','起点')],[to,t('End','终点')]]){
            el.replaceChildren(new Option(placeholder,''));
            for(const key of ids)el.add(new Option(label(key)===key?key:label(key)+' · '+key,key));
          }
        }
        const route=m.highlight||[];
        originalSummary=route.length?[links[route[0]].source,...route.map(i=>links[i].target)].map(label).join(' → '):
          graph.nodes.length+t(' objects  ·  ',' 个对象  ·  ')+links.length+t(' connections',' 条连接');
        if(!items.childElementCount){
          for(const id of graph.nodes){
            const line=add(items,'label');
            const box=add(line,'input');
            box.type='checkbox';
            box.value=id;
            box.checked=true;
            add(line,'span',label(id));
          }
        }
        const manualViews=spec.value.trim()&&spec.value.trim()!==generated;
        projection.hidden=items.hidden=create.hidden=!!manualViews;
        create.disabled=!items.querySelector('input:checked')||Object.keys(data.named||{}).length>=12;
        const audiences=Object.entries(m.audiences||{});
        audience.replaceChildren(new Option(t('Full project','完整工程'),''));
        for(const [name,v] of audiences)audience.add(new Option(v.title,name));
        audience.hidden=!audiences.length;
        show(mode.startsWith('view-')&&!data.named[mode.slice(5)]?'iso':mode);
        list.replaceChildren();
        const names=Object.keys(m.sha256).concat('manifest.json');
        files.textContent=names.length+t(' files in this ZIP',' 个交付文件');
        for(const name of names)add(list,'div',name);
        add(list,'p','iso-topology '+m.isotopo);
        details.hidden=false;
        issues.replaceChildren();
        for(const [area,items] of [['',m.issues],['ISO',m.views.iso.defects],['TOP',graph.defects],...audiences.map(([name,v])=>[name,[...(v.issues||[]),...(v.defects||[])]])]){
          for(const item of items||[])add(issues,'p',[area,item.path||item.location,item.message].filter(Boolean).join(' · '));
        }
        count.textContent=issues.childElementCount+t(issues.childElementCount===1?' item to review':' items to review',' 项待检查');
        findings.hidden=!issues.childElementCount;
      }catch(err){
        if(!current(id))return;
        const msg=err.message;
        status.textContent=msg.startsWith('multiple routes')?t('Several routes. Pick connections in order.','有多条路线，请按顺序选择连线。'):
          msg.startsWith('no directed')?t('No path in this direction. Try reversing the endpoints.','这个方向没有路径，请尝试交换起终点。'):msg;
      }finally{
        if(current(id))download.disabled=!preview;
      }
    }
    modal.addEventListener('keydown',e=>e.stopPropagation());
    modal.addEventListener('close',()=>{
      reset();
      if(link)URL.revokeObjectURL(link);
      modal.remove();
      document.querySelector('#export-menu summary').focus();
    },{once:true});
    document.body.append(modal);
    modal.showModal();
    update();
  };
})();
