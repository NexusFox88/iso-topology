/* ── export the CURRENT render (incl. unsaved edits) ───────────── */
function currentSVG(){
  if(zoomer.querySelector('[data-empty-scene]'))return '';
  const el=zoomer.querySelector('svg'); if(!el) return '';
  const c=el.cloneNode(true);
  c.querySelectorAll('[data-edge-hit],[data-seg-handle],#conn-handles,#conn-rubber').forEach(el=>el.remove());
  c.querySelectorAll('path[data-connector]').forEach(p=>{p.classList.remove('edge-hover','pinned','dragging');p.style.removeProperty('cursor');if(!p.getAttribute('class'))p.removeAttribute('class');if(!p.getAttribute('style'))p.removeAttribute('style');});
  c.querySelectorAll('[data-part-id]').forEach(g=>{
    g.classList.remove('hi','selected-node','sel','dragging','drop-target');
    if(!g.getAttribute('class')) g.removeAttribute('class');
    g.style.removeProperty('cursor');
    if(!g.getAttribute('style')) g.removeAttribute('style');
  });
  return c.outerHTML;
}
function exportName(ext){
  return FILENAME.replace(/\.[a-z0-9]+$/i,'')+(dirty?'.edited':'')+'.'+ext;
}
function downloadBlob(blob,name){
  const a=document.createElement('a');
  a.href=URL.createObjectURL(blob); a.download=name; a.click();
  setTimeout(()=>URL.revokeObjectURL(a.href),5000);
}
async function exportSVG(){
  if(selectionSession&&!await selectionSession.flush()){showWorkspacePane('properties');return;}
  if(!designIsCurrent())return;
  const sv=currentSVG(); if(!sv) return;
  downloadBlob(new Blob([sv],{type:'image/svg+xml'}),exportName('svg'));
}
async function exportPNG(){
  if(selectionSession&&!await selectionSession.flush()){showWorkspacePane('properties');return;}
  if(!designIsCurrent())return;
  const sv=currentSVG(); if(!sv) return;
  const url=URL.createObjectURL(new Blob([sv],{type:'image/svg+xml'}));
  const name=exportName('png');
  const img=new Image();
  img.onload=()=>{
    const c=document.createElement('canvas');
    c.width=img.width*2; c.height=img.height*2;
    try {
      const ctx=c.getContext('2d');
      if (!ctx) return;
      ctx.scale(2,2);
      ctx.drawImage(img,0,0);
      c.toBlob(b=>{if(b)downloadBlob(b,name);},'image/png');
    } finally {
      URL.revokeObjectURL(url);
    }
  };
  img.onerror=()=>URL.revokeObjectURL(url);
  img.src=url;
}

async function downloadCopy(){
  if(selectionSession&&!await selectionSession.flush()){showWorkspacePane('properties');return;}
  if(DESIGN_MODE){downloadBlob(new Blob([fileBinding.sourceForDisk(srcEl.value)],{type:'text/plain'}),FILENAME.replace(/\.isotopo\.json$/i,'')+'.'+LANG);return;}
  downloadBlob(new Blob([fileBinding.sourceForDisk(srcEl.value)],{type:'text/plain'}),FILENAME.replace(/(\.[a-z0-9]+)$/i,'.edited$1'));
}
async function downloadProject(){
  if(selectionSession&&!await selectionSession.flush()){showWorkspacePane('properties');return;}
 if(!DESIGN_MODE||!designIsCurrent())return;
 downloadBlob(new Blob([JSON.stringify({version:1,format:LANG,requirements:projectRequirements||undefined,source:fileBinding.sourceForDisk(srcEl.value),layout_state:layoutState},null,2)],{type:'application/json'}),FILENAME);
}
