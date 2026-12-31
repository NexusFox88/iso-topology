
// A trial is deliberately detached. The only way back to live editing is
// reopening a file. An old draft must never end up in the original.
function saveNewProject(project, suggested, restore=false){
  const zh=UILANG==='zh';
  const dialog=document.createElement('dialog');
  dialog.id='new-project-copy';
  dialog.setAttribute('aria-labelledby','copy-title');
  const add=(tag,label)=>{
    const el=document.createElement(tag);
    el.textContent=label;
    dialog.append(el);
    return el;
  };
  add('h2',restore?(zh?'恢复为新工程':'Restore to a new file'):(zh?'另存为新工程':'Save a new project')).id='copy-title';
  add('p',zh?'新工程将保存在当前工程旁边。原文件保持不变。':'Creates a new file next to '+FILENAME+'. Existing files are never replaced.');
  add('label',zh?'文件名':'File name').htmlFor='copy-filename';
  const input=add('input','');
  input.id='copy-filename';
  input.value=suggested;
  const feedback=add('p','');
  feedback.setAttribute('role','status');
  const cancel=add('button',zh?'取消':'Cancel');
  const confirm=add('button',zh?'保存副本':'Save copy');
  cancel.onclick=()=>dialog.close();
  dialog.onclose=()=>dialog.remove();
  dialog.oncancel=event=>{if(cancel.disabled)event.preventDefault();};
  dialog.onkeydown=e=>{
    e.stopPropagation();
    if(e.key==='Enter'&&e.target===input){e.preventDefault();confirm.click();}
  };
  confirm.onclick=async()=>{
    cancel.disabled=confirm.disabled=input.disabled=true;
    feedback.textContent=zh?'正在检查工程…':'Checking the project…';
    try{
      const response=await studioRequest('/api/project-copy',{method:'POST',headers:{'Content-Type':'application/json'},
        body:JSON.stringify({name:input.value,project:{...project,source:fileBinding.sourceForDisk(project.source)}})});
      if(response.status===409)throw Error(zh?'文件已存在，请改用其他名称。':'File exists. Choose another name.');
      if(!response.ok)throw Error(await response.text());
      const {name}=await response.json();
      if(!restore&&copySession){
        copySession.saved=JSON.stringify({source:project.source,layout_state:project.layout_state});
        copySession.name=name;
        updateSavePolicy();
      }
      const changed=!restore&&(srcEl.value!==project.source||JSON.stringify(project.layout_state)!==stateKey());
      feedback.textContent=(zh?'已保存 ':'Saved ')+name+(changed?
        (zh?'。之后的修改尚未保存。':'. Newer edits are still unsaved.'):
        (zh?'。重新打开该文件即可继续编辑。':'. Open this file in Studio to edit it directly.'));
      confirm.hidden=true;
      cancel.textContent=zh?'完成':'Done';
      cancel.disabled=false;
      cancel.focus();
    }catch(error){
      feedback.textContent=error.message;
      cancel.disabled=confirm.disabled=input.disabled=false;
      input.focus();
    }
  };
  document.body.append(dialog);
  dialog.showModal();
  input.focus();
  input.setSelectionRange(0,Math.max(0,input.value.length-'.isotopo.json'.length));
}

(function setupCopy(){
  if(!DESIGN_MODE||!location.protocol.startsWith('http'))return;
  const trial=document.getElementById('try-copy');
  const save=document.getElementById('save-copy');
  const note=document.querySelector('#file-menu p');
  const summary=document.querySelector('#file-menu summary');
  const target=FILENAME.replace(/\.isotopo\.json$/i,'')+'-copy.isotopo.json';
  trial.hidden=save.hidden=false;
  function ready(){
    if(syncing||!designIsCurrent()||selectionSession?.pending()){
      setStatus('err',UILANG==='zh'?'请等待预览和保存完成':'Finish the current edit or save first.');
      return false;
    }
    return true;
  }
  trial.onclick=()=>{
    if(!ready()||copySession)return;
    copySession={start:snapshot(),saved:null};
    trial.hidden=true;
    document.getElementById('overwrite').hidden=true;
    note.removeAttribute('data-i18n');
    note.textContent=UILANG==='zh'?'副本只在本页编辑。另存为新工程后再关闭本页。':'This copy lives in this tab. Save a new project before closing.';
    summary.textContent=(UILANG==='zh'?'试改 · ':'Copy · ')+FILENAME;
    summary.title=note.textContent;
    updateSavePolicy();
    summary.focus();
  };
  save.onclick=()=>{
    if(ready())saveNewProject({version:1,format:LANG,requirements:projectRequirements||undefined,...snapshot()},target);
  };
  window.addEventListener('beforeunload',event=>{
    if(!copySession)return;
    if(JSON.stringify(snapshot())!==(copySession.saved||JSON.stringify(copySession.start))||selectionSession?.pending()){
      event.preventDefault();
      event.returnValue='';
    }
  });
})();
