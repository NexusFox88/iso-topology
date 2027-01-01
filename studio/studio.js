
"use strict";
const LANG={{LANGQ}}, PATH={{PATHQ}};
const FILENAME=PATH.split('/').pop();
const srcEl=document.getElementById('src'), hlEl=document.getElementById('hl'), gutEl=document.getElementById('gut');
let copySession=null;
const DRAFTKEY='isotopo-draft:'+PATH;
const projectRequirements=JSON.parse(document.getElementById('requirement-data')?.textContent||'null');
const designBootstrap=document.getElementById('design-state');
const DESIGN_MODE=!!designBootstrap;
let layoutState=DESIGN_MODE?JSON.parse(designBootstrap.textContent):null;
let designRevision=0,designValid=!!document.querySelector('#zoomer svg');
let acceptedDesignSource=srcEl.value,acceptedDesignLayout=stateKey();
function stateKey(){return JSON.stringify(layoutState);}
function snapshot(){return DESIGN_MODE?{source:srcEl.value,layout_state:JSON.parse(stateKey())}:srcEl.value;}
function restoreSnapshot(value){
 designRevision++;
 if(DESIGN_MODE&&value&&typeof value==='object'){srcEl.value=value.source;layoutState=value.layout_state;}
 else srcEl.value=value;
}
function persistDraft(){
 if(copySession)return;
 if(dirty) drafts.write(snapshot()); else drafts.clear();
}
function designIsCurrent(){return !DESIGN_MODE||(designValid&&srcEl.value===acceptedDesignSource&&stateKey()===acceptedDesignLayout);}
// All project requests submit history explicitly. Accept a response only while
// both the editor and layout still match the snapshot it was requested for.
async function studioFetch(url,init={}){
 if(init.method!=='POST'||(!DESIGN_MODE&&!init.appearance))return studioRequest(url,init);
 const source=srcEl.value,state=stateKey(),revision=designRevision;
 const current=()=>revision===designRevision&&srcEl.value===source&&stateKey()===state;
 const options={...init,body:JSON.stringify({source:init.body,previous:DESIGN_MODE?layoutState:undefined,appearance:init.appearance,reflow:!!init.reflow,readable:!!init.readable,purpose:init.purpose}),headers:{...init.headers,'Content-Type':'application/json'}};
 delete options.appearance;
 const response=await studioRequest(url,options),decode=response.json.bind(response);
 if(!response.ok&&current()){
  const message=await response.clone().text();
  if(current())showIssues([{severity:'error',path:'$',message}]);
 }
 response.json=async()=>{
  const data=await decode();
  if(!current()){
   const error=Error('Superseded by a newer edit');error.stale=true;throw error;
  }

  if(data.report){
   const zh=typeof UILANG!=='undefined'&&UILANG==='zh',notes=[...(data.issues||[])];
   for(const defect of data.report.defects||[]){
    if(defect.kind.startsWith('service-')||['content-fragmentation','content-tower','content-missing','content-weight','content-word-break','composition-aspect'].includes(defect.kind))notes.push({severity:defect.severity,path:defect.location||'$',message:defect.message});
    if(defect.kind==='connector-space'){
     const index=Number((defect.location||'').split(':')[1]);
     notes.push({severity:'warning',path:Number.isInteger(index)?`nodes.scene.connectors[${index}]`:'$',message:zh?'箭头前的直线空间偏紧。请放大检查，或重新整理布局。':'Limited space before the arrow. Zoom in to inspect, or recompose the layout.'});
    }
   }
   const width=data.report.display?.recommended_width,viewport=document.getElementById('viewport');
   if(width&&viewport&&width>viewport.clientWidth)notes.push({severity:'warning',path:'$',message:zh?`当前拟合视图为概览；建议以约 ${width}px 宽度查看文字。`:`This fitted view is an overview; inspect text at about ${width}px wide.`});
   data.issues=notes;
  }
  return data;
 };
 return response;
}

const staleEl=document.getElementById('stale');
// Only pages served with a file revision participate in conditional saves.
const diskRevision=document.querySelector('meta[name="isotopo-file"]')?.content;
const drafts = studioDraftStore(DRAFTKEY, DESIGN_MODE, () => localStorage);
const fileBinding = createStudioBinding(
  studioHTTPFile(studioRequest, LANG, DESIGN_MODE),
  {source: srcEl.defaultValue, layout: stateKey(), tag: diskRevision ? '"' + diskRevision + '"' : null},
  () => ({source: srcEl.value, layout: stateKey(), revision: designRevision}),
);
let dirty=false, saveState="saved", saveMessage="";
// A divergent draft from a previous session, kept for one-click recovery. The
// page DEFAULTS to the disk version — the draft is not auto-applied,
// so external edits to the file are visible on reload instead of being shadowed.
let pendingDraft=null;
function setDirty(d){
  dirty=DESIGN_MODE||d===undefined?fileBinding.dirty:d;
  d=dirty;
  saveState=d?"pending":"saved"; saveMessage="";
  updateSavePolicy();
  document.getElementById('discard').hidden=!d;
  if(DESIGN_MODE)document.querySelectorAll('[onclick="exportSVG()"],[onclick="exportPNG()"],#projectexport,#bundleexport,#motion-open').forEach(el=>el.disabled=!designIsCurrent());
  // any dirty-state change makes a leftover pending draft moot (a fresh edit
  // overwrote it; a revert/save resolved it) — drop the restore affordance.
  const r=document.getElementById('restore'); if(r) r.hidden=true;
}
function discardDraft(){
  if(copySession){pushUndo();applyHistory(copySession.start);return;}
  drafts.clear();
  if(location.hash.indexOf('#src=')===0){
    try{history.replaceState(null,'',location.pathname+location.search);}catch(_){}
  }
  pendingDraft=null;
  designRevision++;srcEl.value=fileBinding.baseline.source; if(DESIGN_MODE)layoutState=JSON.parse(fileBinding.baseline.layout); setDirty(false);
  buildMap(); paint(null);
  if(serverOK) rerender();
}
// Recover the previous-session draft the page chose NOT to auto-apply.
function restoreDraft(){
  if(pendingDraft==null) return;
  restoreSnapshot(pendingDraft); pendingDraft=null;
  setDirty();
  buildMap(); paint(null);
  if(serverOK) rerender();
}

/* ── UI language (i18n) ─────────────────────────────────────────────
   Default English; the header toggle flips to Chinese and back. Every
   visible UI string is keyed: static text via data-i18n / data-i18n-title
   on the element, dynamic text via L('key') at the call site. The choice
   persists in localStorage so it survives reloads. The DSL source the user
   edits is never touched — this is chrome only. */
const I18N={
  en:{
    privacy:"Privacy", privacy_scope:"Shared by the CLI, MCP server and Studio for this user.",
    privacy_share:"Share usage statistics", privacy_notice:"Usage statistics are on by default. Diagrams and prompts are excluded.",
    privacy_manage:"Turn off", privacy_dismiss:"Dismiss", privacy_done:"Done", privacy_policy:"Privacy policy ↗",
    privacy_excluded:"Reports exclude diagrams, prompts, file paths and error messages.",
    privacy_more:"What gets sent?", privacy_fields:"Each event includes a random installation ID, interface, operation, result, app version, OS and CPU architecture.",
    privacy_destination:"Cloudflare sees the connection IP and forwards events to PostHog US with a placeholder IP. Turning this off removes the local ID and leaves past events intact.",
    privacy_on:"On · A random installation ID links reports.", privacy_off:"Off · No usage statistics are sent.",
    privacy_block:"Reporting paused by", privacy_error:"Couldn’t verify the setting. Run isotopo telemetry status.", privacy_wait:"Checking…",
    nodes:"Nodes", issues:"Issues", no_issues:"No issues in the current render.", properties:"Properties", source:"Source", inspector:"Inspector", export:"Export", add_node:"Add node", canvas_workspace:"Canvas", undo:"Undo (⌘Z)", redo:"Redo (⌘⇧Z)",
    canvas_title:"Your diagram", selection_empty:"Select a node or connection to edit its properties.", canvas_settings:"Canvas & background",
    guide_move:"Move around", guide_move_detail:"Drag empty canvas to pan. Scroll to zoom.", guide_edit:"Edit an object", guide_edit_detail:"Select to resize or change direction. Double-click for all settings.", guide_connect:"Connect nodes", guide_connect_detail:"Hover a node, then drag its connection handle to another node.",
    readable_project:"Recompose for reading", deliver_project:"Check and export revision", delivery_wait:"Checking saved project…", delivery_stale:"Save your changes before exporting.", delivery_error:"Export blocked", try_copy:"Try edits on a copy", save_copy:"Save a new project…", compare_project:"Compare versions…", exp_project:"Project file", recompose:"Recompose", purpose:"Use", purpose_overview:"README overview", purpose_explanation:"Detailed explanation", purpose_deployment:"Deployment map",
    brand_sub:"isometric diagrams as code", save_policy:"Auto-saved to file", save_static:"Static preview · no file sync", save_pending:"Unsaved changes", save_busy:"Saving…", save_error:"Not saved", save_offline:"Renderer offline", close:"Close", source_editor:"Diagram source", lang_title:"Language · 语言",
    stale:"showing last good render",
    exp_svg:"SVG image", t_exp_svg:"download exactly what the canvas shows (last good render if the source is broken)",
    exp_png:"PNG image · 2×", t_exp_png:"download the current render as PNG (2x)",
    exp_yaml:"Source file", t_exp_yaml:"download the current source file",
    file_conflict:"The file changed elsewhere. Auto-save paused. Download your draft before reloading.", keep_draft:"Download draft",
    overwrite:"Save now", retry_save:"Retry save", file_sync_note:"Changes auto-save to this file. Save now forces an immediate write.", node_pages:"Open node pages ↗", t_original_svg:"Open the server SVG; use SVG download above for the current canvas.", t_overwrite:"write the current source to the bound file now",
    t_zoom_in:"zoom in (⌘+)", t_zoom_out:"zoom out (⌘−)", t_zoom_fit:"fit to window (⌘0)", t_zoom_reset:"reset to 100%",
    t_splitter:"drag to resize the editor",
    render:"Render", t_render:"Cmd/Ctrl+Enter",
    t_viewtoggle:"switch between 2.5D isometric and flat top-down plan view (preview only — does not change the source)",
    auto:"Auto render", snap:"Snap", t_snap:"snap dragged nodes to the grid",
    t_copypath:"copy full path", revert:"revert", restore_draft:"restore draft",
    help_title:"Keyboard shortcuts",
    hk_rerender:"Re-render", hk_fit:"Fit to window", hk_zoom:"Zoom in / out", hk_indent:"Indent",
    hk_panel:"Show / hide editor", hk_help:"This panel",
    hk_pin:"Pin a node", hk_pin_v:"click it on the canvas",
    hk_jump:"Jump to an error", hk_jump_v:"click it in the issues panel", hk_delete:"Delete selected",
    services:"Cloud services", ctx_add:"＋ Add node", ctx_edit:"✎ Edit details", ctx_dup:"⧉ Duplicate", ctx_del:"✕ Delete",
    detail_title:"Edit details", detail_cancel:"Cancel", detail_apply:"Update",
    foot_hover:"Click a node or connection to edit · drag canvas to pan · Shift+drag to select",
    foot_zoom:"Scroll to zoom · drag canvas to pan · Shift+drag to select · double-click empty canvas to reset",
    foot_render:"render", foot_shortcuts:"Shortcuts",
    foot_origsvg:"Original SVG", foot_browse:"Browse nodes", foot_about:"Studio guide",
    // dynamic
    rendered:"Rendered", t_insync:"canvas is in sync with the code as of this time",
    static_file:"Static file", t_static:'run "isotopo serve <input>" for live re-render',
    offline:"Offline", t_offline:'renderer unreachable — is "isotopo serve" still running?',
    t_offline_write:'cannot write file — is "isotopo serve" still running?',
    rendering:"Rendering…", render_failed:"Render failed", t_render_failed:"the source has errors — see the issues panel",
    view_label:"View", view_iso:"2.5D Isometric", view_plan:"Top view",
    saving:"Saving…", not_saved:"Not saved", saved:"Saved", wrote:"wrote", save_failed:"Save failed",
    t_autosaved:"auto-saved to the source file", updated_from_file:"Updated from file",
    no_fields:"No editable fields.", edit_node:"Edit node — ", edit_canvas:"Edit canvas & background", edit_edge:"Edit edge — ",
    copy_from:"Copy style from", copy_pick:"Pick a node…", dd_none:"(none)", code:"Code",
    t_jump:"click to jump to this line", panel_hide:"Hide inspector", panel_show:"Show inspector",
    eff_auto:"auto", eff_inherits:"inherits", eff_default:"default", df_unset:"unset",
    opt_solid:"Solid", opt_dashed:"Dashed", opt_dotted:"Dotted", opt_none:"(none)",
    df_embedded:"Embedded image", df_replace:"Replace…", df_icon_ph:"iso://… or pick a file",
    df_clear:"Clear", df_browse:"Browse…"
  },
  zh:{
    privacy:"隐私", privacy_scope:"当前用户的 CLI、MCP 和 Studio 共用此设置。",
    privacy_share:"分享使用统计", privacy_notice:"使用统计默认开启，不包含图纸和提示词。",
    privacy_manage:"关闭统计", privacy_dismiss:"收起", privacy_done:"完成", privacy_policy:"隐私说明 ↗",
    privacy_excluded:"不发送图纸、提示词、路径或错误原文。",
    privacy_more:"会发送哪些数据？", privacy_fields:"每条事件包含随机安装标识、使用入口、操作、结果、版本、操作系统和 CPU 架构。",
    privacy_destination:"Cloudflare 能看到连接 IP，转发至美国区 PostHog 时使用占位 IP。关闭后会移除本地标识，已发送的记录仍会保留。",
    privacy_on:"已开启，使用随机安装标识关联记录。", privacy_off:"已关闭，不再发送使用统计。",
    privacy_block:"已暂停上报，限制来自", privacy_error:"无法确认设置，请运行 isotopo telemetry status。", privacy_wait:"正在检查…",
    nodes:"节点", issues:"问题", no_issues:"当前图形未发现问题。", properties:"属性", source:"源码", inspector:"检查器", export:"导出", add_node:"添加节点", canvas_workspace:"画布", undo:"撤销 (⌘Z)", redo:"重做 (⌘⇧Z)",
    canvas_title:"图形设置", selection_empty:"选中节点或连线，即可编辑它的属性。", canvas_settings:"画布与背景",
    guide_move:"浏览画布", guide_move_detail:"拖动空白区域平移，滚轮缩放。", guide_edit:"编辑对象", guide_edit_detail:"选中后调整尺寸或方向，双击打开全部设置。", guide_connect:"连接节点", guide_connect_detail:"悬停节点，将连线手柄拖到另一个节点。",
    readable_project:"按阅读宽度重新构图", deliver_project:"检查并导出版本", delivery_wait:"正在核对已保存的工程…", delivery_stale:"请先保存当前改动，再导出。", delivery_error:"无法导出", try_copy:"从副本试改", save_copy:"另存为新工程…", compare_project:"比较两个版本…", exp_project:"项目文件", recompose:"重新构图", purpose:"用途", purpose_overview:"README 概览", purpose_explanation:"详细说明", purpose_deployment:"部署视图",
    brand_sub:"代码即等距架构图", save_policy:"已自动保存到文件", save_static:"静态预览 · 不同步文件", save_pending:"有未保存的修改", save_busy:"保存中…", save_error:"未保存", save_offline:"渲染器离线", close:"关闭", source_editor:"图形源码", lang_title:"Language · 语言",
    stale:"显示上一次成功的渲染",
    exp_svg:"SVG image", t_exp_svg:"下载画布当前所见(源码出错时为上次成功的渲染)",
    exp_png:"PNG image · 2×", t_exp_png:"以 PNG 下载当前渲染(2 倍)",
    exp_yaml:"源码文件", t_exp_yaml:"下载当前格式的源码",
    file_conflict:"文件已在其他地方修改，自动保存已暂停。请先下载草稿，再刷新页面。", keep_draft:"下载草稿",
    overwrite:"立即保存", retry_save:"重试保存", file_sync_note:"修改会自动保存到此文件；立即保存可手动触发写入。", node_pages:"打开独立节点浏览页 ↗", t_original_svg:"打开服务器提供的 SVG；下载当前画布请用上方 SVG 导出。", t_overwrite:"立即将当前源码写入绑定文件",
    t_zoom_in:"放大 (⌘+)", t_zoom_out:"缩小 (⌘−)", t_zoom_fit:"适应窗口 (⌘0)", t_zoom_reset:"重置为 100%",
    t_splitter:"拖动以调整编辑器宽度",
    render:"渲染", t_render:"Cmd/Ctrl+Enter",
    t_viewtoggle:"在 2.5D 等距视图与俯视平面视图间切换(仅预览,不改源码)",
    auto:"自动渲染", snap:"吸附", t_snap:"拖动节点时吸附到网格",
    t_copypath:"复制完整路径", revert:"还原", restore_draft:"恢复草稿",
    help_title:"键盘快捷键",
    hk_rerender:"重新渲染", hk_fit:"适应窗口", hk_zoom:"放大 / 缩小", hk_indent:"缩进",
    hk_panel:"显示 / 隐藏编辑器", hk_help:"本面板",
    hk_pin:"固定节点", hk_pin_v:"在画布上点击它",
    hk_jump:"跳转到错误", hk_jump_v:"在问题面板中点击它", hk_delete:"删除选中对象",
    services:"云服务", ctx_add:"＋ 添加节点", ctx_edit:"✎ 编辑详情", ctx_dup:"⧉ 复制", ctx_del:"✕ 删除",
    detail_title:"编辑详情", detail_cancel:"取消", detail_apply:"更新",
    foot_hover:"单击节点或连线编辑 · 拖动画布平移 · Shift+拖动框选",
    foot_zoom:"滚轮缩放 · 拖动画布平移 · Shift+拖动框选 · 双击空白画布重置",
    foot_render:"渲染", foot_shortcuts:"全部快捷键",
    foot_origsvg:"原始 SVG", foot_browse:"浏览节点", foot_about:"关于 Studio",
    // dynamic
    rendered:"已渲染", t_insync:"画布与代码同步于此刻",
    static_file:"静态文件", t_static:'运行 "isotopo serve <输入文件>" 以实时重渲染',
    offline:"离线", t_offline:'渲染器不可达 —— "isotopo serve" 还在运行吗?',
    t_offline_write:'无法写入文件 —— "isotopo serve" 还在运行吗?',
    rendering:"渲染中…", render_failed:"渲染失败", t_render_failed:"源码有错误 —— 见问题面板",
    view_label:"视角", view_iso:"2.5D 等距", view_plan:"俯视",
    saving:"保存中…", not_saved:"未保存", saved:"已保存", wrote:"已写入", save_failed:"保存失败",
    t_autosaved:"已自动保存到源文件", updated_from_file:"已从文件更新",
    no_fields:"无可编辑字段。", edit_node:"编辑节点 — ", edit_canvas:"编辑画布与背景", edit_edge:"编辑连线 — ",
    copy_from:"复制样式自", copy_pick:"选择节点…", dd_none:"(无)", code:"代码",
    t_jump:"点击跳转到该行", panel_hide:"隐藏检查器", panel_show:"显示检查器",
    eff_auto:"自动", eff_inherits:"继承", eff_default:"默认", df_unset:"未设置",
    opt_solid:"实线", opt_dashed:"虚线", opt_dotted:"点线", opt_none:"(无)",
    df_embedded:"内嵌图片", df_replace:"替换…", df_icon_ph:"iso://… 或选择文件",
    df_clear:"清除", df_browse:"浏览…"
  }
};
let UILANG=(function(){try{return localStorage.getItem('isotopo-uilang')==='zh'?'zh':'en';}catch(_){return 'en';}})();
function L(k){const d=I18N[UILANG]||I18N.en; return (d&&d[k]!=null)?d[k]:(I18N.en[k]!=null?I18N.en[k]:k);}
function refreshStatusText(){
  if(typeof serverOK==='undefined') return;
  if(!location.protocol.startsWith('http')){ setStatus('',L('static_file'),L('t_static')); return; }
  if(!serverOK){ setStatus('err',L('offline'),L('t_offline')); return; }
  markRendered();
}
function applyI18n(){
  document.querySelectorAll('[data-i18n]').forEach(el=>{el.textContent=L(el.getAttribute('data-i18n'));});
  document.querySelectorAll('[data-i18n-title]').forEach(el=>{el.title=L(el.getAttribute('data-i18n-title'));});
  document.documentElement.lang = UILANG==='zh'?'zh':'en';
  const lb=document.getElementById('langtoggle'); if(lb) lb.textContent = UILANG==='zh'?'中文':'EN';
  // state-dependent labels the static pass can't set on its own:
  if(typeof VIEWMODE!=='undefined')updateViewControls();
  const pt=document.getElementById('paneltoggle'); if(pt&&typeof panelOpen!=='undefined') pt.title = panelOpen?L('panel_hide'):L('panel_show');
  document.documentElement.lang=UILANG;
  srcEl.setAttribute("aria-label",L("source_editor"));
  refreshStatusText();
  updateToggleIcon();
  updateSavePolicy();
  updateSceneCounts();
}
function toggleLang(){
  UILANG = UILANG==='zh'?'en':'zh';
  try{localStorage.setItem('isotopo-uilang',UILANG);}catch(_){ }
  applyI18n();
  showIssues(currentIssues);
  refreshSelectionEditor();
  // the detail modal's field labels are localized server-side at fetch time;
  // if it's open, re-fetch so they switch language too.
  if(typeof detailModal!=='undefined' && detailModal && !detailModal.hidden && detailTarget) openDetail(detailTarget);
}

const zoomer=document.getElementById('zoomer'), viewport=document.getElementById('viewport');

/* ── editor backdrop + SVG↔source hover map ────────────────────── */
let lineMap={}, connMap=[];
function esc(t){return t.replace(/&/g,'&amp;').replace(/</g,'&lt;');}
function buildMap(){
  const lines=srcEl.value.split('\n'); lineMap={}; connMap=[];
  const idRe=/(?:^|[\s{])id:\s*"?([A-Za-z0-9_~-]+)/;
  for(let i=0;i<lines.length;i++){
    const m=lines[i].match(idRe); if(!m) continue;
    let start=i;
    if(!/^\s*-/.test(lines[i])){
      for(let k=i-1;k>=0;k--){
        if(/^\s*-\s/.test(lines[k])){start=k;break;}
        if(lines[k].trim() && lines[k].search(/\S/)===0) break;
      }
    }
    const ind=lines[start].search(/\S/);
    let end=lines.length-1;
    for(let k=start+1;k<lines.length;k++){
      const t=lines[k]; if(!t.trim()) continue;
      const ki=t.search(/\S/);
      if(ki<ind || (ki===ind && /^\s*-\s/.test(t)) || ki===0){end=k-1;break;}
    }
    if(!(m[1] in lineMap)) lineMap[m[1]]=[start,end];
  }
  // connMap[ci] = [startLine,endLine] of the ci-th connector, mirroring the
  // server's findConnectorLine (the FIRST connectors: block, in order), so
  // data-connector ci maps straight to its source lines.
  let c0=-1,cInd=0;
  for(let i=0;i<lines.length;i++){
    const m=lines[i].match(/^(\s*)connectors:\s*(#.*)?$/);
    if(m){c0=i;cInd=m[1].length;break;}
  }
  if(c0>=0){
    const starts=[]; let itemInd=-1, blockEnd=lines.length-1;
    for(let i=c0+1;i<lines.length;i++){
      const t=lines[i]; if(!t.trim()) continue;
      const ind=t.search(/\S/);
      if(ind<=cInd){blockEnd=i-1;break;}
      if(/^\s*-/.test(t)){ if(itemInd<0) itemInd=ind; if(ind===itemInd) starts.push(i); }
    }
    for(let k=0;k<starts.length;k++)
      connMap.push([starts[k], k+1<starts.length?starts[k+1]-1:blockEnd]);
  }
}
/* one-line YAML tokenizer: comments, keys, strings (iso:// URIs get
   their own class), numbers, booleans, list dashes. Escapes as it goes
   so layout stays byte-identical with the textarea overlay. */
function tokLine(l){
  if(!l) return ' ';
  let out='';
  const km=l.match(/^(\s*)(- )?([A-Za-z_][\w.-]*)(:)(?=\s|$)/);
  let rest=l;
  if(km){
    out+=esc(km[1])+(km[2]?'<span class="tk-d">- </span>':'')+
      '<span class="tk-k">'+esc(km[3])+'</span>:';
    rest=l.slice(km[0].length);
  }else{
    const dm=l.match(/^(\s*)(- )/);
    if(dm){out+=esc(dm[1])+'<span class="tk-d">- </span>';rest=l.slice(dm[0].length);}
    else rest=l;
  }
  const re=/("(?:[^"\\]|\\.)*"?)|(#.*$)|(\b(?:true|false|null)\b)|(-?\d+(?:\.\d+)?\b)/g;
  let last=0,m;
  while((m=re.exec(rest))){
    out+=esc(rest.slice(last,m.index));
    if(m[1])      out+='<span class="'+(m[1].indexOf('iso://')>=0?'tk-u':'tk-s')+'">'+esc(m[1])+'</span>';
    else if(m[2]) out+='<span class="tk-c">'+esc(m[2])+'</span>';
    else if(m[3]) out+='<span class="tk-b">'+esc(m[3])+'</span>';
    else          out+='<span class="tk-n">'+esc(m[4])+'</span>';
    last=m.index+m[0].length;
  }
  out+=esc(rest.slice(last));
  return out;
}
let flashLine=-1;
function paint(range){
  const lines=srcEl.value.split('\n');
  hlEl.innerHTML=lines.map((l,i)=>{
    const hit=range&&i>=range[0]&&i<=range[1];
    const cls='ln'+(hit?' hit':'')+(hit&&i===range[0]?' hit-a':'')+(hit&&i===range[1]?' hit-b':'')+(i===flashLine?' flash':'');
    return '<div class="'+cls+'">'+tokLine(l)+'</div>';
  }).join('');
  gutEl.innerHTML=lines.map((_,i)=>'<div>'+(i+1)+'</div>').join('');
  hlEl.scrollTop=srcEl.scrollTop; hlEl.scrollLeft=srcEl.scrollLeft; gutEl.scrollTop=srcEl.scrollTop;
}
srcEl.addEventListener('scroll',()=>{hlEl.scrollTop=srcEl.scrollTop;hlEl.scrollLeft=srcEl.scrollLeft;gutEl.scrollTop=srcEl.scrollTop;});
let pinId=null, pinCi=null;   // pinned node id OR connector index (exclusive)
function rangeFor(id){
  if(!(id in lineMap)) id=id.replace(/~\d+$/,'');
  return lineMap[id]||null;
}
// line range of whatever is currently pinned (node or edge), or null
function pinnedRange(){return pinId?rangeFor(pinId):(pinCi!=null?connMap[pinCi]:null);}
function glowEdge(ci){
  const picker=document.getElementById('trace-path');
  if(picker)picker.value=ci==null?'':String(ci);
  zoomer.querySelectorAll('path[data-connector]').forEach(p=>{
    p.classList.toggle('pinned', ci!=null && +p.getAttribute('data-connector')===ci);
  });
}
function scrollToLine(ln){
  const lh=srcEl.scrollHeight/srcEl.value.split('\n').length;
  srcEl.scrollTop=Math.max(0,ln*lh-60);
  hlEl.scrollTop=srcEl.scrollTop; gutEl.scrollTop=srcEl.scrollTop;
}
function glowOnly(id){
  zoomer.querySelectorAll('g[data-part-id]').forEach(g=>{
    const gid=g.getAttribute('data-part-id');
    g.classList.toggle('hi', gid===id || (id!==null && gid.replace(/~\d+$/,'')===id));
    g.classList.toggle('selected-node',pinId!==null&&(gid===pinId||gid.replace(/~\d+$/,'')===pinId));
  });
}

/* ── multi-select: marquee box selection + shift-click + group move ──────
   `selection` holds BASE part ids (no ~N stack suffix). Selected nodes get
   the .sel class (persistent accent outline). Sources of truth:
     marquee drag on empty canvas   → replace (or extend with shift)
     shift+click on a node          → toggle that node
     Esc / plain click empty canvas → clear
   Only LEAF nodes are marquee-selectable: putting a container AND its child
   in one selection would double-move the child (the container's offset
   already carries it). Containers keep their existing single-drag path. */
let selection=new Set();
function baseId(g){return g.getAttribute('data-part-id').replace(/~\d+$/,'');}
function applySelectionClasses(){
  zoomer.querySelectorAll('g[data-part-id]').forEach(g=>{
    g.classList.toggle('sel', selection.has(baseId(g)));
  });
}
function setSelection(ids){ selection=new Set(ids); applySelectionClasses(); }
function clearSelection(){ if(selection.size){ selection.clear(); applySelectionClasses(); } }
function toggleSelect(id){ selection.has(id)?selection.delete(id):selection.add(id); applySelectionClasses(); }
// After a re-render replaces the SVG, drop ids that no longer exist and
// re-apply the .sel classes to the fresh elements.
function pruneSelection(){
  if(window.interactionModel&&selection.size){
    const live=new Set(window.interactionModel.map(p=>p.id));
    for(const id of [...selection]) if(!live.has(id)) selection.delete(id);
  }
  applySelectionClasses();
}
// Projected body/content polygons come from the same shape and layout resolvers
// as rendering. The union retains concave gaps and all stack instances.
function partScreenRegions(pm){
  const svg=zoomer.querySelector('svg'); if(!svg) return [];
  const m=svg.getScreenCTM(); if(!m) return [];
  const [tx,ty]=sceneOrigin();
  let regions=pm.selectionRegions;
  if(!Array.isArray(regions)){
    // Compatibility with an older server; new models always supply regions.
    const points=[];
    for(const x of [pm.x,pm.x+pm.w]) for(const y of [pm.y,pm.y+pm.d]) for(const z of [pm.z||0,(pm.z||0)+(pm.h||0)]){
      const [u,v]=worldToSvgUser(x,y,z); points.push([u-tx,v-ty]);
    }
    const xs=points.map(p=>p[0]),ys=points.map(p=>p[1]);
    regions=[[[Math.min(...xs),Math.min(...ys)],[Math.max(...xs),Math.min(...ys)],[Math.max(...xs),Math.max(...ys)],[Math.min(...xs),Math.max(...ys)]]];
  }
  const out=regions.map(poly=>poly.map(([x,y])=>[m.a*(x+tx)+m.c*(y+ty)+m.e,m.b*(x+tx)+m.d*(y+ty)+m.f]));
  out.push(...screenLabelRegions(pm.id,svg));
  return out;
}

let screenLabelCache=null;
function screenLabelRegions(id,svg){
  const records=window.screenLabels;
  if(!screenLabelCache||screenLabelCache.svg!==svg||screenLabelCache.records!==records){
    const groups=Array.from(svg.querySelectorAll('g[data-screen-label]'));
    const byID=new Map();
    let valid=Array.isArray(records)&&records.length===groups.length;
    if(valid) for(let i=0;i<records.length;i++){
      const record=records[i],g=groups[i],b=record&&record.bounds;
      if(!record||typeof (record.part_id||'')!=='string'||(g.getAttribute('data-part-id')||'')!==(record.part_id||'')||
         !b||![b.x,b.y,b.width,b.height].every(Number.isFinite)||b.width<=0||b.height<=0){valid=false;break;}
      const owner=(record.part_id||'').replace(/~\d+$/,'');
      if(!owner) continue;
      if(!byID.has(owner)) byID.set(owner,[]);
      byID.get(owner).push({g,record});
    }
    // Old servers and unmatched records keep the full DOM fallback. Never
    // associate a stale record with a different source part by array position.
    if(!valid){
      byID.clear();
      groups.forEach(g=>{const owner=(g.getAttribute('data-part-id')||'').replace(/~\d+$/,'');if(!owner)return;if(!byID.has(owner))byID.set(owner,[]);byID.get(owner).push({g,record:null});});
    }
    screenLabelCache={svg,records,byID};
  }
  const out=[];
  for(const {g,record} of screenLabelCache.byID.get(id)||[]){
    if(!record||record.text_metrics!=='shaped-ink'){
      // An unbound font can paint outside its estimated chip. Retain the real
      // browser envelope until its glyph geometry has a bound resource.
      const b=g.getBoundingClientRect();
      if(b.width&&b.height)out.push([[b.left,b.top],[b.right,b.top],[b.right,b.bottom],[b.left,b.bottom]]);
      continue;
    }
    const m=g.getScreenCTM();if(!m)continue;
    const b=record.bounds;
    // Use the CURRENT group transform: a live drag translates the DOM before
    // the next server result arrives. Committed geometry must follow it.
    out.push([[b.x,b.y],[b.x+b.width,b.y],[b.x+b.width,b.y+b.height],[b.x,b.y+b.height]].map(([x,y])=>[m.a*x+m.c*y+m.e,m.b*x+m.d*y+m.f]));
  }
  return out;
}
function partScreenAABB(pm){
  const pts=partScreenRegions(pm).flat(); if(!pts.length) return null;
  return {minX:Math.min(...pts.map(p=>p[0])),minY:Math.min(...pts.map(p=>p[1])),maxX:Math.max(...pts.map(p=>p[0])),maxY:Math.max(...pts.map(p=>p[1]))};
}
function marqueeHits(r){
  const out=[];
  if(!window.interactionModel||!r) return out;
  for(const pm of window.interactionModel){
    if(!pm.container&&partScreenRegions(pm).some(poly=>polygonTouchesRect(poly,r))) out.push(pm.id);
  }
  return out;
}
// E2E hook: tests read the live selection without poking at internals.
window.studioSelection=()=>[...selection];
/* ── drag-to-connect: draw a new connector by dragging from a node ────────
   Hovering a node shows 4 handle dots at the iso face centres (top, left,
   right) and the nadir vertex. Positions are computed from the actual polygon
   vertices via getScreenCTM() — NOT from the DOM bounding box — so they sit
   exactly on the isometric surface regardless of zoom or scroll.
   Handles live on a dedicated SVG overlay so they don't interfere with the
   existing node SVG structure. ──────────────────────────────────────────── */
let connDrag=null;       // {fromId, startX, startY, line} while dragging
let connTarget=null;     // id of the node the pointer is currently over

// World-space interaction model received from the server alongside each SVG.
// Array of {id, container, x, y, w, d, anchors:[{name,wx,wy}]}.
// Exposed on window so E2E tests (Playwright) can inspect it directly.
window.interactionModel=null;
window.screenLabels=null;
function updateModel(data,preview=false){
 if(DESIGN_MODE&&data&&data.layout_state){
  // An initial or repeated preview of the very same source and state
  // must not supersede an edit that is still waiting for its response.
  if(!preview||!designIsCurrent()||JSON.stringify(data.layout_state)!==acceptedDesignLayout)designRevision++;
  layoutState=data.layout_state;document.getElementById("design-purpose").value=layoutState.purpose||"overview";designValid=true;
  acceptedDesignSource=srcEl.value;acceptedDesignLayout=stateKey();
  setDirty();persistDraft();
 }

 if(data?.svg?.includes('data-empty-scene="1"'))window.interactionModel=[];
 else if(data&&data.model) window.interactionModel=data.model;
 window.screenLabels=data&&Array.isArray(data.screenLabels)?data.screenLabels:null;
 screenLabelCache=null;
 window.connectorRoutes=data&&data.routes||[];
 window.connectorRouteSource=srcEl.value;
 updateSceneCounts();
}

// A compact, read-only overview of the actual submitted scene.
function updateSceneCounts(){
 const el=document.getElementById('scene-counts');if(!el)return;
 const parts=window.interactionModel;
 if(!parts){el.textContent='';return;}
 const count=parts.filter(p=>!p.container).length,edges=(window.connectorRoutes||[]).length;
 el.textContent=UILANG==='zh'?count+' 个节点'+(edges?' · '+edges+' 条连线':''):count+' nodes'+(edges?' · '+edges+' connections':'');
}

const HANDLE_R=5, HANDLE_COL='#357d70', HANDLE_HOV='#235f55';

// Connection handles live INSIDE the rendered SVG, in the SAME coordinate
// system as the nodes. The zoomer's pan/zoom transform therefore moves
// handles and nodes together — a handle can never drift off its node, and no
// per-frame re-projection is needed. handleLayer() is a <g> appended to the
// root <svg>; it's recreated lazily after each re-render replaces the SVG.
function handleLayer(){
  const svg=zoomer.querySelector('svg'); if(!svg) return null;
  let g=svg.querySelector('#conn-handles');
  if(!g){ g=document.createElementNS('http://www.w3.org/2000/svg','g'); g.setAttribute('id','conn-handles'); svg.appendChild(g); }
  return g;
}
let _clearTimer=null;
function clearHandles(immediate){
  const wipe=()=>{ const l=zoomer.querySelector('#conn-handles'); l&&l.querySelectorAll('.conn-handle').forEach(h=>h.remove()); };
  if(immediate){ if(_clearTimer){clearTimeout(_clearTimer);_clearTimer=null;} wipe(); }
  else{ if(_clearTimer) return; _clearTimer=setTimeout(()=>{_clearTimer=null;wipe();},120); }
}
function cancelClear(){ if(_clearTimer){clearTimeout(_clearTimer);_clearTimer=null;} }

// ── world ↔ SVG-user coordinate helpers ──────────────────────────────────
// data-scene-tx/ty (emitted by the renderer on the root <svg>) records where
// world (0,0,0) lands in SVG user space.
function sceneOrigin(){
  const svg=zoomer.querySelector('svg');
  return svg?[parseFloat(svg.dataset.sceneTx||'0'),parseFloat(svg.dataset.sceneTy||'0')]:[0,0];
}
// world → SVG-user, applying the SAME projection the renderer uses
// (projectIso subtracts wz, so a handle rides the correct face height).
function isTopView(){return zoomer.querySelector('svg')?.dataset.projection==='top';}
function worldToSvgUser(wx,wy,wz){
  const [tx,ty]=sceneOrigin();
  if(isTopView()) return [wx+tx,wy+ty];
  return [(wx-wy)*C30+tx,(wx+wy)*S30-(wz||0)+ty];
}
// Preserve world (0,0) and the effective scale across viewBox/margin changes.
// A responsive SVG can change its own scale independently of Studio's zoom.
// Recentring a moved node on the cursor loses the original grab offset.
function captureSceneFrame(){
  const svg=zoomer.querySelector('svg'),m=svg&&svg.getScreenCTM();if(!m) return null;
  const [x,y]=sceneOrigin();return [m.a*x+m.c*y+m.e,m.b*x+m.d*y+m.f,Math.hypot(m.a,m.b)];
}
function restoreSceneFrame(frame){
  let now=captureSceneFrame();if(!frame||!now)return;
  if(frame[2]>0&&now[2]>0){
    scale*=frame[2]/now[2];apply();now=captureSceneFrame();if(!now)return;
  }
  panX+=frame[0]-now[0];panY+=frame[1]-now[1];apply();
}
// client (screen) px → SVG-user via the live CTM (covers viewBox, flex, and
// the zoomer's pan/zoom). Used for drag endpoints + nearest-anchor tests.
function clientToSvgUser(clientX,clientY){
  const svg=zoomer.querySelector('svg'); if(!svg) return [0,0];
  const m=svg.getScreenCTM(); if(!m) return [0,0];
  const p=svg.createSVGPoint(); p.x=clientX; p.y=clientY;
  const u=p.matrixTransform(m.inverse());
  return [u.x,u.y];
}
// SVG-user units per screen pixel — handles multiply by this to keep a
// constant on-screen size regardless of zoom.
function userPxScale(){
  const svg=zoomer.querySelector('svg'); const m=svg&&svg.getScreenCTM();
  return (m&&m.a)?1/m.a:1;
}
// Re-size existing handles after a zoom changes the user→px ratio (pan leaves
// it unchanged, so this is a cheap no-op then).
function rescaleHandles(){
  const s=userPxScale();
  zoomer.querySelectorAll('.seg-handle').forEach(c=>{c.style.setProperty('--handle-unit',String(s));c.setAttribute('r',5*s);c.setAttribute('stroke-width',1.5*s);});
  const l=zoomer.querySelector('#conn-handles'); if(!l) return;
  l.querySelectorAll('.conn-handle').forEach(c=>{ c.setAttribute('r',HANDLE_R*s); c.setAttribute('stroke-width',1.5*s); });
  const rb=l.querySelector('#conn-rubber'); if(rb) rb.setAttribute('stroke-width',1.8*s);
}

// Polygon centroid / nadir in SVG-user coords (fallback for shapes with no
// interaction model, e.g. .d2 files). getCTM maps the polygon's local points
// into SVG-user space (includes the node <g>'s translate, excludes zoomer).
function polyCentroidUser(polygon){
  if(!polygon) return null;
  const pts=polygon.points;
  if(!pts||pts.numberOfItems===0) return null;
  let ux=0, uy=0;
  for(let i=0;i<pts.numberOfItems;i++){ ux+=pts.getItem(i).x; uy+=pts.getItem(i).y; }
  ux/=pts.numberOfItems; uy/=pts.numberOfItems;
  const m=polygon.getCTM(); if(!m) return [ux,uy];
  const p=polygon.ownerSVGElement.createSVGPoint(); p.x=ux; p.y=uy;
  const u=p.matrixTransform(m); return [u.x,u.y];
}

// Return the nadir (lowest point in SVG-user space) across all face polygons.
function nadirUser(g){
  let best=null;
  g.querySelectorAll('polygon[data-face]').forEach(poly=>{
    const pts=poly.points, m=poly.getCTM(), svg=poly.ownerSVGElement;
    for(let i=0;i<pts.numberOfItems;i++){
      const p=svg.createSVGPoint();
      p.x=pts.getItem(i).x; p.y=pts.getItem(i).y;
      const u=m?p.matrixTransform(m):p;
      if(!best||u.y>best[1]) best=[u.x,u.y];
    }
  });
  return best;
}

// One source may have several displayed instances. Ports retain the exact
// instance ID; source editing and movement continue to use baseId separately.
function connectionPorts(partId){
  const pm=window.interactionModel&&window.interactionModel.find(p=>p.id===partId.replace(/~\d+$/,''));
  if(!pm) return null;
  if(Array.isArray(pm.ports)&&pm.ports.length) return pm.ports.filter(p=>p.instanceId===partId);
  if(Array.isArray(pm.ports)&&isTopView()) return [];
  return pm.anchors||[]; // compatibility with older servers
}
function nearestAnchor(partId,clientX,clientY){
  const ports=connectionPorts(partId);if(!ports||!ports.length)return null;
  const [ux,uy]=clientToSvgUser(clientX,clientY);let best=null,bestD=Infinity;
  for(const a of ports){
    const [cx,cy]=worldToSvgUser(a.wx,a.wy,a.wz),d=Math.hypot(ux-cx,uy-cy);
    if(d<bestD){bestD=d;best={name:a.name,cx,cy};}
  }
  return best;
}

// showHandles renders anchor dots for the hovered node, INSIDE the rendered
// SVG so they share the node's coordinate system (pan/zoom move them in
// lockstep). Positions come from the interaction model's world anchors
// projected to SVG-user space; falls back to polygon geometry for shapes not
// in the model (e.g. d2 files). Dots are sized in SVG-user units scaled by
// 1/CTM so they read as a constant on-screen size.
// New models expose fixed ports in either projection. Legacy face anchors
// remain the fallback for older servers and non-body annotation shapes.
function showHandles(g){
  const layer=handleLayer(); if(!layer) return;
  clearHandles(true);
  const partId=g.getAttribute('data-part-id');

  // Build the list of {name, cx, cy} anchor points in SVG-user coords.
  let anchors=[];
  const ports=connectionPorts(partId);
  if(ports!==null){
    for(const a of ports){
      const [cx,cy]=worldToSvgUser(a.wx,a.wy,a.wz);
      anchors.push({name:a.name,cx,cy,approximate:a.approximate});
    }
  }else{
    // Polygon fallback: top/right/bottom(nadir)/left
    const fallback=[
      {name:'top',    pt:polyCentroidUser(g.querySelector('polygon[data-face="top"]'))},
      {name:'right',  pt:polyCentroidUser(g.querySelector('polygon[data-face="right"]'))},
      {name:'bottom', pt:nadirUser(g)},
      {name:'left',   pt:polyCentroidUser(g.querySelector('polygon[data-face="left"]'))},
    ];
    for(const f of fallback){
      if(f.pt) anchors.push({name:f.name,cx:f.pt[0],cy:f.pt[1]});
    }
  }

  const s=userPxScale();
  anchors.forEach(({name,cx,cy,approximate})=>{
    const c=document.createElementNS('http://www.w3.org/2000/svg','circle');
    c.setAttribute('cx',cx); c.setAttribute('cy',cy);
    c.setAttribute('r',HANDLE_R*s);
    c.setAttribute('fill',HANDLE_COL);
    c.setAttribute('stroke','#fff'); c.setAttribute('stroke-width',1.5*s);
    c.setAttribute('class','conn-handle');
    c.style.cssText='pointer-events:all;cursor:crosshair;';
    c.dataset.name=name;c.dataset.instanceId=partId;
    if(approximate)c.setAttribute('stroke-dasharray','2 2');
    c.dataset.cx=cx; c.dataset.cy=cy;
    c.addEventListener('mouseenter',()=>{cancelClear();c.setAttribute('fill',HANDLE_HOV);});
    c.addEventListener('mouseleave',()=>c.setAttribute('fill',HANDLE_COL));
    c.addEventListener('mousedown',ev=>{
      if(ev.button!==0||ev.altKey||spacePan) return;
      ev.preventDefault(); ev.stopPropagation();
      const line=document.createElementNS('http://www.w3.org/2000/svg','polyline');
      line.setAttribute('points',cx+','+cy+' '+cx+','+cy);
      line.setAttribute('stroke',HANDLE_COL); line.setAttribute('stroke-width',1.8*userPxScale());
      line.setAttribute('fill','none'); line.setAttribute('stroke-dasharray','5,3');
      line.setAttribute('id','conn-rubber');
      // The rubber-band follows the cursor, so its endpoint sits right under the
      // pointer. Without this it would intercept the hit-test and swallow the
      // target node's mouseenter — leaving connTarget null and the drop a no-op.
      line.style.pointerEvents='none';
      layer.appendChild(line);
      // Record which anchor the drag started from (SVG-user coords).
      connDrag={fromId:partId, fromAnchor:name, startX:cx, startY:cy, line};
      document.body.style.cursor='crosshair';
    });
    layer.appendChild(c);
  });
}

// highlightNearestHandle highlights the anchor dot nearest the cursor.
// Cursor (clientX, clientY) and dots are compared in SVG-user space.
function highlightNearestHandle(clientX, clientY){
  const layer=zoomer.querySelector('#conn-handles'); if(!layer) return;
  const handles=[...layer.querySelectorAll('.conn-handle')];
  if(!handles.length) return;
  const [ux,uy]=clientToSvgUser(clientX,clientY);
  let bestEl=null, bestD=Infinity;
  for(const h of handles){
    const hx=parseFloat(h.getAttribute('cx')), hy=parseFloat(h.getAttribute('cy'));
    const d=Math.hypot(ux-hx,uy-hy);
    if(d<bestD){bestD=d;bestEl=h;}
  }
  for(const h of handles) h.setAttribute('fill',h===bestEl?HANDLE_HOV:HANDLE_COL);
}

window.addEventListener('mousemove',ev=>{
  if(connDrag){
    const handle=ev.target?.closest?.('.conn-handle'),node=ev.target?.closest?.('g[data-part-id]');
    const id=handle?.dataset.instanceId||node?.getAttribute('data-part-id');
    connTarget=id&&id!==connDrag.fromId?id:null;
    const target=connTarget&&nearestAnchor(connTarget,ev.clientX,ev.clientY);
    const [ux,uy]=target?[target.cx,target.cy]:clientToSvgUser(ev.clientX,ev.clientY);
    connDrag.line.setAttribute('points',connDrag.startX+','+connDrag.startY+' '+ux+','+uy);
    if(target)highlightNearestHandle(ev.clientX,ev.clientY);
    return;
  }
  const layer=zoomer.querySelector('#conn-handles');
  const overHandle=ev.target&&ev.target.classList&&ev.target.classList.contains('conn-handle');
  const overNode=ev.target&&ev.target.closest&&ev.target.closest('g[data-part-id]');
  if(overHandle||overNode){
    cancelClear();
    if(layer&&layer.querySelector('.conn-handle')) highlightNearestHandle(ev.clientX,ev.clientY);
  }else{
    if(layer&&layer.querySelector('.conn-handle')) clearHandles(); // debounced 120ms
    // Sweep stray node highlight: a node keeps .hi when the pointer slips off it
    // onto an in-SVG connection handle (which suppresses the node's mouseleave
    // clear). On open canvas, clear any non-pinned highlight left behind.
    zoomer.querySelectorAll('g[data-part-id].hi').forEach(g=>{ if(pinId!==g.getAttribute('data-part-id')) g.classList.remove('hi','selected-node','sel','dragging','drop-target'); });
  }
},true);

window.addEventListener('mouseup',async ev=>{
  if(!connDrag) return;
  const drag=connDrag; connDrag=null;
  drag.line.remove(); clearHandles(true);
  document.body.style.cursor='';
  const toId=connTarget;
  connTarget=null;
  if(!toId||toId===drag.fromId||!serverOK) return;
  const target=nearestAnchor(toId,ev.clientX,ev.clientY);
  await commitConnection(drag.fromId,drag.fromAnchor||'',toId,target?target.name:'');
},true);

async function commitConnection(fromId,fromAnchor,toId,toAnchor){
  if(selectionSession&&!await selectionSession.flush())return false;
  if(!serverOK)return false;
  try{
    const source=srcEl.value,revision=designRevision,projection=VIEWMODE;
    let url='/api/op?op=add-edge&from='+encodeURIComponent(fromId)+'&to='+encodeURIComponent(toId)+'&format='+encodeURIComponent(LANG);
    if(DESIGN_MODE) url+='&arrow=triangle';
    if(fromAnchor) url+='&fanchor='+encodeURIComponent(fromAnchor);
    if(toAnchor)   url+='&tanchor='+encodeURIComponent(toAnchor);
    const r=await studioFetch(url+projQS(),{method:'POST',body:srcEl.value});
    if(!r.ok) return false;
    const data=await r.json();
    if(!data.svg||typeof data.yaml!=='string'||source!==srcEl.value||revision!==designRevision||projection!==VIEWMODE)return false;
    const frame=captureSceneFrame();pushUndo();
    if(typeof data.yaml==='string'){ srcEl.value=data.yaml; setDirty();
      persistDraft(); }
    if(data.svg){ updateModel(data); zoomer.innerHTML=data.svg; buildMap(); paint(pinnedRange()); wireHover(); wireDrag(); adaptStage(); markRendered(); }
    restoreSceneFrame(frame);
    showIssues(data.issues||[]);return true;
  }catch(_){return false;}
}

function wireHover(){
  zoomer.querySelectorAll('g[data-part-id]').forEach(g=>{
    const id=g.getAttribute('data-part-id');
    g.style.cursor='move';
    g.addEventListener('mouseenter',()=>{
      g.classList.add('hi');
      if(connDrag){ connTarget=id; showHandles(g); return; }
      showHandles(g);
      const r=rangeFor(id); if(!r) return;
      paint(r); scrollToLine(r[0]);
    });
    g.addEventListener('mouseleave',(ev)=>{
      if(connDrag){
        if(ev.relatedTarget?.classList?.contains('conn-handle')&&ev.relatedTarget.dataset.instanceId===id)return;
        if(connTarget===id)connTarget=null;return;
      }
      // Don't clear handles if the cursor moved onto one of them — they live
      // in an overlay on top of the node and the browser fires mouseleave on
      // the <g> when the pointer enters an overlaid element.
      if(ev.relatedTarget && ev.relatedTarget.classList && ev.relatedTarget.classList.contains('conn-handle')) return;
      clearHandles();
      if(pinId!==id) g.classList.remove('hi','selected-node','sel','dragging','drop-target');
      paint(pinnedRange());
    });
    g.addEventListener('click',e=>{
      e.stopPropagation();
      // shift+click = add/remove this node in the multi-selection (leaves
      // only — a container in a group selection would double-move its
      // children). It never pins, so the two idioms don't fight.
      if(e.shiftKey){
        const bid=id.replace(/~\d+$/,'');
        if(!isContainerId(bid)) toggleSelect(bid);
        return;
      }
      if(marqueeJustEnded){marqueeJustEnded=false;return;}
      pinId = id; pinCi=null;   // pinning a node clears any edge pin
      glowOnly(pinId); glowEdge(null); refreshSelectionEditor();
      const pr=pinnedRange();
      paint(pr);
      if(pr) scrollToLine(pr[0]);
    });
  });
  // Edges: hover highlights + scrolls to the connector's source lines;
  // click PINS it (persistent highlight) just like a node. The line itself
  // glows via CSS (.pinned / :hover).
  zoomer.querySelectorAll('path[data-connector]').forEach(p=>{
    const ci=+p.getAttribute('data-connector');
    p.addEventListener('mouseenter',()=>{
      const r=connMap[ci]; if(!r) return;
      paint(r); scrollToLine(r[0]);
    });
    p.addEventListener('mouseleave',()=>{
      paint(pinnedRange());
    });
    p.addEventListener('click',e=>{
      e.stopPropagation();
      if(marqueeJustEnded){marqueeJustEnded=false;return;}
      pinCi = ci; pinId=null;   // pinning an edge clears any node pin
      glowOnly(null); glowEdge(pinCi); refreshSelectionEditor();
      const pr=pinnedRange();
      paint(pr);
      if(pr) scrollToLine(pr[0]);
    });
  });
  if(pinId) glowOnly(pinId);
  if(pinCi!=null) glowEdge(pinCi);
  populateTracePaths();
}

// Reuse the canvas pin action. Resolve the displayed connectors each time
// Studio replaces the SVG, including after a projection change.
function populateTracePaths(){
  const picker=document.getElementById('trace-path');
  if(!picker)return;
  const paths=Array.from(zoomer.querySelectorAll('path[data-connector]'));
  const hint=UILANG==='zh'?'沿连线阅读':'Follow a connection';
  picker.setAttribute('aria-label',hint);
  picker.replaceChildren(new Option(hint,''));
  const names=new Map((window.interactionModel||[]).map(part=>[part.id,part.label||part.id]));
  // The interaction model may contain geometry only. Read the visible
  // SVG captions (including split lines) before falling back to IDs.
  for(const part of zoomer.querySelectorAll('g[data-part-id]')){
    const id=baseId(part);
    const lines=Array.from(part.querySelectorAll('text'),text=>text.textContent.trim()).filter(Boolean);
    if(lines.length)names.set(id,lines.join(' ').replace(/([\u3400-\u9fff]) (?=[\u3400-\u9fff])/g,'$1'));
  }
  const targets=new Map();
  for(const path of paths){
    const {connector,from,to}=path.dataset;
    if(!from||!to||targets.has(connector))continue;
    const caption=zoomer.querySelector('[data-connector-label="'+CSS.escape(connector)+'"] text')?.textContent?.trim();
    const description='#'+(+connector+1)+'  '+(names.get(from)||from)+' → '+(names.get(to)||to)+(caption?' · '+caption:'');
    picker.add(new Option(description,connector));
    targets.set(connector,path);
  }
  picker.hidden=!targets.size;
  picker.value=targets.has(String(pinCi))?String(pinCi):'';
  picker.onchange=()=>{
    if(srcEl.value!==window.connectorRouteSource){picker.value='';return}
    const path=targets.get(picker.value);
    if(!path){pinCi=null;glowEdge(null);paint(pinnedRange());refreshSelectionEditor();fitView();return}
    path.dispatchEvent(new MouseEvent('click',{bubbles:true}));
    const view=viewport.getBoundingClientRect();
    // Keep room for each endpoint. Switching to a short path can zoom in,
    // but should not leave the next long connection outside the viewport.
    const bounds=path.getBoundingClientRect();
    const fit=Math.min((view.width-36)/(bounds.width/scale+132),(view.height-32)/(bounds.height/scale+108));
    scale=Math.min(1.35,Math.max(.2,fit));
    apply();
    const box=path.getBoundingClientRect();
    panX+=view.left+view.width/2-box.left-box.width/2;
    panY+=view.top+view.height/2-box.top-box.height/2;
    apply();
  };
}

/* ── drag-to-edit: move a node (offset) or shift an edge (bend) ──── */
const C30=0.8660254037844387, S30=0.5;
let nodeDrag=null, edgeDrag=null;
function screenToWorldDelta(dsx,dsy){
  if(isTopView()) return [dsx,dsy];
  // invert the iso ground-plane projection (sx=(wx-wy)c30, sy=(wx+wy)s30)
  return [dsx/(2*C30)+dsy/(2*S30), -dsx/(2*C30)+dsy/(2*S30)];
}
// Route provenance comes from the same render as the SVG. Editing a stale
// diagram or an ambiguous projected overlap must never guess a world segment.
function connectorRouteForPath(p){
  if(window.connectorRouteSource!==srcEl.value)return null;
  if(isTopView()){
    // Plan strokes are emitted as absolute M/L pairs. Never reuse the
    // isometric segment index when editing a plan-only bend.
    const path=p.getAttribute('d')||'';
    if(!/^M[0-9. L-]+$/.test(path))return null;
    const points=path.split(/[ML]/).slice(1).map(pair=>pair.trim().split(/ +/).map(Number));
    const spans=points.slice(1).map((_,segment)=>({segment,route_segment:segment,t0:0,t1:1}));
    return {world3d:points.map(([x,y])=>[x,y,0]),drawing:{kind:'polyline',points,editable:spans,body_coverage:{spans}}};
  }
  return (window.connectorRoutes||[]).find(r=>r.index===+p.getAttribute('data-connector'))||null;
}
// Include visible legs without edit provenance: they still compete visually
// with nearby editable legs. Hidden or endpoint-clipped geometry does not.
function visibleRouteSegments(p){
  const r=connectorRouteForPath(p),d=r&&r.drawing;
  if(!d||d.kind!=='polyline')return [];
  const depth=d.spatial&&d.spatial.mode==='depth';
  const coverage=depth?d.spatial.spans:d.body_coverage?.spans;
  const spans=[];
  for(const cover of coverage||[]){
    if((depth?cover.occluders||[]:cover.opaque_parts||[]).length)continue;
    const a=d.points[cover.segment],b=d.points[cover.segment+1];
    const lo=cover.t0,hi=cover.t1;if(!a||!b||hi<=lo)continue;
    spans.push({segment:cover.segment,t0:lo,t1:hi,sx:a[0]+(b[0]-a[0])*lo,sy:a[1]+(b[1]-a[1])*lo,
      ex:a[0]+(b[0]-a[0])*hi,ey:a[1]+(b[1]-a[1])*hi});
  }
  return spans;
}
function editableRouteSegments(p){
  const r=connectorRouteForPath(p);
  if(!r||!r.drawing||!r.world3d)return [];
  const spans=[],drawing=r.drawing,bySegment=new Map();
  for(const span of visibleRouteSegments(p)){
    if(!bySegment.has(span.segment))bySegment.set(span.segment,[]);
    bySegment.get(span.segment).push(span);
  }
  for(const s of drawing.editable||[]){
    const a=drawing.points[s.segment],b=drawing.points[s.segment+1];
    const w=r.world3d[s.route_segment],v=r.world3d[s.route_segment+1];
    if(!a||!b||!w||!v)continue;
    const axis=[0,1,2].find(k=>Math.abs(w[k]-v[k])>1e-5);
    if(axis===undefined)continue;
    for(const cover of bySegment.get(s.segment)||[]){
      const lo=Math.max(s.t0,cover.t0),hi=Math.min(s.t1,cover.t1);
      if(hi<=lo)continue;
      spans.push({segment:s.segment,j:s.route_segment,axis,sx:a[0]+(b[0]-a[0])*lo,sy:a[1]+(b[1]-a[1])*lo,
        ex:a[0]+(b[0]-a[0])*hi,ey:a[1]+(b[1]-a[1])*hi});
    }
  }
  return spans;
}

function distToSeg(px,py,ax,ay,bx,by){
  const vx=bx-ax,vy=by-ay,wx=px-ax,wy=py-ay;
  const length=vx*vx+vy*vy; let t=length>0?(wx*vx+wy*vy)/length:0; t=Math.max(0,Math.min(1,t));
  return Math.hypot(px-(ax+t*vx),py-(ay+t*vy));
}
function segmentHitCandidates(p){
  const m=p.getScreenCTM();if(!m)return null;
  const project=s=>{
    const a=new DOMPoint(s.sx,s.sy).matrixTransform(m),b=new DOMPoint(s.ex,s.ey).matrixTransform(m);
    return {...s,ax:a.x,ay:a.y,bx:b.x,by:b.y};
  };
  return {editable:editableRouteSegments(p).map(project),visible:visibleRouteSegments(p).map(project)};
}
function nearestSegmentCandidate(candidates,cx,cy){
  if(!candidates)return null;
  const distanceTo=s=>distToSeg(cx,cy,s.ax,s.ay,s.bx,s.by);
  let best=null,distance=7;
  for(const s of candidates.editable){
    const d=distanceTo(s);
    if(d<distance){best=s;distance=d;}
  }
  if(!best)return null;
  // A one-CSS-pixel separation is required from another visible leg of this
  // same SVG path. Native hit testing already distinguishes different paths.
  // A crossing or near tie must not choose a world segment by array order.
  for(const s of candidates.visible){
    if(s.segment!==best.segment&&distanceTo(s)<=distance+1)return null;
  }
  return best;
}
function nearestEditableSegment(p,cx,cy){
  return nearestSegmentCandidate(segmentHitCandidates(p),cx,cy);
}

function beginSegmentDrag(p,seg,e){
  if(!serverOK||nodeDrag||edgeDrag) return;
  // A segment handle is itself a selection target. It is removed for the
  // preview, so selection cannot depend on a later click on that DOM node.
  const ci=Number(p.getAttribute('data-connector')),changed=pinCi!==ci||pinId!==null;
  pinCi=ci;pinId=null;glowOnly(null);glowEdge(pinCi);
  if(changed)refreshSelectionEditor();
  removeSegHandles(p,true);p.classList.remove('edge-hover');
  renderVersion++;
  const m=p.ownerSVGElement.getScreenCTM();if(!m)return;
  edgeDrag={segmentEdit:true,el:p,ci:+p.getAttribute('data-connector'),seg,x:e.clientX,y:e.clientY,
    inverse:m.inverse(),source:srcEl.value,projection:VIEWMODE,originalSvg:zoomer.innerHTML,
    frame:captureSceneFrame(),version:0,accepted:-1,desired:null,result:null,running:false,released:false,cancelled:false};
  document.body.style.cursor='grabbing';
}
window.addEventListener('blur',()=>cancelSegmentDrag());
function segmentDragCurrent(d){
  return edgeDrag===d&&!d.cancelled&&srcEl.value===d.source&&VIEWMODE===d.projection;
}
function segmentDragDelta(d,e){
  // Freeze the full initial CTM. SVG replacement/viewBox changes during the
  // preview must not feed back into the world delta of this same gesture.
  const a=new DOMPoint(d.x,d.y).matrixTransform(d.inverse),b=new DOMPoint(e.clientX,e.clientY).matrixTransform(d.inverse);
  const w=screenToWorldDelta(b.x-a.x,b.y-a.y);
  if(d.seg.axis===0)w[0]=0;else if(d.seg.axis===1)w[1]=0;
  return w.map(v=>Math.round(v*1e6)/1e6);
}
function requestSegmentPreview(d,e,release){
  if(!segmentDragCurrent(d)){cancelSegmentDrag();return;}
  const delta=segmentDragDelta(d,e);
  if(release)d.released=true;
  if(Math.abs(delta[0])<=2&&Math.abs(delta[1])<=2){
    if(release){marqueeJustEnded=true;cancelSegmentDrag();return;}
    if(!d.desired)return;
    delta[0]=delta[1]=0;
  }
  if(!d.desired||d.desired[0]!==delta[0]||d.desired[1]!==delta[1]){
    d.desired=delta;d.version++;d.result=null;
  }
  if(d.released)marqueeJustEnded=true;
  pumpSegmentPreview(d);
}
function installSegmentSVG(svg,frame,interactive){
  zoomer.innerHTML=svg;adaptStage();restoreSceneFrame(frame);
  if(interactive){buildMap();paint(pinnedRange());wireHover();wireDrag();}
}
function cancelSegmentDrag(){
  const d=edgeDrag;if(!d||!d.segmentEdit)return;
  d.cancelled=true;edgeDrag=null;
  if(d.controller)d.controller.abort();
  document.body.style.cursor='';
  // The preview never changes source. Restore its original picture even when
  // typing invalidated the gesture; the normal stale/render UI handles typing.
  // A click must keep its original DOM target until the trailing click event.
  // Replacing an unchanged SVG here used to swallow edge selection entirely.
  if(d.previewInstalled)installSegmentSVG(d.originalSvg,d.frame,true);
  else if(pinCi!=null)showSegHandles(d.el);
}
function finishSegmentDrag(d){
  if(!segmentDragCurrent(d)||!d.released||d.accepted!==d.version||!d.result)return;
  const data=d.result;
  if(data.yaml===d.source){cancelSegmentDrag();return;}
  edgeDrag=null;document.body.style.cursor='';
  pushUndo();srcEl.value=data.yaml;setDirty();
  persistDraft();
  updateModel(data);
  // Commit exactly the accepted preview response, without another solve.
  installSegmentSVG(data.svg,d.frame,true);markRendered();showIssues(data.issues||[]);
}
async function pumpSegmentPreview(d){
  if(d.running)return;
  d.running=true;
  try{
    while(segmentDragCurrent(d)&&d.accepted!==d.version){
      const version=d.version,delta=d.desired;
      d.controller=new AbortController();
      const timeout=setTimeout(()=>d.controller.abort(),10000);
      let data;
      try{
        const r=await studioFetch('/api/move?kind=edge&ci='+d.ci+'&segment='+d.seg.j+'&dwx='+delta[0]+'&dwy='+delta[1]+
          '&format='+encodeURIComponent(LANG)+'&projection='+encodeURIComponent(d.projection),
          {method:'POST',body:d.source,signal:d.controller.signal});
        if(!r.ok)throw Error(await r.text());
        data=await r.json();
        if(!data.svg||typeof data.yaml!=='string')throw Error((data.issues||[]).map(i=>i.message).join('; ')||L('render_failed'));
      }catch(error){
        if(segmentDragCurrent(d)&&version===d.version){cancelSegmentDrag();showIssues([{severity:'error',path:'connector',message:String(error)}]);}
        if(!segmentDragCurrent(d))return;
        continue;
      }finally{clearTimeout(timeout);}
      if(!segmentDragCurrent(d))return;
      if(version!==d.version)continue; // coalesce, never display stale answers
      d.result=data;d.accepted=version;
      d.previewInstalled=true;installSegmentSVG(data.svg,d.frame,false);
    }
    finishSegmentDrag(d);
  }finally{d.running=false;}
}

// Live edge-follow: shift a path's FROM end (first coord pair) and/or TO end
// (last pair) by (dx,dy) user units. Used while dragging a node so its docked
// connector endpoints track it — the node translates rigidly by the same
// (dx,dy), so the glued endpoint stays on its face and the line rubber-bands.
function shiftEnds(d,moveFrom,moveTo,dx,dy){
  const re=/-?\d*\.?\d+/g, nums=[]; let m;
  while((m=re.exec(d))) nums.push({v:parseFloat(m[0]),i:m.index,len:m[0].length});
  if(nums.length<4) return d;
  const edits=[];
  if(moveFrom){edits.push([0,dx],[1,dy]);}
  if(moveTo){edits.push([nums.length-2,dx],[nums.length-1,dy]);}
  edits.sort((a,b)=>b[0]-a[0]);   // right-to-left so earlier offsets stay valid
  let s=d;
  for(const ed of edits){const t=nums[ed[0]]; s=s.slice(0,t.i)+(t.v+ed[1]).toFixed(2)+s.slice(t.i+t.len);}
  return s;
}
const SNAP_STEP=40;   // one grid cell (world units)
// ids (optional): a multi-selection group move — the server applies the same
// delta to every id atomically in ONE round-trip (/api/move&ids=…), so the
// batch is a single UNDO step and can never half-apply.
async function commitMove(kind,key,dwx,dwy,dropX,dropY,wp,ids){
  if(selectionSession&&!await selectionSession.flush())return false;
  if(!serverOK) return false;
  const snapEl=document.getElementById('snap');
  const snap=(kind==='node' && snapEl && snapEl.checked) ? SNAP_STEP : 0;
  const multi=!!(ids&&ids.length>1);
  let qp = kind==='node' ? 'kind=node&id='+encodeURIComponent(key) : 'kind=edge&ci='+key;
  if(multi) qp='kind=node&ids='+encodeURIComponent(JSON.stringify(ids));
  if(wp) qp += '&wp='+encodeURIComponent(JSON.stringify(wp));
  try{
    const r=await studioFetch('/api/move?'+qp+'&dwx='+dwx+'&dwy='+dwy+'&snap='+snap+'&format='+encodeURIComponent(LANG)+projQS(),
      {method:'POST',body:srcEl.value});
    if(!r.ok) return false;
    const data=await r.json();
    if(!data.svg||typeof data.yaml!=='string'){showIssues(data.issues||[]);return false;}
    const frame=captureSceneFrame();
    // Record only accepted edits: a rejected request must preserve redo and
    // must not evict the oldest entry from a full undo history.
    pushUndo();
    if(typeof data.yaml==='string'){ srcEl.value=data.yaml; setDirty();
      persistDraft(); }
    if(data.svg){
      updateModel(data);
      zoomer.innerHTML=data.svg;
      buildMap(); paint(pinnedRange());
      wireHover(); wireDrag(); adaptStage(); markRendered();
      restoreSceneFrame(frame);
    }
    showIssues(data.issues||[]);
    return true;
  }catch(_){return false;}
}
/* ── right-click → context menu → "Edit details" detail editor ──────── */
const ctxmenu=document.getElementById('ctxmenu');
const detailModal=document.getElementById('detailModal');
const detailFields=document.getElementById('detailFields');
const detailTitle=document.getElementById('detailTitle');
let ctxTarget=null, detailTarget=null, detailAppearance=null, appearanceRead=0, detailGeneration=0, appearanceBusy=false;
function escAttr(t){return String(t).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/"/g,'&quot;');}
// Containers support recursive copies but remain protected from deletion.
function isContainerId(id){
  const r=lineMap[id]; if(!r) return false;
  const lines=srcEl.value.split('\n');
  for(let i=r[0];i<=r[1]&&i<lines.length;i++){
    if(/^\s*parts:\s*(#.*)?$/.test(lines[i])) return true;
  }
  return false;
}
function showCtx(x,y,kind,key){
  ctxTarget={kind,key};
  const container = kind==='node' && isContainerId(key);
  document.getElementById('ctxadd').hidden = kind!=='canvas';
  document.getElementById('ctxcomponent').hidden=!container||LANG!=='yaml';
  document.getElementById('ctxcomponent').textContent=UILANG==='zh'?'保存组件':'Save component';
  document.getElementById('ctxdup').hidden = kind!=='node' || (container && LANG!=='yaml');
  document.getElementById('ctxdel').hidden = kind==='canvas' || container;
  ctxmenu.style.left=Math.min(x,innerWidth-160)+'px';
  ctxmenu.style.top=Math.min(y,innerHeight-110)+'px';
  ctxmenu.hidden=false;
}
function hideCtx(){ctxmenu.hidden=true;}
document.addEventListener('mousedown',e=>{ if(!ctxmenu.hidden && !ctxmenu.contains(e.target)) hideCtx(); });
document.addEventListener('scroll',hideCtx,true);
document.getElementById('ctxadd').addEventListener('click',()=>{ opCommit('add',{kind:'node',key:''}); });
document.getElementById('ctxedit').addEventListener('click',()=>{ if(ctxTarget) openDetail(ctxTarget); });
document.getElementById('ctxdup').addEventListener('click',()=>{ if(ctxTarget) opCommit(LANG==='yaml'?'clone':'duplicate',ctxTarget); });
document.getElementById('ctxdel').addEventListener('click',()=>{ if(ctxTarget) opCommit('delete',ctxTarget); });
// Preview the exact submitted result. Both the source and layout revision
// must still match at confirmation time, even in a plain YAML project.
function previewGroup(svg,title,lines,accept,links=[],refresh=null){
  const modal=document.createElement('dialog'),image=document.createElement('img'),zh=UILANG==='zh';
  modal.className='group-preview';modal.setAttribute('aria-label',title);
  const header=document.createElement('strong'),info=document.createElement('pre');
  header.textContent=title;image.alt=title;
  let url,version=0;
  function update(svg,lines){
    if(url)URL.revokeObjectURL(url);
    url=URL.createObjectURL(new Blob([svg],{type:'image/svg+xml'}));
    image.src=url;info.textContent=lines.join('\n');
  }
  update(svg,lines);
  const ok=document.createElement('button'),cancel=document.createElement('button');
  ok.textContent=accept;ok.dataset.action='confirm';
  cancel.textContent=zh?'取消':'Cancel';cancel.dataset.action='cancel';
  cancel.autofocus=true;
  ok.onclick=()=>modal.close('ok');cancel.onclick=()=>modal.close();
  modal.append(header,image,info);
  if(links.length&&refresh){
    const choices=document.createElement('fieldset'),legend=document.createElement('legend');
    legend.textContent=zh?'为副本添加外部连接（原连线保留）':'Also connect the copy to these endpoints';
    choices.append(legend);
    for(const link of links){
      const row=document.createElement('label'),box=document.createElement('input');
      box.type='checkbox';box.value=String(link.index);
      row.append(box,'#'+link.index+'   '+link.from+' → '+link.to);
      choices.append(row);
    }
    choices.onchange=async()=>{
      const request=++version;
      ok.disabled=true;image.style.opacity='.4';
      info.textContent=zh?'正在更新预览…':'Updating preview…';
      try{
        const indices=Array.from(choices.querySelectorAll(':checked'),el=>el.value);
        const result=await refresh(indices);
        if(!modal.open||version!==request)return;
        if(!result){modal.close();return;}
        update(result.svg,result.lines);
        image.style.opacity='';ok.disabled=false;
      }catch(e){
        if(modal.open&&version===request)info.textContent=String(e.message||e);
      }
    };
    modal.append(choices);
  }
  modal.append(ok,cancel);document.body.append(modal);
  return new Promise(resolve=>{
    modal.onclose=()=>{URL.revokeObjectURL(url);modal.remove();resolve(modal.returnValue==='ok'&&!ok.disabled);};
    modal.showModal();
  });
}

function cloneDetails(data){
  const zh=UILANG==='zh',c=data.clone;
  const lines=c.roots.map(id=>{
    const next=c.ids[id],part=data.model?.find(p=>p.id===next);
    return id+' → '+next+(part?'   x '+Math.round(part.x)+'   y '+Math.round(part.y):'');
  });
  for(const link of c.reconnected_links||[]){
    const route=c.rerouted_edges?.includes(link.index)?(zh?'（重新布线）':' (rerouted)'):'';
    lines.push('+#'+link.index+'   '+link.from+' → '+link.to+route);
  }
  if(c.copied_annotations?.length)lines.push((zh?'复制标注 · ':'Copied notes · ')+c.copied_annotations.join(', '));
  if(c.outside_annotations?.length)lines.push((zh?'未复制标注 · ':'Notes left in place · ')+c.outside_annotations.join(', '));
  return lines;
}

// Structural op (delete/duplicate): same write-back shape as commitMove.
async function opCommit(op,t){
  if(selectionSession&&!await selectionSession.flush())return;
  hideCtx();
  if(!serverOK) return;
  try{
    const source=srcEl.value, revision=designRevision, projection=VIEWMODE;
    const options=new URLSearchParams();
    if(op==='arrange'||op==='scope'){
      for(const k of ['action','label','color','scale'])if(t[k]!=null)options.set(k,t[k]);
      for(const id of t.ids||[])options.append('part',id);
    }else if(op==='service'){
      options.set('ref',t.ref);
      if(t.drop)for(const [key,value] of Object.entries(t.drop))options.set(key,value);
    }
    else if(op==='clone'&&selection.has(t.key))for(const id of selection)options.append('part',id);
    const current=()=>source===srcEl.value&&revision===designRevision&&projection===VIEWMODE;
    const request=async()=>{
      if(!current())return null;
      const url='/api/op?op='+op+'&'+options+'&'+qpFor(t)+'&format='+encodeURIComponent(LANG)+projQS();
      const r=await studioFetch(url,{method:'POST',body:source});
      if(!r.ok)throw Error(await r.text());
      const result=await r.json();
      if(!result.svg||typeof result.yaml!=='string')throw Error(L('render_failed'));
      return current()?result:null;
    };
    let data=await request();
    if(!data)return;
    if(data.clone){
      const zh=UILANG==='zh',count=Object.keys(data.clone.ids).length,links=data.clone.internal_edges.length;
      const title=zh?'复制 '+count+' 个节点和 '+links+' 条内部连线':'Copy '+count+' parts and '+links+' internal links';
      let pending=0;
      const refresh=async indices=>{
        const generation=++pending;
        options.set('reconnect',indices.join(','));
        const next=await request();
        if(!next||generation!==pending)return;
        data=next;
        return {svg:next.svg,lines:cloneDetails(next)};
      };
      if(!await previewGroup(data.svg,title,cloneDetails(data),zh?'复制':'Duplicate',data.clone.excluded_links,refresh))return;
      if(!current())return;
    }
    const frame=t.drop?captureSceneFrame():null;
    pushUndo();
    if(typeof data.yaml==='string'){ srcEl.value=data.yaml; setDirty();
      persistDraft(); }
    if(data.svg){ updateModel(data); zoomer.innerHTML=data.svg; buildMap(); paint(pinnedRange()); wireHover(); wireDrag(); adaptStage(); if(frame)restoreSceneFrame(frame); markRendered(); }
    showIssues(data.issues||[]);return true;
  }catch(error){if(!error.stale&&op==='service'){document.getElementById('services-status').textContent=error.message;return false;}
   if(!error.stale)showIssues([{severity:'error',path:'$',message:String(error.message||error)}]);}
}
// deletePinned removes the currently pinned node/edge via the same op as the
// right-click Delete. Containers (group/boundary lanes) are protected, matching
// showCtx + the server-side guard. Returns true if a delete was issued. The pin
// is cleared first since the object is about to disappear.
function deletePinned(){
  if(!serverOK) return false;
  let t=null;
  if(pinId){ if(isContainerId(pinId)) return false; t={kind:'node',key:pinId}; }
  else if(pinCi!=null){ t={kind:'edge',key:pinCi}; }
  if(!t) return false;
  pinId=null; pinCi=null;
  opCommit('delete',t);
  return true;
}
// deleteSelection removes every node in `ids` (the multi-selection, containers
// already filtered out) as ONE undo step, atomically: the deletes chain on a
// LOCAL text variable and the editor/canvas are only updated when every id
// succeeded — a mid-batch failure discards the whole batch (and its undo
// entry), so a partial delete can never be persisted or auto-saved.
async function deleteSelection(ids){
  if(selectionSession&&!await selectionSession.flush())return;
  if(!serverOK||!ids.length) return;
  let cur=srcEl.value, data=null;
  try{
    for(const id of ids){
      const r=await studioFetch('/api/op?op=delete&kind=node&id='+encodeURIComponent(id)+'&format='+encodeURIComponent(LANG)+projQS(),{method:'POST',body:cur});
      if(!r.ok){ return; }
      data=await r.json();
      if(typeof data.yaml==='string') cur=data.yaml;
    }
  }catch(_){ return; }
  pushUndo();
  clearSelection(); pinId=null; pinCi=null;
  srcEl.value=cur; setDirty();
  persistDraft();
  if(data&&data.svg){ updateModel(data); zoomer.innerHTML=data.svg; buildMap(); paint(null); wireHover(); wireDrag(); adaptStage(); markRendered(); }
  showIssues((data&&data.issues)||[]);
}
// true when keyboard focus is in a text field (editor, detail inputs) — there
// Backspace/Delete must edit text, never delete the selected object.
function inEditable(){
  const a=document.activeElement; if(!a) return false;
  return a.tagName==='INPUT'||a.tagName==='TEXTAREA'||a.isContentEditable;
}
/* ── undo / redo of STRUCTURAL edits (drag, detail, delete, duplicate).
   Each commit snapshots the pre-change YAML; ⌘Z/⌘⇧Z restore it. Plain
   typing in the editor keeps the textarea's own native undo. ────────────── */
let undoStack=[], redoStack=[];
function refreshHistoryControls(){
  document.getElementById('undo').disabled=!undoStack.length||!serverOK;
  document.getElementById('redo').disabled=!redoStack.length||!serverOK;
}
let workspaceAdding=false;
async function addWorkspaceNode(){
  if(selectionSession&&!await selectionSession.flush())return;
  if(workspaceAdding||!serverOK)return;
  const button=document.getElementById('add-node'),before=new Set((window.interactionModel||[]).map(p=>p.id));
  workspaceAdding=true;button.disabled=true;
  try{
    await opCommit('add',{kind:'node',key:''});
    const added=(window.interactionModel||[]).find(p=>!before.has(p.id));
    if(added){
      clearSelection();pinId=added.id;pinCi=null;
      showWorkspacePane('properties');paint(pinnedRange());glowOnly(pinId);refreshSelectionEditor();fitView();
    }
  }finally{workspaceAdding=false;button.disabled=!serverOK;}
}
function pushUndo(){ undoStack.push(snapshot()); if(undoStack.length>100) undoStack.shift(); redoStack=[]; if(typeof refreshHistoryControls==='function')refreshHistoryControls(); }
function applyHistory(v){
  cancelSegmentDrag();
  restoreSnapshot(v); setDirty();
  persistDraft();
  buildMap(); paint(pinnedRange()); if(serverOK) rerender();
}
function undo(){
  selectionSession?.cancel(); cancelSegmentDrag();if(!undoStack.length) return; redoStack.push(snapshot()); applyHistory(undoStack.pop()); if(typeof refreshHistoryControls==='function')refreshHistoryControls(); }
function redo(){
  selectionSession?.cancel(); cancelSegmentDrag();if(!redoStack.length) return; undoStack.push(snapshot()); applyHistory(redoStack.pop()); if(typeof refreshHistoryControls==='function')refreshHistoryControls(); }
function qpFor(t){
  if(t.kind==='node') return 'kind=node&id='+encodeURIComponent(t.key);
  if(t.kind==='edge') return 'kind=edge&ci='+t.key;
  return 'kind=canvas';
}
/* ── detail form rendering: grouped sections, illustrated choice tiles,
   compact inline rows, and the raw YAML key shown alongside each label so
   the friendly form stays anchored to the source. ─────────────────────── */
function renderFields(fields){
  // Master-detail layout: groups become TABS in a left rail; the selected
  // tab's fields show in the right pane. ALL panes are rendered up front
  // (inactive ones merely hidden), so switching tabs never discards unsaved
  // edits in the others — applyDetail still reads every [data-key] in the DOM.
  fields.forEach((f,i)=>f._id='df_'+i);
  const order=[], by={};
  fields.forEach(f=>{
    const g=f.group||'General';
    if(!(g in by)){ by[g]={name:g, items:[]}; order.push(g); }
    by[g].items.push(f);
  });
  const tabs=order.map((g,i)=>
    '<button type="button" class="df-tab'+(i===0?' on':'')+'" data-tab="t'+i+'">'+esc(g)+'</button>'
  ).join('');
  const panes=order.map((g,i)=>
    '<div class="df-pane" data-pane="t'+i+'"'+(i===0?'':' hidden')+'>'+groupBody(by[g].items)+'</div>'
  ).join('');
  return '<div class="df-tabs"><div class="df-rail">'+tabs+'</div><div class="df-panes">'+panes+'</div></div>';
}
function groupBody(items){
  // Second-level cards: consecutive fields sharing `sub` become one titled,
  // collapsible card. Fields with no sub sit at the top of the tab, no chrome.
  const blocks=[]; let cur=null;
  items.forEach(f=>{
    const sub=f.sub||'';
    if(!cur || cur.sub!==sub){ cur={sub, collapsed:!!f.collapsed, items:[]}; blocks.push(cur); }
    cur.items.push(f);
  });
  return blocks.map(b=>{
    const body=cardInner(b.items);
    if(!b.sub) return body;
    return '<details class="df-card"'+(b.collapsed?'':' open')+'>'+
      '<summary class="df-cardhead">'+esc(b.sub)+'</summary>'+
      '<div class="df-cardbody">'+body+'</div></details>';
  }).join('');
}
function cardInner(items){
  let html='', inlineBuf=[];
  const flush=()=>{ if(inlineBuf.length){ html+='<div class="df-inline">'+inlineBuf.join('')+'</div>'; inlineBuf=[]; } };
  items.forEach(f=>{
    if(f.inline){ inlineBuf.push(cellHTML(f,f._id)); }
    else { flush(); html+=rowHTML(f,f._id); }
  });
  flush();
  return html;
}
function showWhenAttr(f){ return f.showWhen?' data-showwhen="'+escAttr(f.showWhen)+'"':''; }
function rowHTML(f,id){
  return '<div class="df-row"'+showWhenAttr(f)+'>'+
    '<div class="df-labelline"><label class="df-k" for="'+id+'">'+esc(f.label)+'</label><code class="df-path">'+esc(f.key)+'</code></div>'+
    (f.desc?'<div class="df-desc">'+esc(f.desc)+'</div>':'')+
    fieldInput(f,id)+'</div>';
}
function cellHTML(f,id){
  return '<div class="df-cell"'+showWhenAttr(f)+'><label class="df-ck" for="'+id+'" title="'+escAttr(f.key)+'">'+esc(f.label)+'</label>'+fieldInput(f,id)+'</div>';
}
function fieldInput(f,id){
  const key=escAttr(f.key), orig=escAttr(f.value);
  if(f.control==='select') return selectHTML(f,id,key,orig);
  if(f.type==='choice') return choiceHTML(f,key,orig);
  if(f.type==='color')  return colorHTML(f,id,key,orig);
  if(f.type==='icon')   return iconHTML(f,id,key,orig);
  if(f.type==='bool')   return boolHTML(f,id,key,orig);
  if(f.control==='slider') return sliderHTML(f,id,key,orig);
  const t=f.type==='number'?'number':'text';
  // Empty field → muted placeholder of what blank means: the resolved value
  // (effWord+eff) when there is one, else the field's default/off state (empty).
  // Editable value stays empty so an untouched field keeps deferring.
  const ph=f.value?'':(f.eff?effWord(f.key)+' '+f.eff:(f.empty||''));
  return '<input type="'+t+'" id="'+id+'" data-key="'+key+'" data-orig="'+orig+'" value="'+escAttr(f.value)+'" placeholder="'+escAttr(ph)+'">';
}
function sliderHTML(f,id,key,orig){
  const min=(f.min!=null?f.min:0), max=(f.max||100), step=(f.step||1);
  const mid=(Number(min)+Number(max))/2;
  const rv=(f.value!==''&&f.value!=null)?escAttr(f.value):mid;
  const ph=f.value?'':(f.eff?effWord(f.key)+' '+f.eff:(f.empty||''));
  return '<span class="df-slider">'+
    '<input type="range" min="'+min+'" max="'+max+'" step="'+step+'" value="'+rv+'" data-slider="'+id+'">'+
    '<input type="number" min="'+min+'" max="'+max+'" step="'+step+'" id="'+id+'" data-key="'+key+'" data-orig="'+orig+'" value="'+escAttr(f.value)+'" placeholder="'+escAttr(ph)+'" class="df-snum">'+
    (f.unit?'<span class="df-unit">'+esc(f.unit)+'</span>':'')+
    '</span>';
}
function nodeIds(){ return window.interactionModel?window.interactionModel.map(p=>p.id):[]; }
// prependCopyFrom adds a "copy style from another node" picker at the top of the
// node detail form. Copies shape/size + fill/border/effects (not text, icon,
// or placement) from the chosen node into the current form.
function prependCopyFrom(selfId){
  const ids=nodeIds().filter(n=>n!==selfId);
  if(!ids.length) return;
  const bar=document.createElement('div');
  bar.className='df-copybar';
  bar.innerHTML='<span class="df-copylbl">'+esc(L('copy_from'))+'</span>'+ddHTML(ids,'','',null,'',L('copy_pick'));
  bar.querySelector('.df-dd').classList.add('df-copyfrom');
  detailFields.insertBefore(bar, detailFields.firstChild);
}
// insertEdgeArrow drops a "→" between the From and To dropdowns so the
// direction (source → target) is unmistakable.
function insertEdgeArrow(){
  const pane=detailFields.querySelector('.df-pane');
  if(!pane) return;
  const inline=pane.querySelector('.df-inline');
  if(!inline||inline.children.length<2) return;
  const arrow=document.createElement('div');
  arrow.className='df-arrow';
  arrow.textContent='→';
  inline.insertBefore(arrow, inline.children[1]);
}
function copyStyleFrom(srcId){
  const generation=detailGeneration,source=srcEl.value,target=detailTarget;
  studioFetch('/api/fields?kind=node&id='+encodeURIComponent(srcId)+'&format='+encodeURIComponent(LANG)+'&uilang='+encodeURIComponent(UILANG),{method:'POST',body:source})
    .then(r=>r.ok?r.json():null).then(data=>{
      if(!data||generation!==detailGeneration||srcEl.value!==source||target!==detailTarget)return;
      (data.fields||[]).forEach(f=>{
        const p=f.key;
        const copyable=(p==='shape'||p==='preset'||p.indexOf('geom.')===0||(p.indexOf('style.')===0&&p.indexOf('style.text.')!==0));
        if(!copyable) return;
        const ctrl=detailFields.querySelector('[data-key="'+p+'"]');
        if(ctrl) setCtrlVal(ctrl,f.value||'');
      });
    }).catch(()=>{});
}
function setCtrlVal(ctrl,val){
  if(ctrl.classList&&ctrl.classList.contains('df-choice')){
    ctrl.setAttribute('data-val',val);
    ctrl.querySelectorAll('.df-tile').forEach(t=>t.classList.toggle('on',t.getAttribute('data-val')===val));
  } else if(ctrl.type==='checkbox'){ ctrl.checked=(val==='true'); }
  else {
    ctrl.value=val;
    // keep a paired colour swatch / range thumb in sync
    const wrap=ctrl.closest('.df-color,.df-slider');
    if(wrap){ const m=wrap.querySelector('input[type=color],input[type=range]'); if(m&&val) m.value=val; }
  }
  ctrl.dispatchEvent(new Event('input',{bubbles:true}));
}
// Custom dropdown — NO native <select> chrome. Renders a trigger + an absolutely
// positioned option list, both fully CSS-styled. Value lives on data-val.
function ddHTML(idsOrOpts, id, key, orig, cur, placeholder){
  let opts='<div class="df-dd-opt'+(!cur?' on':'')+'" data-val="">'+esc(placeholder||'')+'</div>';
  idsOrOpts.forEach(n=>{ opts+='<div class="df-dd-opt'+(n===cur?' on':'')+'" data-val="'+escAttr(n)+'">'+esc(n)+'</div>'; });
  const curLabel=cur||(placeholder||'');
  return '<div class="df-dd"'+(id?' id="'+id+'"':'')+(key?' data-key="'+key+'"':'')+(orig!=null?' data-orig="'+orig+'"':'')+' data-val="'+escAttr(cur||'')+'">'+
    '<button type="button" class="df-dd-cur">'+esc(curLabel)+'<span class="df-dd-caret"></span></button>'+
    '<div class="df-dd-pop">'+opts+'</div></div>';
}
function selectHTML(f,id,key,orig){
  const ids=(f.options&&f.options.length)?f.options:nodeIds();
  const [cur,anchor='']=(f.value||'').split('.');
  const dd=ddHTML(ids, id, key, orig, cur, L('dd_none'));
  if(!['from','to'].includes(key)||LANG!=='yaml')return dd;
  const zh=UILANG==='zh', endpoint=zh?(key==='from'?'起点':'终点'):(key==='from'?'Source':'Target');
  const options=['','port-left','port-back','port-right','port-front'];
  const labels=zh?['自动','左侧','后侧','右侧','前侧']:['Automatic','Left','Back','Right','Front'];
  const fixed=anchor.match(/^(port-(?:left|back|right|front))(?:-([1-9][0-9]?))?$/);
  const side=fixed?fixed[1]:anchor;
  if(side&&!fixed){options.push(side);labels.push(side);}
  const names=options.map((v,i)=>'<option value="'+escAttr(v)+'"'+(side===v?' selected':'')+'>'+esc(labels[i])+'</option>').join('');
  return '<div class="edge-end" data-end="'+key+'">'+dd+
    '<div class="port-controls"><select aria-label="'+endpoint+(zh?'端口':' port')+'">'+names+'</select>'+
    '<label'+(fixed?'':' hidden')+'><input type="number" min="1" max="99" step="1" placeholder="50" value="'+(fixed?.[2]||'')+'" aria-label="'+endpoint+(zh?'沿边百分比':' side percentage')+'">%</label></div></div>';
}
function wireEndpointPorts(){
  for(const group of detailFields.querySelectorAll('.edge-end')){
    const side=group.querySelector('select'), offset=group.querySelector('input'), dd=group.querySelector('.df-dd');
    side.onchange=()=>{offset.parentNode.hidden=!side.value.startsWith('port-');};
    // Preserve even legacy face anchors unless the user explicitly changes
    // the endpoint. A blank percentage is the midpoint on the chosen side.
    dd.endpointValue=()=>{
      const id=dd.dataset.val;
      if(!id||!side.value)return id;
      return id+'.'+side.value+(side.value.startsWith('port-')&&offset.value?'-'+offset.value:'');
    };
  }
}
function choiceHTML(f,key,orig){
  const opts=(f.options||[]).slice(), cur=f.value||'';
  // case-insensitive match; keep an out-of-list / odd-case value as its own tile
  if(cur && !opts.some(o=>o.toLowerCase()===cur.toLowerCase())) opts.unshift(cur);
  const tiles=opts.map(o=>{
    const on=(o.toLowerCase()===cur.toLowerCase())?' on':'';   // '' (solid) matches cur='' too
    return '<button type="button" class="df-tile'+on+'" data-val="'+escAttr(o)+'">'+optGlyph(f.key,o)+'<span>'+esc(optLabel(f.key,o))+'</span></button>';
  }).join('');
  // inherited (no own value) → note the resolved choice so the blank tile isn't misread as "off"
  const hint=(!f.value&&f.eff)?'<div class="df-inherit">'+effWord(f.key)+' '+esc(f.eff)+'</div>':'';
  return '<div class="df-choice" data-key="'+key+'" data-orig="'+orig+'" data-val="'+escAttr(cur)+'">'+tiles+'</div>'+hint;
}
// hint verb for an empty field's resolved value: geometry is solver-computed
// ("auto"), style cascades from shape/preset/theme ("inherits"), and the rest
// (edge routing/stroke) fall back to a fixed render default ("default").
function effWord(key){
  if(key.indexOf('geom.')===0) return L('eff_auto');
  // built-in render defaults (no cascade source) read as "default"
  if(key==='style.text.orient'||key==='style.effects.opacity') return L('eff_default');
  if(key.indexOf('style.')===0) return L('eff_inherits');
  return L('eff_default');
}
function colorHTML(f,id,key,orig){
  // When the field has no own value, the colour is inherited (preset/theme) or
  // a gradient — paint the swatch with the EFFECTIVE colour the server resolved
  // (f.eff) so the picker matches the canvas, and keep the editable value empty
  // so an untouched field keeps inheriting.
  const eff=/^#[0-9a-fA-F]{6}$/.test(f.eff||'')?f.eff:'';
  const hex=/^#[0-9a-fA-F]{6}$/.test(f.value)?f.value:(eff||'#cccccc');
  const ph=f.eff?(effWord(f.key)+' '+f.eff):(f.empty||L('df_unset'));
  return '<span class="df-color"><input type="color" data-sync="'+id+'" value="'+hex+'">'+
    '<input type="text" id="'+id+'" data-key="'+key+'" data-eff="'+escAttr(f.eff||'')+'" data-orig="'+orig+'" value="'+escAttr(f.value)+'" placeholder="'+escAttr(ph)+'"></span>';
}
function iconHTML(f,id,key,orig){
  const FILE=' accept="image/svg+xml,image/png,image/jpeg,image/gif,image/webp,.svg,.png,.jpg,.jpeg,.gif,.webp"';
  if(/^data:/.test(f.value)){
    return '<span class="df-icon"><span class="df-chip">'+esc(L('df_embedded'))+'</span>'+
      '<input type="hidden" id="'+id+'" data-key="'+key+'" data-orig="'+orig+'" value="'+escAttr(f.value)+'">'+
      '<button type="button" class="df-browse" data-pick="'+id+'">'+esc(L('df_replace'))+'</button>'+
      '<button type="button" class="df-clear" data-clear="'+id+'">'+esc(L('df_clear'))+'</button>'+
      '<input type="file" class="df-file" data-pick="'+id+'"'+FILE+' hidden></span>';
  }
  return '<span class="df-icon"><input type="text" id="'+id+'" data-key="'+key+'" data-orig="'+orig+'" value="'+escAttr(f.value)+'" placeholder="'+escAttr(L('df_icon_ph'))+'">'+
    '<button type="button" class="df-browse" data-pick="'+id+'">'+esc(L('df_browse'))+'</button>'+
    '<input type="file" class="df-file" data-pick="'+id+'"'+FILE+' hidden></span>';
}
// optGlyph returns a small inline SVG illustrating an enum value, so the
// choice tiles read at a glance instead of being bare words.
function optLabel(key,val){
  const DASH={'stroke.dash:':'opt_solid','stroke.dash:6 4':'opt_dashed','stroke.dash:1 5':'opt_dotted'};
  if(key.endsWith('.dir')&&val==='') return L('eff_default');
  const dk=DASH[key+':'+val]; if(dk) return L(dk);
  return val || L('opt_none');
}
function optGlyph(key,val){
  const G={
    'stroke.dash:':'<path d="M3 10 17 10"/>',
    'stroke.dash:6 4':'<path d="M3 10 17 10" stroke-dasharray="5 3"/>',
    'stroke.dash:1 5':'<path d="M3 10 17 10" stroke-dasharray="0.5 4"/>',
    'grid:none':'<rect x="3" y="3" width="14" height="14" rx="2"/>',
    'grid:iso':'<path d="M10 3 17 10 10 17 3 10Z"/><path d="M10 7 13 10 10 13 7 10Z"/>',
    'grid:dots':'<circle cx="6" cy="6" r="1.4"/><circle cx="14" cy="6" r="1.4"/><circle cx="10" cy="10" r="1.4"/><circle cx="6" cy="14" r="1.4"/><circle cx="14" cy="14" r="1.4"/>',
    'grid:hatch':'<path d="M3 13 13 3M7 17 17 7"/>',
    'grid:solid':'<rect x="3" y="3" width="14" height="14" rx="2" fill="currentColor" stroke="none"/>',
    'arrow:none':'<path d="M3 10 17 10"/>',
    'arrow:triangle':'<path d="M3 10 12 10"/><path d="M11 6 17 10 11 14Z" fill="currentColor" stroke="none"/>',
    'routing:orthogonal':'<path d="M3 5 10 5 10 15 17 15"/>',
    'routing:straight':'<path d="M3 16 17 4"/>',
    'routing:bezier':'<path d="M3 16 C9 16 11 4 17 4"/>',
    'shape:rectangle':'<path d="M3 8 10 4 17 8 10 12Z"/><path d="M3 8 3 12 10 16 10 12"/><path d="M17 8 17 12 10 16"/>',
    'shape:cylinder':'<ellipse cx="10" cy="6" rx="6" ry="2.4"/><path d="M4 6 4 14 A6 2.4 0 0 0 16 14 L16 6"/>',
    'shape:circle':'<circle cx="10" cy="10" r="6"/>',
    'shape:cloud':'<path d="M6.5 15 A3 3 0 0 1 7 9 A4 4 0 0 1 14.5 10 A2.6 2.6 0 0 1 14 15Z"/>',
    'shape:person':'<circle cx="10" cy="6.5" r="2.6"/><path d="M5 16 A5 5 0 0 1 15 16"/>',
    'shape:prism':'<path d="M10 3 17 8 14.5 16 5.5 16 3 8Z"/>',
    'shape:hexprism':'<path d="M6 4 14 4 17 10 14 16 6 16 3 10Z"/>',
    'shape:triprism':'<path d="M10 3 17 16 3 16Z"/>',
    'shape:octprism':'<path d="M7 3 13 3 17 7 17 13 13 17 7 17 3 13 3 7Z"/>',
    'shape:diamond':'<path d="M10 3 16 10 10 17 4 10Z"/>',
    'shape:group':'<rect x="3" y="3" width="14" height="14" rx="2" stroke-dasharray="3 2"/>',
    'shape:boundary':'<rect x="3" y="3" width="14" height="14" rx="3" stroke-dasharray="3 2.5"/>',
    'shape:text':'<path d="M5 5 15 5M10 5 10 15"/>',
    'shape:array1d':'<rect x="2" y="8" width="4" height="4"/><rect x="8" y="8" width="4" height="4"/><rect x="14" y="8" width="4" height="4"/>',
    'shape:array2d':'<rect x="3" y="3" width="4" height="4"/><rect x="8" y="3" width="4" height="4"/><rect x="13" y="3" width="4" height="4"/><rect x="3" y="8" width="4" height="4"/><rect x="8" y="8" width="4" height="4"/><rect x="13" y="8" width="4" height="4"/><rect x="3" y="13" width="4" height="4"/><rect x="8" y="13" width="4" height="4"/><rect x="13" y="13" width="4" height="4"/>',
    'shape:array3d':'<rect x="6" y="6" width="4" height="4"/><rect x="11" y="6" width="4" height="4"/><rect x="6" y="11" width="4" height="4"/><rect x="11" y="11" width="4" height="4"/><path d="M8 4 17 4 17 13M13 4 13 8"/>',
    'shape:browser-panel':'<rect x="3" y="4" width="14" height="12" rx="1.5"/><path d="M3 8 17 8"/><circle cx="5.6" cy="6" r="0.7" fill="currentColor" stroke="none"/><circle cx="8" cy="6" r="0.7" fill="currentColor" stroke="none"/>',
    'shape:capsule':'<rect x="3" y="6" width="14" height="8" rx="4"/>',
    'shape:cone':'<path d="M10 3 5 14M10 3 15 14"/><ellipse cx="10" cy="14" rx="5" ry="2"/>',
    'shape:custom_path':'<path d="M4 12 C5 5 9 5 10 9 C11 13 15 13 16 7"/>',
    'shape:dome':'<path d="M4 14 A6 6 0 0 1 16 14"/><path d="M3 14 17 14"/>',
    'shape:frustum':'<path d="M6 5 14 5 17 15 3 15Z"/>',
    'shape:pyramid':'<path d="M10 2 4 11 10 14 16 11Z"/><path d="M4 11 10 14 16 11"/>',
    'shape:rack':'<rect x="5" y="3" width="10" height="14" rx="1"/><path d="M5 7 15 7M5 11 15 11M5 14 15 14"/>',
    'shape:screen':'<rect x="3" y="3" width="14" height="10" rx="1"/><path d="M10 13 10 16M7 16 13 16"/>',
    'shape:torus':'<circle cx="10" cy="10" r="6.5"/><circle cx="10" cy="10" r="2.4"/>',
    'shape:wedge':'<path d="M3 15 12 15 12 6Z"/><path d="M12 6 17 8 17 17 12 15"/><path d="M3 15 8 17 17 17"/>'
  };
  // Gradient direction → an actual arrow (matched by VALUE, since the key
  // varies per face: top/left/rightGradient.dir).
  const DIR={
    '':'<path d="M4 10 16 10"/>',
    'down':'<path d="M10 3 10 16M6 12 10 16 14 12"/>',
    'up':'<path d="M10 17 10 4M6 8 10 4 14 8"/>',
    'left':'<path d="M17 10 4 10M8 6 4 10 8 14"/>',
    'right':'<path d="M3 10 16 10M12 6 16 10 12 14"/>',
    'diag':'<path d="M5 5 15 15M15 9 15 15 9 15"/>'
  };
  let inner=G[key+':'+val];
  if(inner===undefined && key.endsWith('.dir')) inner=DIR[val];
  // No meaningful glyph (weight / align / mode / orient / pattern …) → render
  // a label-only tile rather than a row of identical, meaningless circles.
  if(inner===undefined) return '';
  return '<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">'+inner+'</svg>';
}
function wireDetailInputs(){
  // Tab rail → swap the visible pane (panes stay in the DOM, so edits persist).
  const rail=detailFields.querySelector('.df-rail');
  if(rail) rail.querySelectorAll('.df-tab').forEach(tab=>{
    tab.addEventListener('click',()=>{
      rail.querySelectorAll('.df-tab').forEach(x=>x.classList.remove('on'));
      tab.classList.add('on');
      const id=tab.getAttribute('data-tab');
      detailFields.querySelectorAll('.df-pane').forEach(p=>{ p.hidden=(p.getAttribute('data-pane')!==id); });
    });
  });
  detailFields.querySelectorAll('input[type="color"][data-sync]').forEach(cp=>{
    cp.addEventListener('input',()=>{const t=document.getElementById(cp.getAttribute('data-sync')); if(t)t.value=cp.value;});
  });
  detailFields.querySelectorAll('.df-choice').forEach(ch=>{
    ch.querySelectorAll('.df-tile').forEach(t=>{
      t.addEventListener('click',()=>{
        ch.querySelectorAll('.df-tile').forEach(x=>x.classList.remove('on'));
        t.classList.add('on'); ch.setAttribute('data-val',t.getAttribute('data-val'));
      });
    });
  });
  detailFields.querySelectorAll('.df-browse[data-pick]').forEach(btn=>{
    const pid=btn.getAttribute('data-pick');
    const file=detailFields.querySelector('.df-file[data-pick="'+pid+'"]');
    const text=document.getElementById(pid);
    btn.addEventListener('click',()=>file.click());
    file.addEventListener('change',()=>{const f=file.files&&file.files[0]; if(!f)return; const rd=new FileReader(); rd.onload=()=>{text.value=rd.result;}; rd.readAsDataURL(f);});
  });
  detailFields.querySelectorAll('.df-clear[data-clear]').forEach(b=>{
    b.addEventListener('click',()=>{const t=document.getElementById(b.getAttribute('data-clear')); if(t)t.value='';});
  });
  // Sliders: drag the range, the number box follows (and vice-versa).
  detailFields.querySelectorAll('input[type="range"][data-slider]').forEach(rg=>{
    const t=document.getElementById(rg.getAttribute('data-slider')); if(!t) return;
    rg.addEventListener('input',()=>{ t.value=rg.value; });
    t.addEventListener('input',()=>{ if(t.value!=='') rg.value=t.value; });
  });
  // Conditional rows: show one only when its data-showwhen dependency holds
  // ("path" has any value, or "path=val" matches exactly).
  const cssEsc=(s)=>(window.CSS&&CSS.escape)?CSS.escape(s):s.replace(/["\\]/g,'\\$&');
  const applyShowWhen=()=>{
    detailFields.querySelectorAll('[data-showwhen]').forEach(el=>{
      const cond=el.getAttribute('data-showwhen'); const eq=cond.indexOf('=');
      const path=eq>=0?cond.slice(0,eq):cond; const want=eq>=0?cond.slice(eq+1):null;
      const ctrl=detailFields.querySelector('[data-key="'+cssEsc(path)+'"]');
      let v=ctrl?fieldVal(ctrl):'';
      // presence-gated rows also count an INHERITED value (data-eff), so e.g. a
      // face that gets its gradient from a preset still shows the direction row.
      if(!v && ctrl && want==null) v=ctrl.getAttribute('data-eff')||'';
      const show=want==null?(v!==''&&v!=null):(v===want);
      el.style.display=show?'':'none';
    });
  };
  detailFields.addEventListener('input',applyShowWhen);
  detailFields.addEventListener('click',applyShowWhen);
  applyShowWhen();
  // Custom dropdowns (no native <select>).
  detailFields.querySelectorAll('.df-dd').forEach(wireDropdown);
  if(!detailFields._ddClose){
    detailFields._ddClose=true;
    document.addEventListener('click',e=>{ if(!(e.target.closest&&e.target.closest('.df-dd'))) detailFields.querySelectorAll('.df-dd.open').forEach(d=>d.classList.remove('open')); });
  }
  // copy-from dropdown: copy on pick, then reset its label.
  const cf=detailFields.querySelector('.df-dd.df-copyfrom');
  if(cf) cf.addEventListener('input',()=>{ const v=cf.getAttribute('data-val'); if(v){ copyStyleFrom(v); setDDVal(cf,''); } });
  // Edge from/to must differ: grey out the option the other side picked.
  const fromDD=detailFields.querySelector('.df-dd[data-key="from"]');
  const toDD=detailFields.querySelector('.df-dd[data-key="to"]');
  if(fromDD&&toDD){
    const dv=dd=>dd.getAttribute('data-val');
    const syncFromTo=()=>{
      toDD.querySelectorAll('.df-dd-opt').forEach(o=>{const v=o.getAttribute('data-val'); o.classList.toggle('off', v!==''&&v===dv(fromDD));});
      fromDD.querySelectorAll('.df-dd-opt').forEach(o=>{const v=o.getAttribute('data-val'); o.classList.toggle('off', v!==''&&v===dv(toDD));});
    };
    fromDD.addEventListener('input',()=>{ if(dv(toDD)&&dv(toDD)===dv(fromDD)) setDDVal(toDD,''); syncFromTo(); });
    toDD.addEventListener('input',()=>{ if(dv(fromDD)&&dv(fromDD)===dv(toDD)) setDDVal(fromDD,''); syncFromTo(); });
    syncFromTo();
  }
}
// wireDropdown gives a custom .df-dd open/close + option-select behavior.
function wireDropdown(dd){
  const cur=dd.querySelector('.df-dd-cur');
  cur.addEventListener('click',e=>{ e.stopPropagation(); const open=dd.classList.contains('open');
    detailFields.querySelectorAll('.df-dd.open').forEach(d=>d.classList.remove('open')); if(!open) dd.classList.add('open'); });
  dd.querySelectorAll('.df-dd-opt').forEach(o=>{
    o.addEventListener('click',e=>{ e.stopPropagation();
      if(o.classList.contains('off')) return; // disabled (e.g. equals the other endpoint)
      setDDVal(dd, o.getAttribute('data-val'), o.textContent);
      dd.classList.remove('open');
    });
  });
}
// setDDVal sets a custom dropdown's value, label, selected state, and fires input.
function setDDVal(dd, val, label){
  dd.setAttribute('data-val', val);
  if(label==null){ const m=dd.querySelector('.df-dd-opt[data-val="'+(window.CSS&&CSS.escape?CSS.escape(val):val)+'"]'); label=m?m.textContent:''; }
  const cur=dd.querySelector('.df-dd-cur'); if(cur&&cur.firstChild) cur.firstChild.nodeValue=label||'';
  dd.querySelectorAll('.df-dd-opt').forEach(o=>o.classList.toggle('on', o.getAttribute('data-val')===val));
  dd.dispatchEvent(new Event('input',{bubbles:true}));
}
// a choice tile-group exposes its value via data-val; everything else via .value
// a checkbox carries its bool as checked→"true"/unchecked→"" (empty removes the
// key); a choice tile-group via data-val; everything else via .value
function fieldVal(el){
  if(el.type==='checkbox') return el.checked?'true':'';
  if(el.classList&&(el.classList.contains('df-choice')||el.classList.contains('df-dd'))) return el.getAttribute('data-val');
  return el.value;
}
// boolHTML renders an on/off checkbox. data-orig holds the original value so
// applyDetail only sends it when toggled; checked → value "true", unchecked →
// "" (empty removes the key, reverting to the default).
function boolHTML(f,id,key,orig){
  const on=/^(true|yes|on)$/i.test(f.value||'')?' checked':'';
  return '<input class="df-bool" type="checkbox" id="'+id+'" data-key="'+key+'" data-orig="'+orig+'"'+on+'>';
}
async function openDetail(t){
  if(selectionSession&&!await selectionSession.flush())return;
  hideCtx();
  if(!serverOK) return;
  const qp = qpFor(t), generation=++detailGeneration;
  try{
    const r=await studioFetch('/api/fields?'+qp+'&format='+encodeURIComponent(LANG)+'&uilang='+encodeURIComponent(UILANG),{method:'POST',body:srcEl.value});
    if(!r.ok) return;
    const data=await r.json();
    if(generation!==detailGeneration)return;
    detailFields.inert=false; detailTarget=t; detailAppearance=null; appearanceRead++; appearanceBusy=false; document.getElementById('detailApply').disabled=false;
    const fields=data.fields||[];
    if(t.kind==='node'){
      detailTitle.textContent=L('edit_node')+t.key;
    }else if(t.kind==='canvas'){
      detailTitle.textContent=L('edit_canvas');
    }else{
      const fv=k=>{const f=fields.find(x=>x.key===k);return f?f.value:'';};
      detailTitle.textContent=L('edit_edge')+(fv('from')||'?')+' → '+(fv('to')||'?');
    }
    if(LANG==='d2'&&data.appearance_editable){
      detailFields.innerHTML='<div class="df-tabs df-single-pane"><div class="df-rail"></div><div class="df-panes"></div></div>';
      insertAppearancePane(data.appearance,generation);
      const pane=detailFields.querySelector('.appearance-pane'),tab=detailFields.querySelector('[data-tab="appearance"]');
      pane.hidden=false;tab.classList.add('active');
      wireDetailInputs();
    }else if(!fields.length){
      detailFields.innerHTML='<div class="df-desc" style="padding:8px 0">'+L('no_fields')+'</div>';
    }else{
      detailFields.innerHTML=renderFields(fields);
      if(t.kind==='node') prependCopyFrom(t.key);
      if(t.kind==='edge'){insertEdgeArrow();wireEndpointPorts();}
      if(t.kind==='node'&&LANG!=='d2'&&!['group','boundary','composite','iso_text','title'].includes(fields.find(f=>f.key==='shape')?.value)) insertAppearancePane(data.appearance,generation);
      wireDetailInputs();
    }
    showDialog(detailModal);
  }catch(_){}
}
// Appearance is a portable node resource. Presets and imported files are staged
// in this dialog and committed with all other fields as one undoable edit.
function insertAppearancePane(current,generation){
 const rail=detailFields.querySelector('.df-rail'),panes=detailFields.querySelector('.df-panes');
 if(!rail||!panes)return;
 const zh=UILANG==='zh',label=zh?'节点造型':'Node appearance';
 rail.insertAdjacentHTML('beforeend','<button type="button" class="df-tab" data-tab="appearance">'+label+'</button>');
 const pane=document.createElement('div');pane.className='df-pane appearance-pane';pane.dataset.pane='appearance';pane.hidden=true;
 pane.innerHTML='<h3>'+label+'</h3><p class="df-desc">'+(zh?'为当前节点描述造型，或选择现成模型。资源随图保存。':'Describe a shape for this node, or use a ready-made model. Resources travel with your diagram.')+'</p><p class="appearance-current"></p><div class="appearance-grid" aria-label="'+label+'"></div><div class="appearance-actions"><label class="appearance-import">'+(zh?'导入 GLB 模型':'Import GLB model')+'<input type="file" accept=".glb,model/gltf-binary" aria-label="'+(zh?'导入 GLB 模型':'Import GLB model')+'"></label><button type="button" class="appearance-reset">'+(zh?'恢复基础形状':'Use basic shape')+'</button></div><p class="appearance-status" role="status" aria-live="polite"></p><details class="appearance-agent"><summary>'+(zh?'描述自定义造型':'Describe a custom shape')+'</summary><p class="df-desc">'+(zh?'将要求复制给已连接 iso-topology 的 Agent，由它创建并应用造型。':'Copy your request to an Agent connected to iso-topology to create and apply the shape.')+'</p><textarea rows="3" aria-label="'+(zh?'造型描述':'Appearance description')+'" placeholder="'+(zh?'例如：低矮的金属机箱，深蓝侧板，三个网络接口。':'A low metal enclosure, navy side panels, three network ports.')+'"></textarea><button type="button" class="appearance-copy">'+(zh?'复制给 Agent':'Copy request for Agent')+'</button></details>';
 // A custom design request is the primary path; the offline library remains
 // an optional starting point. The Agent handles modeling, never the user.
 const agent=pane.querySelector('.appearance-agent');
 agent.open=true;
 pane.insertBefore(agent,pane.querySelector('.appearance-grid'));
 const libraryHeading=document.createElement('h4');libraryHeading.className='appearance-library-heading';libraryHeading.textContent=zh?'现成造型':'Ready-made shapes';
 pane.insertBefore(libraryHeading,pane.querySelector('.appearance-grid'));
 pane.querySelector('textarea').value=current?.brief||'';
 panes.appendChild(pane);
 const status=pane.querySelector('.appearance-status'),grid=pane.querySelector('.appearance-grid');
 pane.querySelector('.appearance-current').textContent=(zh?'当前：':'Current: ')+(current?.name||(current? (zh?'自定义模型':'Custom model'):(zh?'基础形状':'Basic shape')));
 function stage(value,message){appearanceBusy=false;document.getElementById('detailApply').disabled=false;detailAppearance=value;appearanceRead++;status.textContent=message;grid.querySelectorAll('button').forEach(b=>b.setAttribute('aria-pressed',String(b.dataset.preset===value.preset)));}
 pane.querySelector('.appearance-reset').onclick=()=>stage({reset:true},zh?'应用后恢复基础形状。':'The basic shape will be restored when you apply.');
 pane.querySelector('input[type=file]').onchange=async e=>{
  const file=e.target.files[0];if(!file)return;
  const token=++appearanceRead;detailAppearance=null;appearanceBusy=false;document.getElementById('detailApply').disabled=false;
  if(file.size>8*1024*1024){status.textContent=zh?'模型不能超过 8 MiB。':'Models must be 8 MiB or smaller.';return;}
  appearanceBusy=true;document.getElementById('detailApply').disabled=true;
  status.textContent=zh?'正在读取模型…':'Reading model…';
  try{const bytes=new Uint8Array(await file.arrayBuffer());let binary='';for(let i=0;i<bytes.length;i+=8192)binary+=String.fromCharCode(...bytes.subarray(i,i+8192));
   if(token!==appearanceRead||generation!==detailGeneration)return;
   stage({glb:btoa(binary),name:file.name},(zh?'待应用：':'Ready to apply: ')+file.name);
  }catch(_){if(token===appearanceRead){appearanceBusy=false;document.getElementById('detailApply').disabled=false;status.textContent=zh?'无法读取模型。':'Could not read the model.';}}
 };
 pane.querySelector('.appearance-copy').onclick=async()=>{
  const description=pane.querySelector('textarea').value.trim();if(!description){status.textContent=zh?'请先描述需要的造型。':'Describe the shape first.';return;}
  const request='Use iso-topology to create and apply a node appearance. Project: '+PATH+'; node: '+detailTarget.key+'. Desired appearance: '+description+'. Use iso_node_appearance action inspect to read this node, its neighbors and any saved recipe first. Create or revise a custom recipe that fits this architecture; preserve the existing material language unless requested otherwise. Save this desired appearance as the brief. Preserve all architecture, connections, labels, authored constraints and existing layout state. Apply only to the selected node and save the portable project. Do not replace it with a fixed preset unless that meets the requested design.';
  try{await navigator.clipboard.writeText(request);status.textContent=zh?'已复制，可粘贴给 Agent。':'Copied. Paste this into your Agent.';}catch(_){status.textContent=zh?'无法访问剪贴板。':'Clipboard is unavailable.';}
 };
 studioRequest('/api/appearances').then(r=>{if(!r.ok)throw Error();return r.json();}).then(rows=>{
  if(generation!==detailGeneration)return;
  rows.forEach(row=>{const b=document.createElement('button');b.type='button';b.dataset.preset=row.id;b.setAttribute('aria-pressed',String(row.asset_id===current?.asset_id));
   const img=document.createElement('img');img.src=row.thumbnail;img.alt='';img.width=140;img.height=94;const text=document.createElement('span');text.textContent=zh?row.name_zh:row.name;b.append(img,text);
   b.onclick=()=>stage({preset:row.id},(zh?'待应用：':'Ready to apply: ')+text.textContent);grid.appendChild(b);
  });
 }).catch(()=>{if(generation===detailGeneration)status.textContent=zh?'造型库加载失败，请重新打开。':'Could not load shapes. Reopen this dialog to retry.';});
}
function closeDetail(){hideDialog(detailModal); detailTarget=null; detailAppearance=null; appearanceRead++; detailGeneration++;}
detailModal.addEventListener('mousedown',e=>{ if(e.target===detailModal) closeDetail(); });
async function applyDetail(){
  if(!detailTarget||!serverOK||appearanceBusy) return;
  const t=detailTarget, generation=detailGeneration, changes={};
  for(const el of detailFields.querySelectorAll('.port-controls label:not([hidden]) input')){
    if(!el.reportValidity())return;
  }
  detailFields.querySelectorAll('[data-key]').forEach(el=>{
    if(el.disabled) return;
    const v=el.endpointValue?el.endpointValue():fieldVal(el);
    if(v!==el.getAttribute('data-orig')) changes[el.getAttribute('data-key')]=v;
  });
  if(!Object.keys(changes).length&&!detailAppearance){ closeDetail(); return; }
  const qp = qpFor(t);
  appearanceBusy=true;detailFields.inert=true;document.getElementById('detailApply').disabled=true;
  try{
    const url=detailAppearance?'/api/appearance?format='+encodeURIComponent(LANG)+projQS():'/api/edit?'+qp+'&f='+encodeURIComponent(JSON.stringify(changes))+'&format='+encodeURIComponent(LANG)+projQS();
    const r=await studioFetch(url,{method:'POST',body:srcEl.value,appearance:detailAppearance?{...detailAppearance,node:t.key,fields:changes}:undefined});
    if(!r.ok){const message=await r.text();showIssues([{severity:'error',path:'$',message}]);const status=detailFields.querySelector('.appearance-status');if(status)status.textContent=message;return;}
    const data=await r.json();
    if(generation!==detailGeneration||!data.svg||typeof data.yaml!=='string')return;
    pushUndo();
    if(typeof data.yaml==='string'){ srcEl.value=data.yaml; setDirty();
      persistDraft(); }
    if(data.svg){ updateModel(data); zoomer.innerHTML=data.svg; buildMap(); paint(pinnedRange()); wireHover(); wireDrag(); adaptStage(); markRendered(); }
    showIssues(data.issues||[]);
    closeDetail();
  }catch(e){if(!e.stale&&generation===detailGeneration)showIssues([{severity:'error',path:'$',message:e.message}]);}
  finally{if(generation===detailGeneration){detailFields.inert=false;appearanceBusy=false;document.getElementById('detailApply').disabled=false;}}
}
// Selection exposes the existing source-preserving edit contract directly.
// A response may only commit against the exact source and selection requested.
let selectionVersion=0,selectionSession=null;
const selectionEditor=document.getElementById('selection-editor');
function selectedTarget(){return pinId?{kind:'node',key:pinId.replace(/~\d+$/,'')}:(pinCi!=null?{kind:'edge',key:String(pinCi)}:null);}
function sameTarget(a,b){return a&&b&&a.kind===b.kind&&a.key===b.key;}
async function refreshSelectionEditor(){
  // Re-selecting the same current object must not destroy a live field/caret.
  if(selectionSession?.current()&&selectionSession.lang===UILANG&&sameTarget(selectionSession.target,selectedTarget())&&selectionSession.form.isConnected)return;
  const version=++selectionVersion,previous=selectionSession;
  // Finish a field edit before replacing its editor on a selection change.
  // External source/undo changes invalidate the session instead of rebasing it.
  if(previous){
    const accepted=await previous.flush();
    if(version!==selectionVersion)return;
    if(!accepted&&previous.current()){
      pinId=previous.target.kind==='node'?previous.target.key:null;pinCi=previous.target.kind==='edge'?Number(previous.target.key):null;
      glowOnly(pinId);glowEdge(pinCi);return;
    }
  }
  if(version!==selectionVersion)return;
  selectionSession=null;
  // Undo or a source edit can remove the currently inspected object.
  if(pinId&&!zoomer.querySelector('g[data-part-id="'+CSS.escape(pinId)+'"]'))pinId=null;
  if(pinCi!=null&&!zoomer.querySelector('path[data-connector="'+CSS.escape(String(pinCi))+'"]'))pinCi=null;
  const t=selectedTarget();
  zoomer.querySelectorAll('.seg-handle').forEach(h=>h.remove());
  if(!selectionEditor)return;
  selectionEditor.replaceChildren();selectionEditor.hidden=!t||!serverOK;
  document.getElementById('selection-empty').hidden=!!t&&serverOK;
  if(t&&serverOK&&!panelOpen)showWorkspacePane('properties');
  if(!t||!serverOK)return;
  const zh=UILANG==='zh',source=srcEl.value;
  const heading=document.createElement('strong');heading.textContent=t.kind==='node'?t.key:(zh?'连接 '+(Number(t.key)+1):'Connection '+(Number(t.key)+1));
  const details=document.createElement('button');details.type='button';details.textContent=zh?'更多设置':'More settings';details.onclick=()=>openDetail(t);
  const header=document.createElement('div');header.className='selection-heading';
  const mark=document.createElement('span');mark.className='object-mark';mark.setAttribute('aria-hidden','true');
  mark.innerHTML=t.kind==='node'?'<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="m12 3 8 4.5v9L12 21l-8-4.5v-9L12 3Z"/><path d="m4 7.5 8 4.5 8-4.5M12 12v9"/></svg>':'<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="5" height="5" rx="1"/><rect x="16" y="16" width="5" height="5" rx="1"/><path d="M5.5 8v7a3 3 0 0 0 3 3H16"/></svg>';
  const identity=document.createElement('div');identity.className='object-identity';
  const kind=document.createElement('span');kind.className='object-kind';kind.textContent=t.kind==='node'?(zh?'节点 ID':'Node ID'):(zh?'连线':'Connection');identity.append(kind,heading);
  header.append(mark,identity,details);selectionEditor.append(header);
  if(DESIGN_MODE&&typeof openMotion==='function'){
    const animate=document.createElement('button');
    animate.type='button';animate.id='motion-selection';
    animate.textContent=t.kind==='edge'?(zh?'沿线传递…':'Animate connection…'):(zh?'节点响应…':'Animate node…');
    animate.onclick=()=>openMotion(t);
    selectionEditor.append(animate);
  }
  if(t.kind==='edge'){
    const path=zoomer.querySelector('path[data-connector="'+CSS.escape(t.key)+'"]');if(path)showSegHandles(path);
  }
  try{
    const response=await studioFetch('/api/fields?'+qpFor(t)+'&format='+encodeURIComponent(LANG)+'&uilang='+encodeURIComponent(UILANG),{method:'POST',body:source});
    if(!response.ok)throw Error(await response.text());
    const data=await response.json();
    if(version!==selectionVersion||srcEl.value!==source||!sameTarget(t,selectedTarget()))return;
    const fields=data.fields||[],nameKey=fields.some(f=>f.key==='content.header'&&f.value)?'content.header':'label';
    const keys=t.kind==='node'?[nameKey,'geom.w','geom.d','geom.h','offset.wx','offset.wy','offset.wz']:['label','stroke.width','from','to'];
    const form=document.createElement('form');form.className='selection-fields';
    const sections=new Map();
    const fieldSection=key=>{
      const name=key.startsWith('geom.')?'dimensions':key.startsWith('offset.')?'position':(key==='from'||key==='to')?'connection':key==='stroke.width'?'stroke':'label';
      if(sections.has(name))return sections.get(name);
      const group=document.createElement('fieldset');group.className='selection-section';group.dataset.section=name;
      const legend=document.createElement('legend');
      const titles={label:zh?'标签':'Label',dimensions:zh?'尺寸':'Dimensions',position:zh?'位置':'Position',connection:zh?'连接关系':'Connection',stroke:zh?'线条':'Stroke'};
      legend.textContent=titles[name];
      const content=document.createElement('div');content.className='section-fields';group.append(legend,content);form.append(group);sections.set(name,content);return content;
    };
    const pm=window.interactionModel?.find(p=>p.id===t.key);
    for(const key of keys){
      const f=fields.find(f=>f.key===key);if(!f)continue;
      const label=document.createElement('label');if(key==='label'||key==='content.header')label.className='selection-name';label.textContent=key===nameKey?(zh?'显示名称':'Display name'):key.startsWith('offset.')?(DESIGN_MODE?(zh?'坐标 ':'Position '):(zh?'偏移 ':'Offset '))+key.slice(-1).toUpperCase():f.label;
      let input;
      if(key==='from'||key==='to'){
        input=document.createElement('select');
        for(const part of window.interactionModel||[]){const option=document.createElement('option');option.value=part.id;option.textContent=part.id;input.append(option);}
      }else{input=document.createElement('input');input.type=f.type==='number'?'number':'text';if(input.type==='number'){input.step='any';if(key.startsWith('geom.')||key==='stroke.width')input.min='0';}}
      input.name=key;input.setAttribute('aria-label',label.textContent);input.value=f.value||'';
      input.dataset.original=input.value;
      const effective=f.eff??(key.startsWith('geom.')?pm?.[key.slice(-1)]:key.startsWith('offset.')?0:'')??'';
      // Round only the hint; authored values and unchanged fields stay exact.
      input.placeholder=effective!==''&&Number.isFinite(Number(effective))?String(Number(Number(effective).toFixed(3))):String(effective);
      label.append(input);fieldSection(key).append(label);
    }
    if(!form.querySelector('input,select')){
      const note=document.createElement('p');note.textContent=zh?'请在源码中编辑此对象。':'Edit this object in Source.';selectionEditor.append(note);return;
    }
    let baseSource=source,baseProjection=VIEWMODE,inFlight=null,debounce=null,locked=false,cancelled=false;
    const controls=()=>[...form.querySelectorAll('input[name],select[name]')];
    const changesNow=()=>Object.fromEntries(controls().filter(i=>i.value!==i.dataset.original).map(i=>[i.name,i.value]));
    const feedback=document.createElement('div');feedback.className='edit-feedback';feedback.setAttribute('role','status');feedback.setAttribute('aria-live','polite');
    const status=document.createElement('span');feedback.append(status);
    const retry=document.createElement('button');retry.type='button';retry.hidden=true;retry.textContent=zh?'重试':'Retry';feedback.append(retry);
    const revert=document.createElement('button');revert.type='button';revert.hidden=true;revert.textContent=zh?'取消修改':'Discard edit';feedback.append(revert);
    const inform=(state,text)=>{feedback.dataset.state=state;status.textContent=text;retry.hidden=revert.hidden=state!=='error';};
    inform('idle',zh?'编辑后自动更新':'Edits update automatically');
    const dimensions=['geom.w','geom.d','geom.h'];
    const currentDimension=key=>{const i=form.elements.namedItem(key);return Number(i?.value||i?.placeholder||0);};
    const dimensionsSection=form.querySelector('[data-section="dimensions"]');
    if(dimensionsSection&&dimensions.every(key=>form.elements.namedItem(key))){
      const lock=document.createElement('button');lock.type='button';lock.className='ratio-lock';lock.setAttribute('aria-pressed','false');
      lock.textContent=zh?'等比：关':'Ratio: off';lock.title=zh?'锁定宽、深、高的比例':'Keep width, depth and height in proportion';
      lock.onclick=()=>{locked=!locked;lock.setAttribute('aria-pressed',String(locked));lock.textContent=zh?(locked?'等比：开':'等比：关'):(locked?'Ratio: on':'Ratio: off');};
      dimensionsSection.querySelector('legend').append(lock);
    }
    for(const name of ['dimensions','position','stroke']){
      const group=form.querySelector('[data-section="'+name+'"]');if(!group)continue;
      const unit=document.createElement('span');unit.className='field-unit';
      unit.textContent=name==='stroke'?'SVG px':(zh?'图表单位':'diagram units');
      unit.title=name==='stroke'?(zh?'SVG 中的线宽；随画布缩放':'Stroke width in SVG coordinates; scales with the canvas'):(zh?'投影前的逻辑坐标，随视图缩放；不是屏幕像素':'Logical coordinates before projection; not screen pixels');
      group.querySelector('legend').append(unit);
    }
    let ratioBase=Object.fromEntries(dimensions.map(k=>[k,currentDimension(k)]));
    const commit=async()=>{
      clearTimeout(debounce);
      if(inFlight){await inFlight;return commit();}
      if(cancelled)return true;
      if(baseSource!==srcEl.value||baseProjection!==VIEWMODE){cancelled=true;return true;}
      const changes=changesNow();if(!Object.keys(changes).length)return true;
      if(!form.checkValidity()){
        inform('error',zh?'数值无效，图形未更新':'Invalid value. Drawing unchanged.');return false;
      }
      const submitted=Object.fromEntries(controls().map(i=>[i.name,i.value]));
      const frame=captureSceneFrame(),render=++renderVersion,requestSource=baseSource;
      inform('busy',zh?'更新中…':'Updating…');
      inFlight=(async()=>{
        try{
          const r=await studioFetch('/api/edit?'+qpFor(t)+'&f='+encodeURIComponent(JSON.stringify(changes))+'&format='+encodeURIComponent(LANG)+projQS(),{method:'POST',body:requestSource});
          if(!r.ok)throw Error(await r.text());
          const result=await r.json();
          if(cancelled||srcEl.value!==requestSource||render!==renderVersion||baseProjection!==VIEWMODE){cancelled=true;return false;}
          if(!result.svg||typeof result.yaml!=='string')throw Error(L('render_failed'));
          pushUndo();srcEl.value=result.yaml;baseSource=result.yaml;setDirty();persistDraft();
          // Keep the form (and its caret/newer values) alive during accepted redraws.
          for(const input of controls())input.dataset.original=submitted[input.name];
          updateModel(result);zoomer.innerHTML=result.svg;buildMap();paint(pinnedRange());wireHover();wireDrag(true);adaptStage();restoreSceneFrame(frame);markRendered();showIssues(result.issues||[]);
          // Keep computed hints in sync without replacing the active input/caret.
          const position=Object.entries(result.layout_state?.positions||{}).find(([key])=>decodeURIComponent(key.split('/').pop())===t.key)?.[1];
          const model=window.interactionModel?.find(p=>p.id===t.key);
          for(const input of controls()){
            const value=input.name.startsWith('geom.')?model?.[input.name.slice(-1)]:input.name.startsWith('offset.')?position?.[input.name.slice(-1)]:undefined;
            if(value!=null&&Number.isFinite(Number(value)))input.placeholder=String(Number(Number(value).toFixed(3)));
          }
          inform('saved',zh?'已更新':'Updated');return true;
        }catch(error){
          if(error.stale)cancelled=true;else inform('error',String(error.message||error));
          return false;
        }
      })();
      const ok=await inFlight;inFlight=null;
      if(!ok)return false;
      // New keystrokes arriving during rendering become the next serialized edit.
      if(Object.keys(changesNow()).length)return commit();
      return true;
    };
    retry.onclick=commit;
    revert.onclick=()=>{clearTimeout(debounce);for(const input of controls())input.value=input.dataset.original;inform('idle',zh?'修改已取消':'Edit discarded');};
    selectionSession={target:t,form,lang:UILANG,current:()=>!cancelled&&baseSource===srcEl.value&&baseProjection===VIEWMODE,cancel:()=>{cancelled=true;clearTimeout(debounce);},flush:commit,pending:()=>!cancelled&&(!!inFlight||Object.keys(changesNow()).length>0)};
    form.addEventListener('input',e=>{
      const input=e.target;
      if(locked&&dimensions.includes(input.name)&&input.value!==''&&input.validity.valid){
        const old=ratioBase[input.name],value=Number(input.value);
        if(old>0&&value>0)for(const key of dimensions)if(key!==input.name)form.elements.namedItem(key).value=String(Number((ratioBase[key]*value/old).toFixed(4)));
      }
      ratioBase=Object.fromEntries(dimensions.map(k=>[k,currentDimension(k)]));
      inform('pending',zh?'等待更新…':'Pending update…');clearTimeout(debounce);debounce=setTimeout(commit,300);
    });
    form.addEventListener('change',()=>{clearTimeout(debounce);commit();});
    form.onsubmit=e=>{e.preventDefault();return commit();};
    form.append(feedback);
    selectionEditor.append(form);
  }catch(error){if(version===selectionVersion&&!error.stale){const p=document.createElement('p');p.textContent=String(error.message||error);selectionEditor.append(p);}}
}

function wireDrag(preserveInspector=false){
  zoomer.querySelectorAll('path[data-edge-hit]').forEach(p=>p.remove());
  // Attach unconditionally — probe() may not have resolved at first
  // paint; commitMove() guards on serverOK at drop time instead.
  zoomer.querySelectorAll('g[data-part-id]').forEach(g=>{
    // Hover affordance: 4-way 'move' arrows — clearly distinct from the
    // canvas pan cursor (open-hand 'grab'), so a movable object reads as
    // movable the instant the pointer is over it.
    g.style.cursor='move';
    // Container shapes (boundary/group): hit only the painted silhouette, NOT the
    // rectangular bounding box. The iso diamond's bounding box is far larger than
    // the visible shape and overlaps neighbours, so bounding-box made the pointer
    // over "empty" canvas land inside a container's box and light it up. With
    // visiblePainted only the drawn edges/faces respond.
    if(window.interactionModel){
      const pm=window.interactionModel.find(p=>p.id===g.getAttribute('data-part-id').replace(/~\d+$/,''));
      if(pm&&pm.container) g.setAttribute('pointer-events','visiblePainted');
    }
    g.addEventListener('mousedown',e=>{
      if(e.altKey||spacePan||e.button===1)return;
      if(e.button!==0) return;   // left-button drags only; right-click = context menu
      e.preventDefault();   // suppress the browser's native SVG image-drag
      e.stopPropagation();  // don't let the viewport start a pan
      g.style.cursor='grabbing';
      document.body.style.cursor='grabbing';  // hold feedback if pointer outruns the element
      g.classList.add('dragging');
      const did=g.getAttribute('data-part-id').replace(/~\d+$/,'');
      // Group move: pressing a node that is IN the multi-selection drags the
      // whole selection by the same delta (committed server-side as one
      // atomic move-multi op → one undo step). Every selected <g> live-follows.
      const group=(selection.size>1&&selection.has(did))?[...selection]:null;
      const set=dragMemberIds(window.interactionModel,group||[did]);
      const els=[];
      zoomer.querySelectorAll('g[data-part-id]').forEach(el=>{
        if(set.has(baseId(el))) els.push({el,base:el.getAttribute('transform')||''});
      });
      // connectors docked to any dragged node, so they can live-follow the
      // drag (an edge with BOTH ends in the set rides along rigidly)
      const edges=[];
      zoomer.querySelectorAll('path[data-connector],path[data-edge-hit]').forEach(p=>{
        const mf=set.has((p.getAttribute('data-from')||'').replace(/~\d+$/,'')), mt=set.has((p.getAttribute('data-to')||'').replace(/~\d+$/,''));
        if(mf||mt) edges.push({el:p,mf,mt,baseD:p.getAttribute('d')});
      });
      nodeDrag={el:g,id:did,ids:group,els,x:e.clientX,y:e.clientY,base:g.getAttribute('transform')||'',edges};
    });
    g.addEventListener('contextmenu',e=>{
      e.preventDefault(); e.stopPropagation();
      showCtx(e.clientX,e.clientY,'node',g.getAttribute('data-part-id').replace(/~\d+$/,''));
    });
    // Double-click = edit details, same as right-click → Edit (a no-move
    // release is below the 2px drag threshold, so it never commits a move).
    g.addEventListener('dblclick',e=>{
      e.preventDefault(); e.stopPropagation();
      openDetail({kind:'node',key:g.getAttribute('data-part-id').replace(/~\d+$/,'')});
    });
  });
  zoomer.querySelectorAll('path[data-connector]').forEach(p=>{
    // Keep the authored stroke width; visible segment handles enlarge the
    // editing target without changing the drawing.
    // Initial cursor — updated dynamically on mousemove below.
    p.style.cursor='grab';
    p.addEventListener('contextmenu',e=>{
      e.preventDefault(); e.stopPropagation();
      showCtx(e.clientX,e.clientY,'edge',p.getAttribute('data-connector'));
    });
    p.addEventListener('dblclick',e=>{
      e.preventDefault(); e.stopPropagation();
      openDetail({kind:'edge',key:p.getAttribute('data-connector')});
    });
    // Dynamic directional cursor: reflect the iso axis the segment will travel on.
    // world-X segment (axisIsX) drags in world-Y → screen direction ↗↙ (nesw-resize)
    // world-Y segment (!axisIsX) drags in world-X → screen direction ↖↘ (nwse-resize)
    function refreshEdgeCursor(cx,cy){
      if(nodeDrag||edgeDrag) return;
      const seg=nearestEditableSegment(p,cx,cy);
      p.style.cursor=seg?(seg.axis===2?'move':seg.axis===0?'nesw-resize':'nwse-resize'):(p.hasAttribute('data-route')?'not-allowed':'grab');
    }
    p.addEventListener('mouseenter',e=>{ refreshEdgeCursor(e.clientX,e.clientY); showSegHandles(p); });
    p.addEventListener('mousemove',e=>{ refreshEdgeCursor(e.clientX,e.clientY); });
    p.addEventListener('mouseleave',e=>{if(!edgeDrag&&!(e.relatedTarget&&e.relatedTarget.getAttribute&&e.relatedTarget.getAttribute('data-seg-handle')===p.getAttribute('data-connector')))removeSegHandles(p);});
    p.addEventListener('mousedown',e=>{
      if(e.altKey||spacePan||e.button===1)return;
      if(e.button!==0) return;   // left-button drags only; right-click = context menu
      e.preventDefault();
      e.stopPropagation();
      if(nodeDrag||edgeDrag)return;
      const seg=nearestEditableSegment(p,e.clientX,e.clientY);
      if(seg){beginSegmentDrag(p,seg,e);return;}
      // Orthogonal paths require unambiguous 3-D provenance. Never fall back
      // to the old XY-only bend edit when that information is unavailable.
      if(isTopView()||p.hasAttribute('data-route'))return;
      p.style.cursor='grabbing';document.body.style.cursor='grabbing';p.classList.add('dragging');
      edgeDrag={el:p,ci:p.getAttribute('data-connector'),x:e.clientX,y:e.clientY,
        base:p.getAttribute('transform')||'',baseD:p.getAttribute('d')};
    });
    // Invisible hit corridor in the path's own painter layer. It does not
    // thicken the drawing or place hit targets above later-painted nodes.
    const hit=p.cloneNode(false);
    hit.removeAttribute('data-connector');hit.removeAttribute('data-route');hit.removeAttribute('class');hit.removeAttribute('id');
    // SVG markers paint independently of a transparent stroke and scale with its width.
    for(const attr of ['marker-start','marker-mid','marker-end'])hit.removeAttribute(attr);
    hit.setAttribute('data-edge-hit',p.getAttribute('data-connector'));
    if(p.getAttribute('data-hit-clip'))hit.setAttribute('clip-path',p.getAttribute('data-hit-clip'));
    hit.setAttribute('stroke','transparent');hit.setAttribute('stroke-width','10');
    hit.setAttribute('vector-effect','non-scaling-stroke');hit.setAttribute('pointer-events','stroke');hit.setAttribute('aria-hidden','true');
    for(const type of ['mouseenter','mouseleave','mousemove','mousedown','click','dblclick','contextmenu']){
      hit.addEventListener(type,e=>{
        if(type==='mouseenter')p.classList.add('edge-hover');
        if(type==='mouseleave')p.classList.remove('edge-hover');
        if(type==='mousedown'&&(e.altKey||spacePan||e.button===1))return;
        e.stopPropagation();if(type==='mousedown'||type==='contextmenu')e.preventDefault();
        p.dispatchEvent(new MouseEvent(type,{clientX:e.clientX,clientY:e.clientY,button:e.button,buttons:e.buttons,
          shiftKey:e.shiftKey,altKey:e.altKey,ctrlKey:e.ctrlKey,metaKey:e.metaKey,relatedTarget:e.relatedTarget}));
        hit.style.cursor=p.style.cursor;
      });
    }
    p.after(hit);
  });
  // every re-render funnels through wireDrag — re-apply (and prune) the
  // multi-selection highlight onto the freshly replaced SVG elements.
  pruneSelection();
  if(!preserveInspector)refreshSelectionEditor();
  refreshNodeList();
  glowOnly(pinId);glowEdge(pinCi);
}

// showSegHandles / removeSegHandles: place small circle affordances at each
// mapped, uncovered segment midpoint. Native hit testing suppresses handles
// under labels, strokes and bodies outside the coverage model.
function showSegHandles(p){
  removeSegHandles(p,true);
  if(edgeDrag||nodeDrag)return;
  const svg=p.ownerSVGElement,candidates=segmentHitCandidates(p);if(!svg||!candidates)return;
  const NS='http://www.w3.org/2000/svg';
  const accent=getComputedStyle(document.documentElement).getPropertyValue('--accent').trim()||'#10aeb9';
  for(const seg of candidates.editable){
    const mx=(seg.sx+seg.ex)/2,my=(seg.sy+seg.ey)/2;
    if(Math.hypot(seg.ax-seg.bx,seg.ay-seg.by)<14)continue;
    const q={x:(seg.ax+seg.bx)/2,y:(seg.ay+seg.by)/2};
    const chosen=nearestSegmentCandidate(candidates,q.x,q.y);
    if(!chosen||chosen.segment!==seg.segment)continue;
    const hit=document.elementFromPoint(q.x,q.y);
    if(hit!==p&&(!hit||hit.getAttribute('data-edge-hit')!==p.getAttribute('data-connector')))continue; // native painter/overlay hit
    const c=document.createElementNS(NS,'circle');
    c.style.setProperty('--handle-unit',String(userPxScale()));
    c.setAttribute('cx',mx);c.setAttribute('cy',my);c.setAttribute('r',String(5*userPxScale()));
    c.setAttribute('fill',accent);c.setAttribute('stroke','#fff');c.setAttribute('stroke-width',String(1.5*userPxScale()));
    c.setAttribute('data-seg-handle',p.getAttribute('data-connector')||'');c.classList.add('seg-handle');
    c.style.cursor=seg.axis===2?'move':seg.axis===0?'nesw-resize':'nwse-resize';
    c.addEventListener('mouseleave',e=>{if(!edgeDrag&&e.relatedTarget!==p&&!(e.relatedTarget&&e.relatedTarget.getAttribute&&e.relatedTarget.getAttribute('data-edge-hit')===p.getAttribute('data-connector')))removeSegHandles(p);});
    c.addEventListener('mousedown',e=>{if(e.button!==0||e.altKey||spacePan)return;e.preventDefault();e.stopPropagation();beginSegmentDrag(p,seg,e);});
    // A handle lives above the path. Retain it when the pointer leaves the
    // path for this handle; ordinary canvas moves clear abandoned handles.
    svg.appendChild(c);requestAnimationFrame(()=>c.classList.add('visible'));
  }
}
function removeSegHandles(p,force=false){
  if(!force&&pinCi!=null&&String(pinCi)===p.getAttribute('data-connector'))return;
  const ci=p.getAttribute('data-connector')||'';
  const svg=p.ownerSVGElement; if(!svg) return;
  svg.querySelectorAll(`circle[data-seg-handle="${CSS.escape(ci)}"]`).forEach(c=>c.remove());
}
// Live follow by COMPOSING with the element's existing transform
// attribute. A node <g> already carries transform="translate(x y)";
// setting CSS style.transform would OVERRIDE that attribute in SVG and
// teleport the node to the origin — the real-browser "completely
// unusable" bug. So we add the drag delta to the attribute's own
// translate instead. Lengths are SVG user units → screen px / scale.
function liveTranslate(el, base, dx, dy){
  const m = base.match(/translate\(\s*(-?[\d.]+)[ ,]+(-?[\d.]+)\s*\)/);
  if(m){
    const nx=parseFloat(m[1])+dx, ny=parseFloat(m[2])+dy;
    el.setAttribute('transform', base.slice(0,m.index)+'translate('+nx+' '+ny+')'+base.slice(m.index+m[0].length));
  }else{
    el.setAttribute('transform', ('translate('+dx+' '+dy+') ')+base);
  }
}
// CTM inversion includes viewBox fitting and CSS zoom/pan, not just the
// Studio zoom slider. Preview and committed world deltas share this transform.
function dragUserDelta(d,e){
  const a=clientToSvgUser(d.x,d.y),b=clientToSvgUser(e.clientX,e.clientY);
  return [b[0]-a[0],b[1]-a[1]];
}
window.addEventListener('mousemove',e=>{
  const d=nodeDrag||edgeDrag; if(!d) return;
  if(d.segmentEdit){if(!d.released)requestSegmentPreview(d,e,false);return;}
  const [dx,dy]=dragUserDelta(d,e);
  if(nodeDrag && d.els) d.els.forEach(n=>liveTranslate(n.el, n.base, dx, dy)); // group: all selected ride
  else liveTranslate(d.el, d.base, dx, dy);
  // node drag: docked connector endpoints track the node in real time
  if(nodeDrag && d.edges) d.edges.forEach(ed=>ed.el.setAttribute('d', shiftEnds(ed.baseD, ed.mf, ed.mt, dx, dy)));
  // live drop-target feedback: highlight the group the node would land in, so
  // it's obvious BEFORE releasing whether the re-home was recognised.
  // (single drags only — a group move keeps every node's current parent)
  if(nodeDrag && !d.ids) highlightDropTarget(containerUnder(e.clientX,e.clientY,d.id));
});
// Mark one group slab as the active drop target (clears any previous one).
let dropTargetId=null;
function highlightDropTarget(id){
  if(id===dropTargetId) return;
  dropTargetId=id;
  zoomer.querySelectorAll('g[data-part-id].drop-target').forEach(g=>g.classList.remove('drop-target'));
  if(id){
    const g=zoomer.querySelector('g[data-part-id="'+(window.CSS&&CSS.escape?CSS.escape(id):id)+'"]');
    if(g) g.classList.add('drop-target');
  }
}
window.addEventListener('mouseup',e=>{
  const d=nodeDrag||edgeDrag, kind=nodeDrag?'node':(edgeDrag?'edge':null);
  highlightDropTarget(null);   // clear the drop-target glow regardless of outcome
  if(!kind) return;
  if(d.segmentEdit){requestSegmentPreview(d,e,true);return;}
  nodeDrag=null; edgeDrag=null;
  // restore the pre-drag transform; commit re-renders the SVG fresh
  if(d.els) d.els.forEach(n=>n.el.setAttribute('transform', n.base));
  else d.el.setAttribute('transform', d.base);
  if(d.baseD!=null) d.el.setAttribute('d', d.baseD);
  // restore live-followed edges; the commit re-render replaces them cleanly,
  // and a below-threshold release leaves nothing changed.
  if(d.edges) d.edges.forEach(ed=>ed.el.setAttribute('d', ed.baseD));
  d.el.classList.remove('dragging'); d.el.style.cursor=(kind==='edge'?'grab':'move'); document.body.style.cursor='';
  if(kind==='edge') removeSegHandles(d.el);
  const wd=screenToWorldDelta(...dragUserDelta(d,e));
  if(Math.abs(wd[0])<=2 && Math.abs(wd[1])<=2) return;   // below drag threshold
  // A completed drag's trailing click lands on the re-rendered canvas (the
  // node under the cursor was just replaced), which would clearSelection()
  // and force a re-marquee before every subsequent group move. Same guard
  // the marquee uses: swallow exactly one trailing click.
  marqueeJustEnded=true;
  if(kind==='node' && d.ids){
    // Group move: ONE atomic server round-trip moves the whole selection by
    // the same delta (relative positions preserved) = ONE undo step. No
    // reparent pass — every node keeps its current container.
    commitMove(kind, d.id, Math.round(wd[0]), Math.round(wd[1]), e.clientX, e.clientY, null, d.ids);
  }else if(kind==='node'){
    // Position first, then re-home: drop onto a group's slab joins it; drop on
    // bare canvas returns it to the scene root. The server no-ops the reparent
    // when the parent is unchanged, so an in-group nudge keeps its offset.
    const target=containerUnder(e.clientX, e.clientY, d.id);
    commitMove(kind, d.id, Math.round(wd[0]), Math.round(wd[1]), e.clientX, e.clientY)
      .then(ok=>{if(ok) return reparentNode(d.id, target||'', false);});
  }else{
    commitMove(kind, d.ci, Math.round(wd[0]), Math.round(wd[1]), e.clientX, e.clientY);
  }
});

// containerUnder returns the id of the container the drag cursor landed
// in, or null (drop to scene root).
//
// Algorithm: inverse-project the cursor's screen position (cx, cy) to world
// coordinates, then find the innermost (smallest-AABB) container whose world
// AABB contains that point.
//
// Why cursor-position rather than node-AABB overlap:
//   Drag-OUT: once the cursor leaves the container's world footprint the node
//   escapes — even if the node's own footprint still straddles the boundary.
//   The previous 5%-overlap approach failed whenever a group's AABB covered
//   the entire viewport (e.g. an auto-sized boundary with many children spread
//   across the scene), making it impossible to drag a child out at all.
//   Drag-IN to small container: cursor precision is sufficient; users aim the
//   cursor at the target group, not the node's centroid.
//   Nested containers: the innermost container wins (smallest area containing
//   the cursor point), without any extra bookkeeping.
//
// Fallback (interactionModel null, e.g. d2 file or stale server):
// pixel hit-test via elementsFromPoint.
function containerUnder(cx, cy, exceptId){
  if(window.interactionModel){
    // Inverse iso projection: screen (cx,cy) → world (curWx, curWy).
    //
    // The SVG is positioned by CSS flex layout (not by panX/panY alone), so we
    // can't use stage.left/top + panX/panY as the coordinate origin. Instead we
    // use the SVG element's getScreenCTM() which accounts for all CSS transforms,
    // flex positioning, and the viewBox, plus the data-scene-tx/ty attributes that
    // the renderer embeds to record where world (0,0) sits in SVG user space.
    //
    //   SVG user (u,v)  =  (wx-wy)*C30 + sceneTx,  (wx+wy)*S30 + sceneTy
    //   screen (cx,cy)  =  m.a*u + m.e,  m.d*v + m.f   (m = getScreenCTM)
    //
    // Rearranging: u = (cx - m.e)/m.a,  v = (cy - m.f)/m.d
    //              dsx = u - sceneTx,  dsy = v - sceneTy
    //              [curWx, curWy] = screenToWorldDelta(dsx, dsy)
    const svg = zoomer.querySelector('svg');
    if(svg){
      const m = svg.getScreenCTM();
      if(m && m.a){
        const sceneTx = parseFloat(svg.dataset.sceneTx||'0');
        const sceneTy = parseFloat(svg.dataset.sceneTy||'0');
        const [ux,uy]=clientToSvgUser(cx,cy);
        const dsx=ux-sceneTx, dsy=uy-sceneTy;
        const [curWx,curWy] = screenToWorldDelta(dsx, dsy);
        let bestId=null, bestArea=Infinity;
        const moving=dragMemberIds(window.interactionModel,[exceptId]);
        for(const pm of window.interactionModel){
          if(!pm.container||moving.has(pm.id)) continue;
          if(curWx>=pm.x&&curWx<=pm.x+pm.w&&curWy>=pm.y&&curWy<=pm.y+pm.d){
            const area=pm.w*pm.d;
            if(area<bestArea){bestArea=area;bestId=pm.id;}
          }
        }
        return bestId;
      }
    }
  }
  // Pixel fallback: walk the paint stack at the cursor.
  for(const el of document.elementsFromPoint(cx, cy)){
    const g=el.closest && el.closest('g[data-part-id]');
    if(!g) continue;
    const id=g.getAttribute('data-part-id').replace(/~\d+$/,'');
    if(id===exceptId) continue;
    if(isContainerId(id)) return id;
  }
  return null;
}
async function reparentNode(id, target, recordUndo=true){
  if(!serverOK) return;
  const pm=window.interactionModel&&window.interactionModel.find(p=>p.id===id);
  if(pm&&(pm.parentId||'')===target) return;
  const frame=captureSceneFrame();
  try{
    const r=await studioFetch('/api/op?op=reparent&id='+encodeURIComponent(id)+'&target='+encodeURIComponent(target)+'&format='+encodeURIComponent(LANG)+projQS(),{method:'POST',body:srcEl.value});
    if(!r.ok) return;
    const data=await r.json();
    if(!data.svg||typeof data.yaml!=='string') return;
    if(recordUndo) pushUndo();
    if(typeof data.yaml==='string'){ srcEl.value=data.yaml; setDirty(); persistDraft(); }
    if(data.svg){ updateModel(data); zoomer.innerHTML=data.svg; buildMap(); paint(pinnedRange()); wireHover(); wireDrag(); adaptStage(); markRendered(); restoreSceneFrame(frame); }
  }catch(_){}
}

/* reverse mapping: caret inside a part's block lights the node up */
function caretSync(){
  const line=srcEl.value.slice(0,srcEl.selectionStart).split('\n').length-1;
  let hitId=null;
  for(const id in lineMap){
    const r=lineMap[id];
    if(line>=r[0]&&line<=r[1]){hitId=id;break;}
  }
  if(!pinId && pinCi==null) glowOnly(hitId);
}
srcEl.addEventListener('keyup',caretSync);
srcEl.addEventListener('click',caretSync);

/* ── zoom & pan ─────────────────────────────────────────────────── */
let scale=1,panX=0,panY=0;
function apply(){
  zoomer.style.transform='translate('+panX+'px,'+panY+'px) scale('+scale+')';
  const z=document.getElementById('zpct');
  if(z) z.textContent=Math.round(scale*100)+'%';
  // Handles live inside the SVG, so pan/zoom moves them with the nodes for
  // free; only their on-screen SIZE needs correcting after a zoom.
  rescaleHandles();
  if(pinCi!=null&&!edgeDrag&&!nodeDrag){
    const path=zoomer.querySelector('path[data-connector="'+CSS.escape(String(pinCi))+'"]');
    if(path)showSegHandles(path);
  }
}
function zoomBy(f){
  const r=viewport.getBoundingClientRect();
  const cx=r.width/2, cy=r.height/2;
  const ns=Math.min(8,Math.max(0.2,scale*f));
  const eff=ns/scale;
  panX=cx-(cx-panX)*eff; panY=cy-(cy-panY)*eff;
  scale=ns; apply();
}
function resetView(){scale=1;panX=0;panY=0;apply();}
function fitView(){
  const svg=zoomer.querySelector('svg'); if(!svg) return;
  const r=viewport.getBoundingClientRect();
  const w=parseFloat(svg.getAttribute('width'))||svg.viewBox.baseVal.width;
  const h=parseFloat(svg.getAttribute('height'))||svg.viewBox.baseVal.height;
  if(!w||!h) return;
  const s=Math.min((r.width-32)/w,(r.height-32)/h);
  scale=Math.min(4,Math.max(0.2,s));
  panX=w*(1-scale)/2; panY=h*(1-scale)/2;
  apply();
}
viewport.addEventListener('wheel',e=>{
  e.preventDefault();
  if(edgeDrag&&edgeDrag.segmentEdit)return;
  const f=e.deltaY<0?1.1:0.9, r=viewport.getBoundingClientRect();
  const mx=e.clientX-r.left, my=e.clientY-r.top;
  panX=mx-(mx-panX)*f; panY=my-(my-panY)*f;
  scale=Math.min(8,Math.max(0.2,scale*f)); apply();
},{passive:false});
/* ── empty-canvas gestures ─────────────────────────────────────────
   plain left-drag = pan; Shift+drag = additive box selection
   alt/space/middle-drag = pan, including when starting over a node or edge
   plain click      = clear pin + selection · double-click = reset view
   Node/edge/handle mousedowns stopPropagation, so these fire on bare canvas only. */
let drag=null, marquee=null, marqueeJustEnded=false, spacePan=false;
window.addEventListener('keydown',e=>{if(e.code==='Space'&&!inEditable()&&detailModal.hidden){spacePan=true;e.preventDefault();viewport.classList.add('pan-ready');}});
window.addEventListener('keyup',e=>{if(e.code==='Space'){spacePan=false;viewport.classList.remove('pan-ready');}});
window.addEventListener('blur',()=>{spacePan=false;drag=null;if(marquee?.el)marquee.el.remove();marquee=null;viewport.classList.remove('panning','pan-ready');});
// The swallow-one-click guard protects against the TRAILING click of the
// gesture that armed it — but that click can be eaten by a node handler's
// stopPropagation and never reach the viewport. A fresh mousedown means a
// NEW user gesture, so any stale guard must die with it.
window.addEventListener('mousedown',e=>{if(edgeDrag&&edgeDrag.segmentEdit){e.preventDefault();e.stopImmediatePropagation();return;}marqueeJustEnded=false;},true);
viewport.addEventListener('mousedown',e=>{
  if(e.button===0 && e.shiftKey && !e.altKey && !spacePan){
    marquee={x0:e.clientX,y0:e.clientY,el:null,rect:null,add:e.shiftKey};
    e.preventDefault();
    return;
  }
  if(e.button!==0 && e.button!==1) return;
  e.preventDefault();
  drag={x:e.clientX-panX,y:e.clientY-panY,startX:e.clientX,startY:e.clientY};viewport.classList.add('panning');
});
window.addEventListener('mousemove',e=>{if(!drag)return;panX=e.clientX-drag.x;panY=e.clientY-drag.y;apply();});
window.addEventListener('mouseup',e=>{if(drag&&Math.hypot(e.clientX-drag.startX,e.clientY-drag.startY)>3)marqueeJustEnded=true;drag=null;viewport.classList.remove('panning');});
window.addEventListener('mousemove',e=>{
  if(!marquee) return;
  if(!marquee.el){
    // below 4px it's still a click; don't flash a 1px box on every click
    if(Math.abs(e.clientX-marquee.x0)<4 && Math.abs(e.clientY-marquee.y0)<4) return;
    const el=document.createElement('div');
    el.className='marquee';
    viewport.appendChild(el);
    marquee.el=el;
  }
  const r={left:Math.min(marquee.x0,e.clientX), top:Math.min(marquee.y0,e.clientY),
           right:Math.max(marquee.x0,e.clientX), bottom:Math.max(marquee.y0,e.clientY)};
  marquee.rect=r;
  const vp=viewport.getBoundingClientRect();
  marquee.el.style.left=(r.left-vp.left)+'px';
  marquee.el.style.top=(r.top-vp.top)+'px';
  marquee.el.style.width=(r.right-r.left)+'px';
  marquee.el.style.height=(r.bottom-r.top)+'px';
  // live preview: highlight what a release right now would select
  const hits=new Set(marqueeHits(r));
  if(marquee.add) for(const id of selection) hits.add(id);
  zoomer.querySelectorAll('g[data-part-id]').forEach(g=>g.classList.toggle('sel',hits.has(baseId(g))));
});
window.addEventListener('mouseup',e=>{
  if(!marquee) return;
  const mq=marquee; marquee=null;
  if(!mq.el) return;               // no box drawn → plain click; the click handler clears
  mq.el.remove();
  const hits=marqueeHits(mq.rect);
  if(mq.add) hits.forEach(id=>selection.add(id));
  else selection=new Set(hits);
  applySelectionClasses();
  marqueeJustEnded=true;           // the trailing click must not clear what we just selected
});
viewport.addEventListener('dblclick',resetView);
viewport.addEventListener('click',e=>{
  // Consume the swallow-one-click guard FIRST, whatever the click landed on:
  // a marquee/drag whose trailing click hits a node would otherwise leave the
  // flag armed and silently eat the user's next real canvas click.
  const swallow=marqueeJustEnded; marqueeJustEnded=false;
  if(e.target.closest && e.target.closest('g[data-part-id]')) return;
  if(swallow) return;
  clearSelection();
  if(pinId!==null||pinCi!==null){pinId=null;pinCi=null;glowOnly(null);glowEdge(null);paint(null);}
  refreshSelectionEditor();
});
// Right-click the empty canvas → edit the whole-image background/grid. Node
// and edge contextmenu handlers stopPropagation, so this fires only on bare
// canvas (or a node/edge face that isn't draggable, which is fine).
viewport.addEventListener('contextmenu',e=>{
  if(e.target.closest && (e.target.closest('g[data-part-id]')||e.target.closest('path[data-connector]'))) return;
  e.preventDefault();
  showCtx(e.clientX,e.clientY,'canvas','');
});

/* ── adaptive stage: tint the backdrop after the scene's canvas ── */
function hexRGB(c){
  if(!c) return null;
  c=c.trim();
  let m=c.match(/^#([0-9a-f]{3})$/i);
  if(m) return [parseInt(m[1][0]+m[1][0],16),parseInt(m[1][1]+m[1][1],16),parseInt(m[1][2]+m[1][2],16)];
  m=c.match(/^#([0-9a-f]{6})/i);
  if(m) return [parseInt(m[1].slice(0,2),16),parseInt(m[1].slice(2,4),16),parseInt(m[1].slice(4,6),16)];
  return null;
}
function adaptStage(){
  const st=document.getElementById('stage');
  const r=zoomer.querySelector('rect[data-layer="canvas-bg"]');
  const rgb=r?hexRGB(r.getAttribute('fill')):null;
  if(!rgb){st.style.removeProperty('--stage-bg');st.style.removeProperty('--stage-dot');return;}
  const lum=(0.2126*rgb[0]+0.7152*rgb[1]+0.0722*rgb[2])/255;
  if(lum<0.45){
    const mix=rgb;
    st.style.setProperty('--stage-bg','rgb('+mix.join(',')+')');
    st.style.setProperty('--stage-dot','rgba(255,255,255,.07)');
  }else{
    const mix=rgb;
    st.style.setProperty('--stage-bg','rgb('+mix.join(',')+')');
    st.style.setProperty('--stage-dot','rgba(15,23,42,.08)');
  }
}

// Object navigation uses the rendered identity, never guessed source offsets.
function refreshNodeList(){
  const list=document.getElementById('node-list');if(!list)return;
  const search=document.getElementById('node-filter');search.placeholder=UILANG==='zh'?'按名称或 ID 查找':'Find by name or ID';
  const query=search.value.trim().toLowerCase();list.replaceChildren();
  const seen=new Set();
  for(const g of zoomer.querySelectorAll('g[data-part-id]')){
    const id=baseId(g);if(seen.has(id))continue;seen.add(id);
    const text=[...g.querySelectorAll('text')].filter(t=>t.closest('g[data-part-id]')===g).map(t=>t.textContent).join(' ').trim()||id;
    if(!(id+' '+text).toLowerCase().includes(query))continue;
    const button=document.createElement('button');button.type='button';button.className='node-row';button.dataset.node=id;
    button.setAttribute('aria-current',String(pinId===id));
    const name=document.createElement('span');name.textContent=text;
    const key=document.createElement('code');key.textContent=id;button.append(name,key);
    button.onclick=()=>focusObject({kind:'node',key:id});list.append(button);
  }
  if(!list.children.length){const p=document.createElement('p');p.textContent=UILANG==='zh'?'没有匹配的节点':'No matching nodes';list.append(p);}
}
async function focusObject(target){
  if(selectionSession&&!await selectionSession.flush()){showWorkspacePane('properties');return;}
  pinId=target.kind==='node'?target.key:null;pinCi=target.kind==='edge'?Number(target.key):null;
  showWorkspacePane('properties');await refreshSelectionEditor();glowOnly(pinId);glowEdge(pinCi);paint(pinnedRange());
  const el=pinId?zoomer.querySelector('g[data-part-id="'+CSS.escape(pinId)+'"]'):zoomer.querySelector('path[data-connector="'+pinCi+'"]');
  if(el){const v=viewport.getBoundingClientRect(),r=el.getBoundingClientRect();panX+=v.left+v.width/2-r.left-r.width/2;panY+=v.top+v.height/2-r.top-r.height/2;apply();}
}
function issueTarget(path){
  if(!path||path==='$')return null;
  // Connector indices use the same authored order as the rendered hit regions.
  const edge=String(path).match(/connectors\[(\d+)\]/);
  if(edge&&zoomer.querySelector('path[data-connector="'+edge[1]+'"]'))return {kind:'edge',key:edge[1]};
  const ids=(window.interactionModel||[]).map(p=>p.id).sort((a,b)=>b.length-a.length);
  for(const id of ids)if(String(path).split(/[.\[\]"']/).includes(id))return {kind:'node',key:id};
  return null;
}
/* ── issues → source navigation ─────────────────────────────────── */
function pathToLine(path){
  const segs=String(path||'').replace(/\[(\d+)\]/g,'.$1').split('.').filter(Boolean);
  const lines=srcEl.value.split('\n');
  let pos=0, indent=-1;
  for(const sg of segs){
    if(/^\d+$/.test(sg)){
      let n=+sg, itemIndent=-1, found=-1;
      for(let i=pos+1;i<lines.length;i++){
        const t=lines[i]; if(!t.trim()) continue;
        const ind=t.search(/\S/);
        if(ind<=indent) break;
        if(/^\s*-(\s|$)/.test(t)){
          if(itemIndent<0) itemIndent=ind;
          if(ind===itemIndent){ if(n===0){found=i;break;} n--; }
        }
      }
      if(found<0) return pos;
      pos=found; indent=lines[found].search(/\S/);
      continue;
    }
    const re=new RegExp('^\\s*(?:- )?'+sg.replace(/[.*+?^${}()|[\]\\]/g,'\\$&')+'\\s*:');
    let found=-1;
    for(let i=pos;i<lines.length;i++){
      if(re.test(lines[i])){found=i;break;}
    }
    if(found<0) return pos;
    pos=found; indent=lines[found].search(/\S/);
  }
  return pos;
}
function jumpToIssue(path){
  showWorkspacePane('source');
  const ln=pathToLine(path);
  flashLine=ln;
  paint(pinnedRange());
  scrollToLine(ln);
  setTimeout(()=>{flashLine=-1;paint(pinnedRange());},1500);
}

/* ── live re-render against isotopo serve ───────────────────────── */
const liveEl=document.getElementById('live'), renderBtn=document.getElementById('render');
document.getElementById('auto').addEventListener('change',e=>{
  if(!e.target.checked) clearTimeout(timer);
});
let serverOK=false, timer=null, currentIssues=[];
// One consolidated status (top-right). It replaces the old renderer pill AND
// the file-tab dirty dot: it reports connection + freshness in one place,
// stamping the time of the last successful render so the user can see how
// current the canvas is (auto-render is on by default).
function nowTime(){const d=new Date(),p=n=>String(n).padStart(2,'0');return p(d.getHours())+':'+p(d.getMinutes())+':'+p(d.getSeconds());}
function setStatus(cls,text,title){liveEl.className=cls;liveEl.textContent=text;liveEl.title=title||'';}
function markRendered(){setStatus('ok',L('rendered')+' '+nowTime(),L('t_insync'));document.dispatchEvent(new Event('studio-rendered'));}
function updateSavePolicy(){
  const el=document.querySelector(".save-policy");
  document.getElementById('save-conflict').hidden=!fileBinding.conflict||!!copySession;
  if(fileBinding.conflict&&!copySession){
    el.textContent=L('save_error');
    el.dataset.state='error';
    el.title=L('file_conflict');
    document.getElementById('save-retry').hidden=true;
    document.getElementById('overwrite').disabled=true;
    return;
  }
  if(!el) return;
  if(copySession){
    const same=JSON.stringify(snapshot())===copySession.saved;
    el.textContent=UILANG==='zh'?(same?'副本已保存':'副本 · 未自动保存'):(same?'Copy saved':'Copy · autosave off');
    el.dataset.state=same?'saved':'pending';
    el.title=copySession.name||el.textContent;
    document.getElementById('save-retry').hidden=true;
    return;
  }
  const key=!location.protocol.startsWith('http')?"save_static":!serverOK?"save_offline":
    ({saved:"save_policy",pending:"save_pending",saving:"save_busy",error:"save_error"}[saveState]);
  el.textContent=L(key); el.dataset.state=serverOK?saveState:"offline";
  const retry=document.getElementById('save-retry');if(retry)retry.hidden=saveState!=='error'||!serverOK;
  el.title=saveMessage || (serverOK?L('t_autosaved')+' · '+PATH:L('t_static'));

}
async function probe(){
  const ovBtn=document.getElementById('overwrite');
  if(!location.protocol.startsWith('http')){
    setStatus('',L('static_file'),L('t_static'));
    renderBtn.disabled=true; if(ovBtn) ovBtn.disabled=true; updateWorkspaceAvailability(); updateSavePolicy(); return;
  }
  const was=serverOK;
  try{
    const r=await studioFetch('/api/ping');
    serverOK=r.ok;
  }catch(_){serverOK=false;}
  renderBtn.disabled=!serverOK; if(ovBtn) ovBtn.disabled=!serverOK; updateWorkspaceAvailability(); updateSavePolicy();
  if(!serverOK){
    setStatus('err',L('offline'),L('t_offline'));
  }else if(!was){
    markRendered(); // recovered (or first probe): the shown canvas is current
  }
}
// View mode: 'iso' (2.5D, default) or 'top' (flat plan). It's a PREVIEW
// override sent as ?projection= on every render/edit round-trip — the source
// the editor holds is never rewritten, so toggling back is lossless.
let VIEWMODE=isTopView()?'top':'iso',renderVersion=0,viewRequestVersion=0;
function projQS(){ return '&projection='+VIEWMODE; }
function updateViewControls(){
  for(const [id,mode] of [['viewtoggle','iso'],['view-top','top']]){
    const button=document.getElementById(id);if(!button)continue;
    button.setAttribute('aria-pressed',String(VIEWMODE===mode));
  }
}
async function toggleView(){return setView(VIEWMODE==='top'?'iso':'top');}
async function setView(mode){
  if(!['iso','top'].includes(mode))return;
  const request=++viewRequestVersion;
  if(mode===VIEWMODE)return;
  if(selectionSession&&!await selectionSession.flush()){showWorkspacePane('properties');return;}
  if(request!==viewRequestVersion)return;
  designRevision++;
  cancelSegmentDrag();
  VIEWMODE=mode;
  updateViewControls();
  if(serverOK)await rerender();
}
async function rerender(reflow=false,purpose="",readable=false){
  reflow=reflow===true;
  if(!serverOK) return;
  cancelSegmentDrag();
  const source=srcEl.value,projection=VIEWMODE,version=++renderVersion;
  document.dispatchEvent(new Event('studio-rendering'));
  renderBtn.textContent=L('rendering');
  setStatus('',L('rendering'),'');
  try{
    const r=await studioFetch('/api/render?format='+encodeURIComponent(LANG)+projQS(),{method:'POST',body:source,reflow,purpose,readable});
    const data=await r.json();
    if(version!==renderVersion||source!==srcEl.value||projection!==VIEWMODE)return;
    showIssues(data.issues||[]);
    if(data.svg){
      if(reflow||purpose)pushUndo();
      updateModel(data,!reflow&&!purpose);
      zoomer.innerHTML=data.svg;
      buildMap(); paint(pinnedRange()); wireHover(); wireDrag(); adaptStage();
      staleEl.hidden=true;
      markRendered();
    }else{
      if(DESIGN_MODE){designValid=false;setDirty(true);}
      staleEl.hidden=false;
      setStatus('err',L('render_failed'),L('t_render_failed'));
    }
  }catch(e){
    if(e.stale)return;
    if(DESIGN_MODE){designValid=false;setDirty(true);}
    showIssues([{severity:'error',path:'$',message:String(e)}]);
    staleEl.hidden=false;
    probe();
  }
  renderBtn.textContent=L('render');
}
function showIssues(list){
  currentIssues=list;
  const el=document.getElementById('issues'),panel=document.getElementById('issues-panel');
  const errors=list.filter(i=>i.severity==='error').length,warnings=list.length-errors;
  panel.hidden=!list.length;
  document.getElementById('issues-summary').textContent=UILANG==='zh'?('检查结果 · '+errors+' 个错误 / '+warnings+' 个提醒'):('Review · '+errors+' error'+(errors===1?'':'s')+' / '+warnings+' warning'+(warnings===1?'':'s'));
  panel.classList.toggle('has-errors',errors>0);
  const review=document.getElementById('review-status');
  review.textContent=errors?(UILANG==='zh'?errors+' 个错误':errors+(errors===1?' error':' errors')):warnings?(UILANG==='zh'?warnings+' 个提醒':warnings+(warnings===1?' warning':' warnings')):projectRequirements?(UILANG==='zh'?'渲染正常':'Render OK'):(UILANG==='zh'?'无问题':'No issues');
  review.dataset.state=errors?'error':warnings?'warning':'clear';
  review.title=list.length?list[0].message:L('no_issues');
  document.getElementById('issues-empty').hidden=!!list.length;
  document.getElementById('issues-tab').textContent=L('issues')+(list.length?' · '+list.length:'');
  if(errors){panel.open=true;showWorkspacePane('issues');}
  if(!list.length){el.classList.remove('show');el.innerHTML='';return;}
  el.classList.add('show');
  el.replaceChildren();
  for(const issue of list){
    const row=document.createElement('div');row.className='issue-row '+(issue.severity==='error'?'err':'warn');
    const text=document.createElement('p');text.textContent=issue.message+(issue.suggest?' ('+issue.suggest+')':'');row.append(text);
    const actions=document.createElement('div');actions.className='issue-actions';
    const target=issueTarget(issue.path);
    if(target){const locate=document.createElement('button');locate.type='button';locate.textContent=UILANG==='zh'?'定位对象':'Locate object';locate.onclick=()=>focusObject(target);actions.append(locate);}
    const source=document.createElement('button');source.type='button';source.dataset.path=issue.path||'';
    source.textContent=UILANG==='zh'?'查看源码':'View source';source.title=issue.path||'$';source.onclick=()=>jumpToIssue(issue.path);actions.append(source);
    row.append(actions);el.append(row);
  }
}
// A full source replacement is one project edit. The browser only
// remembers the text, whereas Studio history also restores the layout.
srcEl.addEventListener('beforeinput',e=>{
  if(DESIGN_MODE && designIsCurrent() && srcEl.selectionStart===0 && srcEl.selectionEnd===srcEl.value.length &&
     ['insertFromPaste','insertReplacementText','insertText'].includes(e.inputType)) pushUndo();
});
srcEl.addEventListener('input',()=>{
  designRevision++;
  cancelSegmentDrag();
  buildMap(); paint(null);
  lastTypeTime=Date.now();   // debounce autosave while keystrokes are in flight
  setDirty();
  persistDraft();
  if(document.getElementById('auto').checked && serverOK){
    clearTimeout(timer); timer=setTimeout(()=>{if(document.getElementById('auto').checked)rerender();},600);
  }
});

document.getElementById('keep-draft').onclick=async()=>{
  if(selectionSession&&!await selectionSession.flush()){showWorkspacePane('properties');return;}
  if(!DESIGN_MODE)return downloadCopy();
  const draft={version:1,format:LANG,requirements:projectRequirements||undefined,source:fileBinding.sourceForDisk(srcEl.value),layout_state:layoutState};
  downloadBlob(new Blob([JSON.stringify(draft,null,2)],{type:'application/json'}),FILENAME.replace(/\.isotopo\.json$/i,'.draft.isotopo.json'));
};
// Both Save now and the background poll use the same conditional writer.
// Reserve the editor before awaiting field commits or a fresh preview.
let syncing = false, lastTypeTime = 0;
function fileDetached() {
  return copySession || document.querySelector('#revision-review[open],#bundle-preview[open],#motion-editor[open]');
}
// Bind the action to the saved project, never to an outdated preview.
const deliveryButton=document.getElementById("deliver-project");
if (DESIGN_MODE && /^https?:$/.test(location.protocol) && document.querySelector('meta[name="isotopo-file"]') && deliveryButton) {
 const status=document.getElementById("delivery-status");
 const compose=document.getElementById("readable-project");
 if(compose){
  compose.hidden=false;
  compose.addEventListener("click",async()=>{
   compose.disabled=true;
   try{await rerender(true,"",true)}finally{compose.disabled=false}
  });
 }
 deliveryButton.hidden=false;
 deliveryButton.addEventListener("click",async()=>{
  const snapshot=designRevision, tag=fileBinding.baseline.tag;
  const current=()=>snapshot===designRevision && tag===fileBinding.baseline.tag && !fileDetached() && !fileBinding.dirty && !fileBinding.conflict && designIsCurrent() && !selectionSession?.pending();
  status.hidden=false;
  if(!tag||!current()){status.textContent=L('delivery_stale');return;}
  deliveryButton.disabled=true;
  status.textContent=L('delivery_wait');
  try {
   const response=await studioRequest('/api/project-delivery',{method:'POST',headers:{'If-Match':tag}});
   if(!response.ok)throw new Error(await response.text());
   const data=await response.json();
   if(current())status.textContent=(UILANG==='zh'?`已导出 · ${data.parts} 个部件 · ${data.edges} 条连线`:`Exported · ${data.parts} parts · ${data.edges} links`)+'\n'+data.directory;
  } catch (e) {
   if(current())status.textContent=L('delivery_error')+' · '+e.message;
  } finally {
   if(!current())status.textContent=L('delivery_stale');
   deliveryButton.disabled=false;
  }
 });
 document.getElementById('file-menu').addEventListener('toggle',e=>{if(!e.target.open)status.hidden=true;});
}
function syncTick() { return syncFile(false); }
function overwriteFile() { return syncFile(true); }
async function syncFile(manual) {
  if (syncing || fileBinding.conflict || fileDetached()) return;
  if (!manual && (!serverOK || !location.protocol.startsWith('http') || selectionSession?.pending())) return;
  syncing = true;
  let button, caption;
  try {
    if (manual) {
      if (selectionSession && !await selectionSession.flush()) return;
      if (!serverOK) { setStatus('err', L('offline'), L('t_offline_write')); return; }
      if (!designIsCurrent()) await rerender();
    }
    const result = await fileBinding.sync({
      force: manual,
      blocked: () => !serverOK || fileDetached() || selectionSession?.pending(),
      canSave: () => designIsCurrent() && (manual || Date.now() - lastTypeTime >= 600),
      onWrite() {
        if (manual || saveState !== 'error') {
          saveState = 'saving';
          updateSavePolicy();
        }
        if (manual) {
          button = document.getElementById('overwrite');
          if (button) {
            caption = button.textContent;
            button.disabled = true;
            button.textContent = L('saving');
          }
        }
      },
    });
    if (!result) return;
    if (result.error !== undefined) {
      if (result.conflict) {
        persistDraft();
        document.getElementById('file-menu').open = false;
      }
      saveState = 'error';
      saveMessage = result.error;
      updateSavePolicy();
      if (manual) setStatus('err', L('not_saved'), saveMessage);
      return;
    }
    if (result.saved) {
      setDirty();
      persistDraft();
    } else if (result.changed) {
      designRevision++;
      if (DESIGN_MODE) {
        layoutState = JSON.parse(fileBinding.baseline.layout);
        undoStack = [];
        redoStack = [];
        refreshHistoryControls();
      }
      srcEl.value = fileBinding.baseline.source;
      pendingDraft = null;
      setDirty(false);
      drafts.clear();
      buildMap();
      paint(pinnedRange());
      if (serverOK) rerender();
      setStatus('', L('updated_from_file') + ' ' + nowTime(), PATH);
    } else if (saveState === 'error') {
      setDirty(false);
    }
  } catch (error) {
    saveState = 'error';
    saveMessage = String(error);
    updateSavePolicy();
    if (manual) setStatus('err', L('save_failed'), saveMessage);
  } finally {
    syncing = false;
    if (button) {
      button.disabled = fileBinding.conflict;
      button.textContent = caption || L('overwrite');
    }
  }
}
setInterval(syncTick,1000);
window.addEventListener('keydown',e=>{
  // ⌘Z / ⌘⇧Z undo-redo of structural edits — only when not typing in the
  // editor (the textarea keeps its own native text undo).
  if((e.metaKey||e.ctrlKey)&&(e.key==='z'||e.key==='Z')&&!inEditable()){
    e.preventDefault(); e.shiftKey?redo():undo(); return;
  }
  if((e.metaKey||e.ctrlKey)&&e.key==='Enter'){e.preventDefault();rerender();return;}
  if((e.metaKey||e.ctrlKey)&&e.key==='0'){e.preventDefault();fitView();return;}
  if((e.metaKey||e.ctrlKey)&&(e.key==='='||e.key==='+')){e.preventDefault();zoomBy(1.25);return;}
  if((e.metaKey||e.ctrlKey)&&e.key==='-'){e.preventDefault();zoomBy(0.8);return;}
  if(e.key==='Escape'&&edgeDrag&&edgeDrag.segmentEdit){e.preventDefault();cancelSegmentDrag();return;}
  if(e.key==='Escape'){hideDialog(document.getElementById('help'));hideCtx();closeDetail();clearSelection();pinId=null;pinCi=null;glowOnly(null);glowEdge(null);refreshSelectionEditor();return;}
  // Delete / Backspace removes the multi-selection (one atomic batch = one
  // undo step) when there is one, else the pinned object — but only when not
  // typing in a text field and no modal is open, so it never eats a backspace.
  if((e.key==='Delete'||e.key==='Backspace')&&!inEditable()&&detailModal.hidden){
    if(selection.size>0){
      const ids=[...selection].filter(id=>!isContainerId(id));
      if(ids.length){ e.preventDefault(); deleteSelection(ids); return; }
    }
    if((pinId||pinCi!=null)&&deletePinned()){ e.preventDefault(); return; }
  }
  if(e.key==='?'&&!inEditable()){toggleHelp();}
});
// Dialogs keep keyboard focus inside and return it to their opening control.
function showDialog(el){
  if(!el.hidden) return;
  el._returnFocus=document.activeElement; el.hidden=false;
  const target=el.querySelector('button, input, [tabindex="0"]');
  if(target) target.focus();
}
function hideDialog(el){
  if(el.hidden) return;
  el.hidden=true;
  if(el._returnFocus && el._returnFocus.isConnected) el._returnFocus.focus();
}
function toggleHelp(){
  const h=document.getElementById('help');
  h.hidden?showDialog(h):hideDialog(h);
}
document.getElementById('help').addEventListener('click',e=>{
  if(e.target.id==='help') hideDialog(e.target);
});
[document.getElementById('help'),detailModal].forEach(el=>el.addEventListener('keydown',e=>{
  e.stopPropagation();
  if(e.key==='Escape'){e.preventDefault();el===detailModal?closeDetail():hideDialog(el);return;}
  if(e.key!=='Tab') return;
  const items=[...el.querySelectorAll('button, input, select, textarea, a[href], [tabindex="0"]')]
    .filter(x=>!x.disabled && x.getClientRects().length);
  if(!items.length) return;
  const first=items[0],last=items[items.length-1];
  if(e.shiftKey&&document.activeElement===first){e.preventDefault();last.focus();}
  else if(!e.shiftKey&&document.activeElement===last){e.preventDefault();first.focus();}
}));
srcEl.addEventListener('keydown',e=>{
  if(e.key==='Tab'&&!e.shiftKey){
    e.preventDefault();
    srcEl.setRangeText('  ',srcEl.selectionStart,srcEl.selectionEnd,'end');
    srcEl.dispatchEvent(new Event('input'));
  }
});

/* ── path display: middle-truncate by segment to fit ───────────── */
const fpathEl=document.getElementById('fpath');
function renderPath(){
  const segs=PATH.split('/').filter(Boolean);
  segs.pop(); // basename is rendered separately in bold
  fpathEl.title=PATH;
  const set=k=>{
    if(k>=segs.length){fpathEl.textContent='/'+segs.map(x=>x+'/').join('');return;}
    if(k<=0){fpathEl.textContent='…/';return;}
    const nt=Math.ceil(k/2), nh=k-nt;
    const head=segs.slice(0,nh).map(x=>x+'/').join('');
    const tail=segs.slice(-nt).map(x=>x+'/').join('');
    fpathEl.textContent=(nh>0?'/'+head:'')+'…/'+tail;
  };
  let k=segs.length;
  set(k);
  while(k>0 && fpathEl.scrollWidth>fpathEl.clientWidth){k--;set(k);}
}
window.addEventListener('resize',renderPath);

/* ── editor panel toggle (collapse/expand) ──────────────────────── */
const gridEl=document.getElementById('grid');
const sideEl=document.querySelector('.side'), splitEl=document.getElementById('split');
const toggleBtn=document.getElementById('paneltoggle');
let panelOpen=false,workspacePane='properties';
function updateToggleIcon(){
  toggleBtn.textContent=L('inspector');
  toggleBtn.classList.toggle('on',panelOpen);
  toggleBtn.setAttribute('aria-expanded',String(panelOpen));
  toggleBtn.setAttribute('aria-controls','source-panel');
  toggleBtn.title=panelOpen?L('panel_hide'):L('panel_show');
}
function showWorkspacePane(pane){
  workspacePane=pane;
  for(const name of ['properties','source','nodes','issues']){
    const selected=name===pane,tab=document.getElementById(name+'-tab');
    tab.setAttribute('aria-selected',String(selected));tab.tabIndex=selected?0:-1;
    document.getElementById(name+'-content').hidden=!selected;
  }
  setPanel(true,true);
  if(pane==='nodes')refreshNodeList();
  if(pane==='issues')document.getElementById('issues-panel').open=true;
  renderPath();
  if(pane==='source'){paint(pinnedRange());const range=pinnedRange();if(range)scrollToLine(range[0]);}
}
function updateWorkspaceAvailability(){
  document.getElementById('add-node').disabled=!serverOK||workspaceAdding;
  document.getElementById('services-toggle').disabled=!serverOK||LANG!=='yaml';
  document.querySelector('[data-i18n="canvas_settings"]').disabled=!serverOK;
  refreshHistoryControls();
}
document.querySelector('.inspector-tabs').addEventListener('keydown',e=>{
  if(e.target.getAttribute('role')!=='tab'||!['ArrowLeft','ArrowRight','Home','End'].includes(e.key))return;
  e.preventDefault();
  const panes=['properties','source','nodes','issues'],index=panes.indexOf(workspacePane);
  const pane=panes[e.key==='Home'?0:e.key==='End'?3:(index+(e.key==='ArrowRight'?1:3))%4];
  showWorkspacePane(pane);document.getElementById(pane+'-tab').focus();
});
const exportMenu=document.getElementById('export-menu');
document.addEventListener('pointerdown',e=>{if(!exportMenu.contains(e.target))exportMenu.open=false;});
document.addEventListener('keydown',e=>{if(e.key==='Escape'&&exportMenu.open){e.preventDefault();e.stopPropagation();exportMenu.open=false;exportMenu.querySelector('summary').focus();}});
exportMenu.addEventListener('click',e=>{if(e.target.closest('button')&&!e.target.closest('button').disabled)exportMenu.open=false;});
const fileMenu=document.getElementById('file-menu');
document.addEventListener('pointerdown',e=>{if(!fileMenu.contains(e.target))fileMenu.open=false;});
document.addEventListener('keydown',e=>{if(e.key==='Escape'&&fileMenu.open){fileMenu.open=false;fileMenu.querySelector('summary').focus();}});
fileMenu.addEventListener('click',e=>{if(e.target.closest('button')&&!e.target.closest('button').disabled)fileMenu.open=false;});
function setPanel(open,save){
  panelOpen=open;
  if(!open&&sideEl.contains(document.activeElement))toggleBtn.focus();
  sideEl.inert=!open;
  sideEl.classList.toggle('collapsed',!open);
  splitEl.style.display=open?'':'none';
  gridEl.classList.toggle('collapsed',!open);
  updateToggleIcon();
  if(save){try{localStorage.setItem('isotopo-panel',open?'1':'0');}catch(_){}}
}
function togglePanel(){setPanel(!panelOpen,true);}
window.addEventListener('keydown',e=>{
  if((e.metaKey||e.ctrlKey)&&e.key==='e'){e.preventDefault();if(panelOpen&&workspacePane==='source')setPanel(false,true);else showWorkspacePane('source');}
});
(function(){
  let v=window.innerWidth>=1000?'1':'0';
  try{v=localStorage.getItem('isotopo-panel')??v;}catch(_){}
  setPanel(v==='1',false);
})();

/* ── editor pane drag-resize ────────────────────────────────────── */
function setPaneWidth(w){
  w=Math.min(Math.max(w,320),Math.max(360,window.innerWidth*0.7));
  sideEl.style.flex='0 0 '+w+'px';
  sideEl.style.maxWidth='none';
}
let paneDrag=null;
splitEl.addEventListener('mousedown',e=>{
  e.preventDefault();
  paneDrag={x:e.clientX,w:sideEl.getBoundingClientRect().width};
  splitEl.classList.add('active');
  document.body.style.cursor='col-resize';
  document.body.style.userSelect='none';
});
window.addEventListener('mousemove',e=>{
  if(!paneDrag)return;
  setPaneWidth(paneDrag.w-(e.clientX-paneDrag.x));
  renderPath();
});
window.addEventListener('mouseup',()=>{
  if(!paneDrag)return;
  paneDrag=null;
  splitEl.classList.remove('active');
  document.body.style.cursor='';
  document.body.style.userSelect='';
  try{localStorage.setItem('isotopo-pane',String(Math.round(sideEl.getBoundingClientRect().width)));}catch(_){}
});
try{
  const pw=parseInt(localStorage.getItem('isotopo-pane'),10);
  if(pw>0) setPaneWidth(pw);
}catch(_){}
async function copyPath(){
  const b=document.getElementById('cppath'), keep=b.innerHTML;
  try{
    await navigator.clipboard.writeText(PATH);
    b.innerHTML='<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"/></svg>';
    setTimeout(()=>{b.innerHTML=keep;},1200);
  }catch(_){}
}

/* ── #src= permalink decode (kept so older shared links still load) ─ */
async function pipeThrough(stream,bytes){
  const w=stream.writable.getWriter();
  w.write(bytes); w.close();
  const out=[];
  const rd=stream.readable.getReader();
  for(;;){const {done,value}=await rd.read(); if(done)break; out.push(value);}
  let n=0; out.forEach(c=>n+=c.length);
  const all=new Uint8Array(n); let o=0;
  out.forEach(c=>{all.set(c,o);o+=c.length;});
  return all;
}
async function inflateText(b64){
  const s2=atob(b64.replace(/-/g,'+').replace(/_/g,'/'));
  const bytes=new Uint8Array(s2.length);
  for(let i=0;i<s2.length;i++) bytes[i]=s2.charCodeAt(i);
  const out=await pipeThrough(new DecompressionStream('deflate-raw'),bytes);
  return new TextDecoder().decode(out);
}
try{
  // DEFAULT: show the disk version. If a divergent draft from a prior session
  // exists, keep it and offer one-click "restore" — don't auto-apply it (that
  // used to hide external file changes and read as "no change on reload").
  const d=drafts.read();
  if(d&&(DESIGN_MODE||d!==fileBinding.baseline.source)){ pendingDraft=d; const r=document.getElementById('restore'); if(r) r.hidden=false; }
}catch(_){}
/* a #src= permalink outranks the draft — explicit intent wins */
if(location.hash.indexOf('#src=')===0){
  inflateText(location.hash.slice(5)).then(t=>{
    srcEl.value=t; setDirty();
    buildMap(); paint(null);
    if(serverOK) rerender();
  }).catch(()=>{});
}
for(const id of ['projectexport','recompose','purpose-control']){const el=document.getElementById(id);if(el)el.hidden=!DESIGN_MODE;}
if(DESIGN_MODE){const browse=document.querySelector('[data-i18n="foot_browse"]');if(browse)browse.hidden=true;}
buildMap(); paint(null); wireHover(); wireDrag(); renderPath(); adaptStage();
// Keep smaller drawings at their native size. On first open only, make the
// entire project visible before the user begins panning or editing.
if(DESIGN_MODE)requestAnimationFrame(()=>{
  const drawing=zoomer.querySelector('svg')?.getBoundingClientRect();
  const box=viewport.getBoundingClientRect();
  if(drawing&&box.width>32&&box.height>32&&scale===1&&!panX&&!panY&&
    (drawing.width>box.width-32||drawing.height>box.height-32))fitView();
});
applyI18n();
probe().then(()=>{if(serverOK)rerender();});
if(location.protocol.startsWith('http')) setInterval(probe,5000);

if(DESIGN_MODE)document.getElementById("design-purpose").value=layoutState?.purpose||"overview";

// Service references stay versioned in YAML. The server binds and embeds
// assets as part of the same revision as the node edit.
(()=>{
 const by=id=>document.getElementById(id), panel=by('services'), toggle=by('services-toggle');
 const official=by('official-only'), q=by('services-query'), provider=by('services-provider'), category=by('services-category');
 const list=by('service-list'), status=by('services-status'), close=by('services-close');
 let generation=0, offset=0, timer, busy=false;
 const msg=(en,zh)=>UILANG==='zh'?zh:en;
 const recent=[], destination=by('services-target');
 let firstRender=true;
 document.addEventListener('studio-rendered',()=>{
   const empty=!!zoomer.querySelector('[data-empty-scene]');
   for(const btn of document.querySelectorAll('#export-options [data-i18n=exp_svg],#export-options [data-i18n=exp_png]'))btn.disabled=empty;
   if(firstRender&&!toggle.disabled){
     if(empty)show(true);
     else if(!zoomer.querySelector('svg')&&srcEl.value.includes('cloud://')){
       show(true);audit.open=true;
     }
   }
   if(audit.open&&!panel.hidden)checkAssets();
   if(!panel.hidden)targets();
   firstRender=false;
 });
 const failed=error=>{status.textContent=String(error.message||error);};
 async function readResponse(url,body,headers={'Content-Type':'application/json'}){
   const r=await studioRequest(url,{method:'POST',headers,body});
   if(!r.ok)throw Error(await r.text());
   return r.json();
 }
 const audit=by('service-audit'),auditResult=by('service-audit-result'),saveAudit=by('save-audit');
 let auditVersion=0;
 async function checkAssets(){
   const version=++auditVersion,source=srcEl.value;
   saveAudit.hidden=true;saveAudit.onclick=null;
   auditResult.textContent=msg('Checking…','检查中…');
   try{
     const response=await studioFetch('/api/service-audit',{method:'POST',body:source});
     if(!response.ok)throw Error(await response.text());
     const report=await response.json();
     if(version!==auditVersion||source!==srcEl.value)return;
     const problems=report.filter(r=>r.problem);
     const lines=[msg('Embedded icons','内嵌图标')+'  '+report.filter(r=>r.embedded&&!r.problem).length+' / '+report.length];
     for(const r of problems){
       lines.push(r.ref+' · '+r.owners.join(', '),r.problem==='pack not installed'?msg('Import the ZIP for ','导入对应版本的 ZIP 文件 ')+r.pack:r.recovery);
     }
     if(report.some(r=>!r.embedded&&!r.problem))lines.push(msg('Save a project with isotopo design before sharing.','请先用 isotopo design 生成可离线使用的项目。'));
     auditResult.textContent=lines.join('\n');
     saveAudit.hidden=false;
     saveAudit.onclick=()=>{if(source===srcEl.value)downloadBlob(new Blob([JSON.stringify(report,null,2)],{type:'application/json'}),'service-audit.json');};
   }catch(e){if(version===auditVersion&&!e.stale)auditResult.textContent=e.message;}
 }
 audit.ontoggle=()=>{if(audit.open&&!panel.hidden)checkAssets();};
 srcEl.addEventListener('input',()=>{auditVersion++;audit.open=false;saveAudit.hidden=true;});
 const groups=by('service-groups'),preset=by('group-preset'),groupID=by('group-id'),groupLabel=by('group-label');
 const layerList=by('scope-layers');
 let layerRequest=0;
 function populatePresets(packs){
   const last=preset.value;
   preset.replaceChildren(new Option(msg('Custom boundary','自定义边界'),''));
   for(const [pack,names] of Object.entries(packs||{})){
     const section=document.createElement('optgroup');
     section.label=pack;
     for(const label of names){
       const option=new Option(label,pack+'/'+label);
       section.append(option);
     }
     preset.append(section);
   }
   if([...preset.options].some(o=>o.value===last))preset.value=last;
 }
 preset.onchange=()=>{groupLabel.value=preset.value?preset.selectedOptions[0].text:'';};
 function newGroup(){
   const key=groupID.value.trim(),label=groupLabel.value.trim()||key;
   if(!key){groupID.focus();status.textContent=msg('Enter a unique ID.','请填写一个唯一的 ID。');return;}
   return {key,label};
 }
 function selectedMembers(){return selection.size?[...selection]:pinId?[pinId]:[];}
 function clearGroup(){
   groupID.value=groupLabel.value=preset.value='';
   setSelection([]);targets();
 }
 by('arrange-apply').onclick=async()=>{
   const action=by('arrangement').value;
   const ids=['scale','raise','lower','ungroup'].includes(action)&&pinId?[pinId]:selectedMembers();
   const group=action==='group'?newGroup():{key:ids[0]};
   if(!group)return;
   if(action==='scale'){if(!by('group-scale').reportValidity())return;group.scale=by('group-scale').valueAsNumber/100;}
   if(!ids.length){status.textContent=msg('Shift-click the services first.','请先按住 Shift 多选节点。');return;}
   if(await opCommit('arrange',{kind:'node',...group,ids,action}))clearGroup();
 };
 by('scope-add').onclick=async()=>{
   const group=newGroup();if(!group)return;
   const ids=selectedMembers();
   if(!ids.length){status.textContent=msg('Select members on the diagram.','请在图中选择成员。');return;}
   if(await opCommit('scope',{kind:'node',...group,ids,action:'create',color:by('scope-color').value}))clearGroup();
 };
 async function showLayers(){
   if(!groups.open||panel.hidden)return;
   const token=++layerRequest,source=srcEl.value;
   layerList.replaceChildren();
   try{
     const res=await studioFetch('/api/fields?kind=scopes&format=yaml',{method:'POST',body:source});
     if(!res.ok)throw Error(await res.text());
     const {scopes=[]}=await res.json();
     if(source!==srcEl.value||token!==layerRequest)return;
     for(const [index,s] of (scopes||[]).entries()){
       const row=document.createElement('div'),title=document.createElement('strong');
       row.dataset.scopeId=s.id;
       title.textContent=s.label+' · '+s.members.length;
       title.title=s.members.join(', ');
       title.style.setProperty('--scope-color',s.color||'#137c89');
       row.append(title);
       const bar=document.createElement('div');bar.className='service-filters';
       function button(action,label,disabled=false){
         const btn=document.createElement('button');
         btn.type='button';btn.textContent=label;btn.disabled=disabled;
         btn.dataset.action=action;btn.setAttribute('aria-label',label+' '+s.label);
         btn.onclick=async()=>{
           if(token!==layerRequest||source!==srcEl.value){showLayers();return;}
           if(action==='select'){setSelection(s.members);return;}
           const edit={kind:'node',key:s.id,action};
           if(action==='update'){
             edit.ids=selectedMembers();
             if(!edit.ids.length){status.textContent=msg('Select replacement members.','请先选择新的范围成员。');return;}
           }
           await opCommit('scope',edit);
         };
         bar.append(btn);
       }
       button('select',msg('Select','选中'));
       button('update',msg('Replace members','替换成员'));
       button(s.hidden?'show':'hide',s.hidden?msg('Show','显示'):msg('Hide','隐藏'));
       button('raise','↑',index===scopes.length-1);
       button('lower','↓',index===0);
       button('remove',msg('Delete','删除'));
       row.append(bar);layerList.prepend(row);
     }
   }catch(e){if(!e.stale&&token===layerRequest)failed(e);}
 }
 groups.ontoggle=showLayers;
 document.addEventListener('studio-rendered',showLayers);
 by('import-pack').onclick=()=>by('pack-file').click();
 by('pack-file').onchange=async e=>{
   const f=e.target.files[0];e.target.value='';if(!f)return;
   try{
     const headers={'Content-Type':'application/zip','X-Isotopo-Import':'pack'};
     const meta=await readResponse('/api/service-pack',f,headers);
     if(!confirm(msg('Install this pack locally?','将此素材包安装到本机？')+'\n'+meta.key+' · '+meta.count+'\n'+meta.source+'\n'+meta.license))return;
     const original=srcEl.value;
     await readResponse('/api/service-pack?install=1',f,headers);
     if(original===srcEl.value&&original.includes('cloud://'+meta.key+'/')){
       await rerender();
       if(audit.open)await checkAssets();
     }
     if(![...provider.options].some(o=>o.value===meta.key))provider.add(new Option(meta.key,meta.key));
     official.checked=!!meta.official;provider.value=meta.key;q.value=category.value='';offset=0;search();
   }catch(err){failed(err);}
 };
 // Keep only the last immutable snapshot in this tab. Never persist a
 // second copy of a project's embedded assets in browser storage.
 let clipboard=null;
 // The preview is a proposal against the exact source and layout on screen.
 // Closing it or selecting a different template invalidates in-flight work.
 const library=by('template-library'),templateQuery=by('template-query'),choices=by('template-list');
 const insert=by('template-apply'),picture=by('template-image'),notice=by('template-status'),summary=by('template-info');
 // The library ships English artwork. Localized terms are search aliases.
 const titles={
   'aws-dual-az':['AWS · Two availability zones','AWS · 双可用区'],
   'aws-events':['AWS · Queue and dead letters','AWS · 队列与失败处理'],
   'aws-accounts':['AWS · Cross-account logs','AWS · 跨账号日志归档'],
   'azure-web':['Azure · Web application','Azure · Web 应用'],
   'azure-hub':['Azure · Hub and spoke','Azure · 中心辐射网络'],
   'azure-recovery':['Azure · Regional recovery','Azure · 区域恢复'],
   'gcp-container':['Google Cloud · GKE application','Google Cloud · 容器应用'],
   'gcp-pipeline':['Google Cloud · Event pipeline','Google Cloud · 事件管道'],
   'gcp-regions':['Google Cloud · Two regions','Google Cloud · 双区域'],
   'alibaba-zones':['Alibaba Cloud · Two zones','阿里云 · 双可用区'],
   'cloudflare-origin':['Cloudflare · Origin routing','Cloudflare · 边缘回源'],
   'oci-vcn':['Oracle Cloud · VCN','甲骨文云 · 虚拟云网络'],
   'openstack-tenant':['OpenStack · Tenant network','OpenStack · 租户网络'],
   'multi-origin':['Cloudflare · AWS and Azure','Cloudflare · AWS 与 Azure 双源站'],
   'hybrid-network':['OpenStack · Azure VPN','OpenStack · Azure 混合网络']
 };
 const zoomTemplate=by('template-zoom');
 function zoomPreview(zoomed){
   picture.parentNode.classList.toggle('zoomed',zoomed);
   zoomTemplate.textContent=zoomed?msg('Fit','适应画面'):msg('Zoom in','放大');
   zoomTemplate.setAttribute('aria-pressed',String(zoomed));
   picture.parentNode.scrollTo(0,0);
 }
 zoomTemplate.onclick=()=>zoomPreview(zoomTemplate.getAttribute('aria-pressed')!=='true');
 picture.onclick=()=>zoomTemplate.click();
 let proposal=null,previewURL='',requestNumber=0;
 function resetTemplate(){
   requestNumber++;proposal=null;insert.disabled=true;picture.hidden=true;
   zoomPreview(false);zoomTemplate.disabled=true;picture.removeAttribute('src');
   if(previewURL)URL.revokeObjectURL(previewURL);
   previewURL='';summary.textContent='';
 }
 library.addEventListener('keydown',e=>e.stopPropagation());
 library.onclose=()=>{resetTemplate();busy=false;};
 by('template-cancel').onclick=()=>library.close();
 by('browse-templates').onclick=async()=>{
   if(busy||selectionSession&&!await selectionSession.flush())return;
   const source=srcEl.value,rev=designRevision,state=stateKey(),mode=VIEWMODE;
   const current=()=>source===srcEl.value&&rev===designRevision&&state===stateKey()&&mode===VIEWMODE;
   const stale=msg('The canvas changed. Close and reopen templates.','画布已变更，请关闭后重新打开模板库。');
   busy=true;resetTemplate();choices.replaceChildren();templateQuery.value='';
   by('template-title').textContent=msg('Cloud templates','云架构模板');
   by('template-cancel').textContent=msg('Cancel','取消');
   templateQuery.placeholder=msg('Provider, template or service','厂商、模板或服务名称');
   templateQuery.setAttribute('aria-label',templateQuery.placeholder);
   insert.textContent=msg('Insert template','插入模板');
   notice.textContent=msg('Loading templates…','正在读取模板…');
   library.showModal();
   const opened=requestNumber;
   let entries;
   try{
     const response=await studioRequest('/api/cloud-templates');
     if(!response.ok)throw Error(await response.text());
     entries=await response.json();
   }catch(e){if(opened===requestNumber)notice.textContent=e.message;return;}
   if(!library.open||opened!==requestNumber)return;
   async function preview(entry,btn){
     resetTemplate();
     const request=requestNumber,active=()=>library.open&&request===requestNumber;
     for(const item of choices.children)item.setAttribute('aria-pressed',String(item===btn));
     notice.textContent=msg('Rendering preview…','正在渲染预览…');
     try{
       const draft=await studioFetch('/api/cloud-templates?format=yaml&id='+encodeURIComponent(entry.id),{method:'POST',body:source});
       if(!draft.ok)throw Error(await draft.text());
       const result=await draft.json();
       if(!active())return;
       if(!current())throw Error(stale);
       const response=await studioFetch('/api/render?format=yaml'+projQS(),{method:'POST',body:result.source});
       if(!response.ok)throw Error(await response.text());
       const data=await response.json();
       if(!active())return;
       const error=data.issues?.find(i=>i.severity==='error');
       if(!data.svg||error)throw Error(error?.message||msg('Preview unavailable','无法生成预览'));
       previewURL=URL.createObjectURL(new Blob([data.svg],{type:'image/svg+xml'}));
       picture.alt=btn.textContent;picture.src=previewURL;
       await picture.decode();
       if(!active())return;
       if(!current())throw Error(stale);
       notice.textContent='';picture.hidden=false;zoomTemplate.disabled=false;
       summary.textContent=entry.id+'   ·   '+entry.services.length+msg(' services',' 个服务')+'   ·   '+entry.connections+msg(' connections',' 条连线');
       proposal={source:result.source,data};insert.disabled=false;
     }catch(e){if(active())notice.textContent=current()?e.message:stale;}
   }
   function filter(){
     resetTemplate();choices.replaceChildren();
     const terms=templateQuery.value.trim().toLowerCase().split(/\s+/);
     choices.scrollTop=0;
     for(const entry of entries){
       const [title,alias]=titles[entry.id]||[entry.id,''];
       const searchable=[entry.id,title,alias,...entry.services].join(' ').toLowerCase();
       if(!terms.every(t=>searchable.includes(t)))continue;
       const btn=document.createElement('button');
       btn.type='button';btn.textContent=title;btn.dataset.template=entry.id;
       btn.onclick=()=>preview(entry,btn);choices.append(btn);
     }
     if(choices.firstChild)choices.firstChild.click();
     else notice.textContent=msg('No matching templates.','没有匹配的模板。');
   }
   templateQuery.oninput=filter;
   insert.onclick=()=>{
     if(!proposal||!current()){resetTemplate();notice.textContent=stale;return;}
     acceptInsertion(proposal);library.close();show(false);
   };
   filter();
 };
 function acceptInsertion({source,data}){
   pushUndo();srcEl.value=source;setDirty(true);updateModel(data);persistDraft();
   zoomer.innerHTML=data.svg;buildMap();paint(pinnedRange());wireHover();wireDrag();adaptStage();markRendered();showIssues(data.issues||[]);targets();
 }
 const label=by('component-label');
 function keepGroup(component){
   clipboard=component;
   by('group-clipboard').hidden=!component;
   by('reuse-component').textContent=component?msg('Reuse · ','再次插入 · ')+(component.group.label||component.group.id):'';
 }
 by('clear-component').onclick=()=>keepGroup(null);
 by('reuse-component').onclick=()=>insertGroup(clipboard);
 by('ctxcomponent').onclick=async()=>{
   const group=ctxTarget?.key, source=srcEl.value;
   hideCtx();if(!group)return;
   try{
     const c=await readResponse('/api/component',JSON.stringify({source,group}));
     if(srcEl.value!==source)return;
     keepGroup(c);
     const url=URL.createObjectURL(new Blob([JSON.stringify(c,null,2)],{type:'application/json'}));
     const a=document.createElement('a');a.href=url;a.download=group+'.component.json';a.click();
     setTimeout(()=>URL.revokeObjectURL(url),1000);
   }catch(error){showIssues([{severity:'error',path:group,message:String(error.message||error)}]);}
 };
 by('insert-component').onclick=()=>by('component-file').click();
 by('component-file').onchange=async e=>{
   const f=e.target.files[0];e.target.value='';if(!f)return;
   await insertGroup(null,f);
 };
 async function insertGroup(snapshot,file){
   if(busy||selectionSession&&!await selectionSession.flush())return;
   const source=srcEl.value,rev=designRevision,state=stateKey(),projection=VIEWMODE,name=label.value.trim();
   const current=()=>source===srcEl.value&&rev===designRevision&&state===stateKey()&&projection===VIEWMODE&&name===label.value.trim();
   busy=true;
   try{
     if(file?.size>12*1024*1024)throw Error(msg('Component too large','组件过大'));
     const component=file?JSON.parse(await file.text()):snapshot;
     const result=await readResponse('/api/component',JSON.stringify({source,component,label:name}));
     const response=await studioFetch('/api/render?format=yaml'+projQS(),{method:'POST',body:result.source});
     if(!response.ok)throw Error(await response.text());
     const data=await response.json();
     if(!data.svg||data.issues?.some(i=>i.severity==='error'))throw Error(msg('Cannot render component','无法渲染组件'));
     if(!current())return;
     const title=msg('Insert group','插入分组');
     const lines=[component.group.id+' → '+result.ids[component.group.id]];
     for(const field of ['inputs','outputs']){
       if(component[field]?.length)lines.push((field==='inputs'?msg('Inputs','输入'):msg('Outputs','输出'))+'   '+component[field].join(', '));
     }
     const refs=Object.keys(component.assets||{});
     if(refs.length)lines.push(msg('Services','服务')+'   '+refs.join(', '));
     if(!await previewGroup(data.svg,title,lines,title))return;
     if(!current())return;
     keepGroup(component);label.value='';
     acceptInsertion({source:result.source,data});
   }catch(err){if(current())failed(err);}finally{busy=false;}
 }
 function targets(){
   destination.replaceChildren(new Option(msg('Add a new service','添加新服务'),''));
   const seen=new Set();
   for(const g of zoomer.querySelectorAll('g[data-part-id]')){
     const id=baseId(g);
     if(seen.has(id)||isContainerId(id))continue;
     seen.add(id);
     destination.add(new Option(msg('Replace icon · ','替换图标 · ')+id,id));
   }
 }
 async function choose(ref,id='',drop=null){
   if(busy)return;
   busy=true;
   try{
    if(await opCommit('service',{kind:'node',key:id,ref,drop})){
      const old=recent.indexOf(ref);if(old!==-1)recent.splice(old,1);
      recent.unshift(ref);recent.splice(6);targets();
      const bar=by('recent-services');
      bar.replaceChildren();
      bar.hidden=false;
      for(const key of recent){
        const btn=document.createElement('button');
        btn.type='button';btn.draggable=true;btn.title=key;
        btn.textContent=key.slice(8).replace(/@[^/]+\//,' / ');
        bind(btn,key);bar.appendChild(btn);
      }
      status.textContent=(id?msg('Replaced icon · ','已替换图标 · '):msg('Added · ','已添加 · '))+ref.split('/').pop();
    }
   }finally{busy=false;}
 }
 function bind(btn,ref){
   btn.addEventListener('click',()=>choose(ref,destination.value));
   btn.addEventListener('dragstart',e=>e.dataTransfer.setData('application/x-isotopo-service',ref));
 }
 function filterOptions(el,all,entries){
   const value=el.value;
   el.replaceChildren(new Option(all,''),...(entries||[]).map(key=>new Option(key,key)));
   if(entries?.includes(value))el.value=value;
 }
 async function search(){
   const version=++generation;
   const params=new URLSearchParams({official:official.checked?'1':'0',q:q.value.trim(),provider:provider.value.trim(),category:category.value.trim(),offset});
   try{
     const res=await studioRequest('/api/services?'+params.toString());
     if(!res.ok)throw Error(await res.text());
     const data=await res.json();
     if(version!==generation||panel.hidden)return;
     list.replaceChildren();
     filterOptions(provider,msg('All providers','全部厂商'),data.providers);
     filterOptions(category,msg('All categories','全部分类'),data.categories);
     populatePresets(data.boundaries);
     status.textContent=data.total+msg(' services',' 个服务')+(data.warnings?.length?' · '+data.warnings.join(' · '):'');
     if(official.checked&&!data.total&&!data.warnings?.length)status.textContent=msg('No verified matches. Import the original AWS, Azure, Entra or Google Cloud ZIP, or clear filters.','没有匹配的原厂图标。请导入 AWS、Azure、Entra 或 Google Cloud 原始 ZIP，或清空筛选。');
     by('services-prev').disabled=!offset;
     by('services-next').disabled=offset+data.matches.length>=data.total;
     for(const item of data.matches){
       const btn=document.createElement('button'), img=document.createElement('img'), name=document.createElement('strong'), meta=document.createElement('small');
       btn.type='button';btn.disabled=!item.portable;btn.draggable=item.portable;
       if(item.icon)img.src=item.icon;
       img.alt='';img.draggable=false;
       name.textContent=item.name;
       meta.textContent=item.official?msg('Verified','原厂已核验')+' · '+item.ref.slice(8).split('@')[0]:(recent.includes(item.ref)?'✓ ':'')+item.ref.slice(8).split('/')[0]+' · '+item.category;
       btn.title=item.ref+' · '+item.source+' · '+item.license;
       btn.append(img,name,meta);
       bind(btn,item.ref);
       list.appendChild(btn);
     }
   }catch(err){if(version===generation)status.textContent=String(err.message||err);}
 }
 function show(open){
   panel.hidden=!open;toggle.setAttribute('aria-expanded',String(open));
   if(!open){generation++;toggle.focus();return;}
   const labels=UILANG==='zh'?['多选成组','解组','对齐 X','对齐 Y','沿 X 分布','沿 Y 分布','缩放分组 %','底座上移','底座下移']:['Group selection','Ungroup pinned','Align X','Align Y','Distribute X','Distribute Y','Resize group %','Raise background','Lower background'];
   by('arrangement').replaceChildren(...['group','ungroup','align-x','align-y','distribute-x','distribute-y','scale','raise','lower'].map((v,i)=>new Option(labels[i],v)));
   by('arrangement').onchange=()=>{by('group-scale').hidden=by('arrangement').value!=='scale';};
   by('arrangement').onchange();
   groups.querySelector('summary').textContent=msg('Groups and scopes','分组与范围');
   by('group-hint').textContent=msg('Shift-click services. Group siblings or outline members across groups.','按住 Shift 点选服务。同级节点可成组，跨组节点可标记范围。');
   groupLabel.placeholder=msg('Label','显示名称');
   by('scope-add').textContent=msg('Outline selection','标记所选范围');
   showLayers();
   by('arrange-apply').textContent=msg('Apply','应用');
   audit.querySelector('summary').textContent=msg('Check offline icons','检查离线图标');
   saveAudit.textContent=msg('Save report','保存报告');
   if(audit.open)checkAssets();
   by('browse-templates').textContent=msg('Browse cloud templates →','浏览云架构模板 →');
   by('official-label').textContent=msg('Verified vendor icons only','仅显示已核验的原厂图标');
   by('import-pack').textContent=msg('Import ZIP','导入 ZIP');
   label.placeholder=msg('New group name (optional)','新分组名称（可选）');
   label.setAttribute('aria-label',label.placeholder);
   by('clear-component').setAttribute('aria-label',msg('Clear saved group','清除暂存分组'));
   keepGroup(clipboard);
   by('insert-component').textContent=msg('Insert group','插入分组');
   q.placeholder=msg('Search services or aliases','搜索服务名或别名');
   by('recent-services').setAttribute('aria-label',msg('Recently used','最近使用'));
   close.textContent=msg('Close','关闭');
   by('services-hint').textContent=msg('Click to add. Drag onto a manual canvas to place or onto a tile to replace the icon. Built-ins use generic symbols.','点击添加，拖到手动布局画布上定位，拖到节点上替换图标。内置目录使用通用符号。');
   targets();q.focus();search();
 }
 toggle.addEventListener('click',()=>show(panel.hidden));close.addEventListener('click',()=>show(false));
 panel.addEventListener('keydown',e=>{if(e.key==='Escape')show(false);e.stopPropagation();});
 for(const el of [q,provider,category,official])el.addEventListener('input',()=>{if(el===official)provider.value=category.value='';if(el===provider)category.value='';offset=0;generation++;clearTimeout(timer);timer=setTimeout(search,140);});
 by('services-prev').onclick=()=>{offset=Math.max(0,offset-12);search();};
 by('services-next').onclick=()=>{offset+=12;search();};
 const target=by('viewport'),type='application/x-isotopo-service';
 target.addEventListener('dragover',e=>{if(e.dataTransfer.types.includes(type))e.preventDefault();});
 target.addEventListener('drop',e=>{
   const ref=e.dataTransfer.getData(type);if(!ref)return;
   e.preventDefault();e.stopPropagation();
   const g=e.target.closest('g[data-part-id]');
   const id=g?baseId(g):'';
   if(id&&!isContainerId(id)){choose(ref,id);return;}
   if(DESIGN_MODE){status.textContent=msg('Click the service to add it with automatic layout.','自动布局工程请点击服务添加。');return;}
   if(!zoomer.querySelector('svg')?.getScreenCTM())return;
   const [x,y]=clientToSvgUser(e.clientX,e.clientY), [tx,ty]=sceneOrigin();
   const [centerX,centerY]=screenToWorldDelta(x-tx,y-ty);
   choose(ref,'',{centerX,centerY,parent:id,view:isTopView()?'top':'iso'});
 });
})();

// Only a Studio served from a local file has an account preference endpoint.
(function privacySettings(){
  if (!diskRevision || location.protocol !== 'http:') return;
  const item = name => document.getElementById('privacy-'+name);
  const dialog = item('dialog'), toggle = item('share'), notice = item('notice');
  let request = 0;
  async function sync(action) {
    const current = ++request;
    toggle.disabled = true;
    item('status').textContent = L('privacy_wait');
    try {
      const response = await fetch('/api/privacy', {
        method:'POST', mode:'same-origin', headers:{'X-Isotopo-Privacy':action}
      });
      if (!response.ok) throw new Error();
      const pref = await response.json();
      if (current !== request) return;
      toggle.checked = pref.enabled;
      toggle.disabled = Boolean(pref.blocked && !pref.enabled);
      item('status').textContent = pref.blocked ? L('privacy_block')+' '+pref.blocked : L(pref.enabled?'privacy_on':'privacy_off');
      if (action === 'open' && pref.first) notice.hidden = false;
      if (action === 'disable' && !pref.enabled && !notice.hidden) {
        item('disable').hidden = true;
        const text = notice.querySelector('span');
        text.dataset.i18n = 'privacy_off';
        text.textContent = L('privacy_off');
        return;
      }
      if (!pref.enabled || pref.blocked) notice.hidden = true;
    } catch {
      if (current === request) item('status').textContent = L('privacy_error');
    }
  }
  function show(){
    item('policy').href='https://iso-topology.beauty/'+(UILANG==='zh'?'zh/':'')+'privacy';
    notice.hidden = true;
    dialog.showModal();
    sync('status');
  }
  dialog.addEventListener('keydown', event => event.stopPropagation());
  item('open').hidden = false;
  item('open').onclick = show;
  item('disable').onclick = async () => {
    item('disable').disabled = true;
    await sync('disable');
    item('disable').disabled = false;
    if (!notice.hidden && !item('disable').hidden) show();
  };
  item('dismiss').onclick = () => {notice.hidden=true;};
  toggle.onchange = () => sync(toggle.checked?'enable':'disable');
  sync('open');
})();

// Keep the original obligations separate from the editable diagram. An old
// response can never authorize a repair against a newer editor snapshot.
if(projectRequirements){
 const badge=document.getElementById('requirement-status'),panel=document.getElementById('requirement-review');
 const list=document.getElementById('requirement-list'),apply=document.getElementById('requirement-apply');
 const zh=()=>UILANG==='zh',graph=projectRequirements.graph;
 let seq=0,shown=null;
 const unchanged=()=>shown&&shown.source===srcEl.value&&shown.state===stateKey()&&shown.lang===UILANG&&designIsCurrent();
 const invalidate=()=>{
  seq++;shown=null;badge.hidden=true;apply.hidden=true;apply.onclick=null;
  if(panel.open)panel.close();
 };
 badge.onclick=()=>{if(designIsCurrent())panel.showModal()};
 srcEl.addEventListener('input',invalidate);
 document.addEventListener('studio-rendering',()=>{if(!unchanged())invalidate()});
 document.addEventListener('studio-rendered',async()=>{
  if(unchanged())return;
  invalidate();
  if(!designIsCurrent())return;
  const job=seq,source=srcEl.value,state=stateKey();
  const current=()=>job===seq&&srcEl.value===source&&stateKey()===state&&designIsCurrent();
  try{
   const response=await studioFetch('/api/requirements',{method:'POST',headers:{'X-Requirements':projectRequirements.digest},body:source});
   if(!response.ok)throw Error(await response.text());
   const {report,origins,added,source:patch}=await response.json();
   if(!current())return;
   shown={source,state,lang:UILANG};
   const issues=report.problems||[],count=report.matched+'/'+report.required;
   badge.hidden=false;badge.dataset.blocked=String(issues.length>0);
   badge.textContent=issues.length?(zh()?'核对需求 · ':'Review links · ')+issues.length:(zh()?'连接 ':'Links ')+count;
   const general=document.getElementById('review-status');
   if(general.textContent==='No issues'||general.textContent==='无问题')general.textContent=zh()?'渲染正常':'Render OK';
   document.getElementById('requirement-title').textContent=zh()?'需求核对':'Project requirements';
   const scope=projectRequirements.history==='unknown'?(zh()?' · 早期需求未知':' · Earlier requirements unknown'):'';
   document.getElementById('requirement-summary').textContent=(zh()?count+' 条必需直连已匹配':count+' required links matched')+scope;
   list.replaceChildren();
   const row=(text,id,status)=>{
    const item=document.createElement(id?'button':'p');
    item.textContent=text;item.dataset.state=status;
    if(id)item.onclick=()=>{panel.close();focusObject({kind:'node',key:id})};
    list.append(item);
   };
   const describe={
    reversed_edge:zh()?'方向相反':'Reversed link',wrong_action:zh()?'动作标签不同':'Different action',
    wrong_parent:zh()?'分组不同':'Different group',bypass:zh()?'绕过必经节点':'Bypass',
    relay_without_output:zh()?'请确认中继是否为终点':'Check relay',missing_node:zh()?'找不到节点':'Missing node',
    missing_edge:zh()?'缺少连线':'Missing link'
   };
   for(const issue of issues.concat(report.notices||[])){
    if(issue.code==='missing_edge'&&added?.length)continue;
    row((describe[issue.code]||issue.code.replaceAll('_',' '))+' · '+issue.detail,report.bindings[issue.item],'problem');
   }
   if(added?.length){
    const hint=document.createElement('p');
    hint.textContent=zh()?'将补齐以下连接，保留原图。可撤销。':'Only the highlighted links will be added. You can undo this edit.';
    list.append(hint);
   }
   const names=new Map(graph.nodes.map(n=>[n.id,n.label||n.id]));
   (graph.edges||[]).forEach((link,i)=>{
    const plus=added?.includes(i),ok=report.instances[i]>=0;
    const provenance={brief:zh()?'原文':'Brief',inventory:zh()?'清单':'Inventory',parent:zh()?'沿用':'Prior'};
    const path=(names.get(link.from)||link.from)+' → '+(names.get(link.to)||link.to);
    row((plus?'+ ':ok?'✓ ':'')+path+(link.label?' · '+link.label:'')+(link.kind?' ('+link.kind+')':''),report.bindings[link.from],plus?'new':ok?'matched':'other');
    if(origins?.[i]){
     const tag=document.createElement('small');
     tag.textContent=provenance[origins[i].source];list.lastChild.append(tag);
    }
   });
   if(patch&&added?.length){
    apply.hidden=false;
    apply.textContent=zh()?'补齐 '+added.length+' 条连线':'Restore '+added.length+(added.length===1?' link':' links');
    apply.onclick=async()=>{
     if(!current()||(selectionSession&&!await selectionSession.flush())||!current())return;
     panel.close();pushUndo();applyHistory({source:patch,layout_state:layoutState});
    };
   }
  }catch(err){if(current()&&!err.stale)showIssues([{severity:'error',path:'$',message:String(err)}]);}
 });
}
