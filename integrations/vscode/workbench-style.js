function css(root, content) {
  const sheet = document.createElement('style')
  sheet.textContent = content
  root.append(sheet)
}
export function decorate(editor, diff) {
  css(
    document.head,
    `
    body{padding:0 14px;--line:color-mix(in srgb,currentColor 16%,transparent);--soft:var(--vscode-descriptionForeground)}
    header{padding:9px 0;gap:5px;border-color:var(--line)}
    header strong{font-size:12px;font-weight:400}button{display:inline-flex;align-items:center;justify-content:center;gap:6px;min-height:32px}
    #home{font-weight:600;padding-left:1px}#home img{flex:none}#state{color:var(--soft);font-size:12px;margin:0 6px}
    #state.dirty::before{display:inline-block;content:"";width:6px;height:6px;border-radius:50%;background:var(--iso-brand);margin:0 6px 1px 0}
    #compare::before{display:none}
    #actions{inset:44px 14px auto auto}
    .primary{background:var(--iso-brand);color:var(--iso-on-brand);font-weight:520;padding-inline:14px}
    .primary:enabled:hover{background:var(--iso-hover)}
    dialog,#rename,#prompt{background:var(--vscode-editorWidget-background);color:var(--vscode-foreground);box-shadow:0 6px 22px var(--vscode-widget-shadow);border:1px solid var(--line)}
    #prompt{max-width:520px;line-height:1.55;position:absolute;right:12px;left:auto;top:54px;padding:16px;z-index:4}
    dialog{padding:20px;max-width:80vw}dialog p{margin:0 0 16px;font-size:15px}dialog::backdrop{background:#11182744}
    #rename{position:fixed;display:flex;gap:4px;padding:6px;z-index:5;max-width:calc(100vw - 32px)}
    #rename button:last-child{font-size:20px;padding:3px 8px}
    #rename input{font:inherit;font-size:15px;padding:5px 8px;background:var(--vscode-input-background);color:var(--vscode-input-foreground);border:1px solid var(--iso-focus);outline:none;min-width:0}
    #summary{line-height:1.55;padding:14px 10px 0}#summary b{display:block;font-size:16px;font-weight:560}
    #summary span,body>pre{color:var(--soft);font-size:13px}
    body>pre:not(:empty){margin:5px 10px 10px;line-height:1.4}
    @media(max-width:885px){header strong{display:none}#state{margin-right:auto}body{padding:0 8px}}
    @media(max-width:675px){header{gap:3px;padding:6px 0}#state{font-size:12px}button{padding:5px 7px}
     #saveProject{order:0}#options,#compare,#source,#agent{order:2}#compare{margin-right:auto}
     header:after{content:"";order:1;flex-basis:100%;height:0}#actions{top:74px}#prompt{top:82px;left:12px}}
    @media(max-width:420px){#compare::before{display:none}#source,#agent,#compare,#options{padding-inline:4px}}
    @media(max-width:370px){button{font-size:12px}#state{margin-left:0}.primary{padding:5px 8px}}
  `,
  )
  css(
    editor.shadowRoot,
    `
    main,main.idle{display:block}
    :host([renaming]) aside{display:none}
    :host([renaming]) main:after{content:"Enter to apply · Esc to cancel";display:block;padding:12px 0;color:var(--vscode-descriptionForeground)}
    main.idle aside,main aside{display:flex;gap:12px;align-items:center;padding:12px 2px;flex-wrap:wrap;border:0}
    main.idle form{width:230px;max-width:100%}form{flex:1;min-width:0}
    main.idle form{flex:none;order:-1}
    .guide{flex:1;min-width:145px;color:var(--vscode-descriptionForeground)}
    /* Reuse the inspector row when picking an endpoint. Appending a new row can
       produce a scrollbar, cross a container breakpoint and move both targets. */
    main:not(.idle) .guide{color:var(--iso-brand);overflow-wrap:anywhere}
    main:not(.idle) .guide:not([hidden])+form{order:-1;flex:0 1 235px}
    main:not(.idle) .guide:not([hidden])+form .fields{display:none}
    @container(max-width:580px){main:not(.idle) .guide:not([hidden])+form{flex-basis:100%}}
    .fields,.commands,fieldset{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
    fieldset{padding:0;align-items:end}.picker{flex:1;min-width:155px;max-width:255px}
    .fields{margin:0;align-items:end;flex:4;min-width:320px}
    .fields>label{flex:1;min-width:100px}.ports{grid-template-columns:repeat(2,minmax(0,1fr));flex:2;min-width:155px}
    label input,label select,.picker select{background:var(--vscode-input-background);color:var(--vscode-input-foreground);font-size:13px;min-height:32px}
    .movement{position:relative}
    .movement[open]{flex-basis:100%;order:4;display:grid}
    .commands{gap:2px}.commands button{display:flex;align-items:center;gap:6px;border:0;padding-inline:7px}
    .commands button[hidden]{display:none}
    .symbol{height:16px;width:16px;fill:none;stroke:currentColor;stroke-width:1.6;stroke-linejoin:round}
    .advice{display:none}.checks{flex-basis:100%;margin:0}
    .actions:not([hidden])~.commands{display:none}
    main:is(.idle,:not(.idle)) iso-diagram[data-projection]{--iso-height:clamp(182px,min(100vh - 198px,87cqw),960px)}
    @container(max-width:940px){.picker{max-width:none}.fields{flex-basis:100%}
      main:is(.idle,:not(.idle)) iso-diagram[data-projection]{--iso-height:clamp(172px,min(100vh - 258px,95cqw),800px)}
      .movement{order:5}}
    @container(max-width:580px){main.idle form{order:0;width:100%}main.idle aside,main aside{gap:10px;padding:10px 0}
     .fields{min-width:0;flex-basis:100%}.picker{flex-basis:100%}.movement{width:100%}
     .ports{flex-basis:100%}main:is(.idle,:not(.idle)) iso-diagram[data-projection]{--iso-height:clamp(140px,min(100vh - 402px,83cqw),460px)}
     .picker select,.fields input,.fields select{margin-top:2px}.actions{gap:1px}.commands button{padding:5px}}
  `,
  )
  css(
    editor.viewer.shadowRoot,
    `
    header,.tools{display:flex;align-items:center;gap:3px}
    header{padding:8px 0;gap:14px}
    .tools{margin:auto}.zoom{margin-left:0}button{padding:5px 9px}
    #undo,#redo{padding:5px 7px}#undo{margin-left:10px}
    button:disabled{opacity:.45;cursor:default}
    main,main *{user-select:none;-webkit-user-drag:none}
    button[aria-pressed=true]{color:var(--iso-brand)}
    svg rect{stroke:var(--ink-on-paper);fill:#00967a0c}
    polygon:hover{fill:#00967a1e}
    .guide-wire{stroke:var(--ink-on-paper);stroke-width:2;vector-effect:non-scaling-stroke;stroke-dasharray:6 4;pointer-events:none}
    .connecting polygon{cursor:crosshair}
    .connecting polygon:hover{fill:#00967a44;stroke:var(--ink-on-paper);stroke-width:3px}
    .wire-hit:hover,.wire-hit.active{stroke:color-mix(in srgb,var(--ink-on-paper) 35%,transparent)}
    @container(max-width:650px){header{gap:2px;justify-content:space-between;padding:4px 0}.tools{order:3;width:100%;justify-content:start}
      #undo{margin-left:auto}button{padding:5px 7px}}
    @container(max-width:300px){#undo,#redo{padding:3px}.tools .symbol{width:14px}.tools button{font-size:12px}.tools{flex-wrap:wrap}}
    @container(max-width:340px){.zoom button{min-width:24px}.views button{padding:3px}.tools button{padding:3px 5px}}
  `,
  )
  css(
    diff.shadowRoot,
    `
    :host{--iso-diff-height:clamp(135px,min(100vh - 398px,78cqw),620px)}
    button:focus-visible,select:focus-visible{outline-color:var(--iso-focus)}
    nav,header,.title,footer{padding:6px 10px}header strong{display:none}
    header select{margin-right:auto}button,select{padding:4px 7px;min-height:31px}
    @container(max-width:545px){.title{padding:3px 8px}header,nav,footer{gap:3px;padding:5px 0}
      article iso-diagram{--iso-height:clamp(90px,min(100vh / 2 - 187px,58cqw),270px)}
      nav [role=status]{order:3;flex-basis:100%}header select,nav select{max-width:40%}li button{padding:6px}}
  `,
  )
}
