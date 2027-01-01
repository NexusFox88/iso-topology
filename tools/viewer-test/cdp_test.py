#!/usr/bin/env python3
"""Real-browser regression suite for the Studio page (topology.html +
`isotopo serve`). Drives headless Chrome over CDP — no JS toolchain, just
Chrome and `pip install websocket-client`.

Covers the live surface end to end: source↔canvas mapping (hover/pin),
zoom/pan, edit→auto-rerender (in-browser copy), issues panel, dirty/draft,
exports, AND the direct-manipulation layer added later — node-drag commit,
edge waypoint drag, the right-click "Edit details" modal (node/edge/canvas),
delete/duplicate ops, undo/redo, plus static-file degradation.

Run from the repo root:  python3 tools/viewer-test/cdp_test.py
Not part of `go test` (needs Chrome); run it whenever studio/* or
cmd/isotopo's serve handlers change.
"""
import json, subprocess, time, urllib.request, websocket, tempfile, sys, os, shutil, atexit, socket

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
os.chdir(REPO)
# Own every temporary resource and child process. Concurrent runs must never
# kill a developer's server or attach to a stale browser on a fixed port.
workspace = tempfile.TemporaryDirectory(prefix="isotopo-viewer-test-")
atexit.register(workspace.cleanup)
children = []

def cleanup_children():
    for child in reversed(children):
        if child.poll() is None:
            child.terminate()
        try:
            child.wait(timeout=5)
        except subprocess.TimeoutExpired:
            child.kill()
            child.wait()

atexit.register(cleanup_children)

def launch(*args, **kwargs):
    child = subprocess.Popen(*args, **kwargs)
    children.append(child)
    return child

ports = set()
def unused_port():
    while True:
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", 0))
            port = sock.getsockname()[1]
        if port not in ports:
            ports.add(port)
            return port

serve_port, chrome_port, static_chrome_port = [unused_port() for _ in range(3)]
BIN = os.path.join(workspace.name, "isotopo")
subprocess.run(["go", "build", "-o", BIN, "./cmd/isotopo"], check=True)
# Serve a disposable copy: current Studio autosaves accepted edits.
fixture_dir = tempfile.mkdtemp(prefix="source-", dir=workspace.name)
fixture_path = os.path.join(fixture_dir, "input.yaml")
shutil.copyfile("samples/topology/ai-platform/input.yaml", fixture_path)
atexit.register(shutil.rmtree, fixture_dir, ignore_errors=True)
serve = launch([BIN, "serve", fixture_path],
    env={**os.environ, "ISOTOPO_PORT": str(serve_port)}, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
for attempt in range(100):
    try:
        with urllib.request.urlopen(f"http://localhost:{serve_port}/api/ping", timeout=1):
            break
    except OSError:
        if serve.poll() is not None:
            raise RuntimeError(f"Studio server exited with {serve.returncode}")
        time.sleep(.1)
else:
    raise RuntimeError("Studio server did not become ready")
CHROME = os.environ.get("CHROME_PATH") or next(
    (path for name in ("google-chrome", "chromium", "chromium-browser", "chrome")
     if (path := shutil.which(name))), None)
if not CHROME and os.path.isfile("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"):
    CHROME = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
if not CHROME:
    raise RuntimeError("Install Chrome/Chromium or set CHROME_PATH for Studio tests")
chrome_flags = ["--no-sandbox", "--disable-dev-shm-usage"] if os.environ.get("CI") else []
tmp = tempfile.mkdtemp(prefix="chrome-", dir=workspace.name)
chrome_log = tempfile.TemporaryFile(mode="w+")
proc = launch([CHROME, *chrome_flags, "--headless=new", f"--remote-debugging-port={chrome_port}", "--remote-allow-origins=*",
    "--window-size=1400,900",
    f"--user-data-dir={tmp}", "--no-first-run", "--disable-gpu", f"http://localhost:{serve_port}/"],
    stdout=chrome_log, stderr=chrome_log)
for attempt in range(40):
    try:
        targets = json.load(urllib.request.urlopen(f"http://127.0.0.1:{chrome_port}/json", timeout=1))
        if any(t["type"] == "page" for t in targets):
            break
    except Exception:
        pass
    if proc.poll() is not None:
        chrome_log.seek(0)
        raise RuntimeError(f"Chrome exited with {proc.returncode}: {chrome_log.read()}")
    time.sleep(.5)
else:
    raise RuntimeError("Chrome debug endpoint did not become ready in 20 seconds")
page = [t for t in targets if t["type"] == "page"][0]
ws = websocket.create_connection(page["webSocketDebuggerUrl"], timeout=20)
mid = 0
def ev(expr, timeout=20):
    global mid; mid += 1
    ws.send(json.dumps({"id": mid, "method": "Runtime.evaluate",
        "params": {"expression": expr, "returnByValue": True, "awaitPromise": True}}))
    while True:
        m = json.loads(ws.recv())
        if m.get("id") == mid:
            r = m["result"].get("result", {})
            return r["value"] if "value" in r else r.get("description")

def cdp(method, params=None):
    global mid; mid += 1
    ws.send(json.dumps({"id": mid, "method": method, "params": params or {}}))
    while True:
        m = json.loads(ws.recv())
        if m.get("id") == mid:
            return m

cdp("Emulation.setDeviceMetricsOverride",
    {"width": 1400, "height": 900, "deviceScaleFactor": 1, "mobile": False})

results = []
def check(name, val, expect=True):
    try:
        ok = (val == expect) if not callable(expect) else expect(val)
    except Exception:
        ok = False
    results.append((name, ok, val))

def J(v):  # parse a JSON string result, tolerant
    try:
        return json.loads(v)
    except Exception:
        return None

time.sleep(1.6)  # let probe() + first render settle

# ── status & header ──────────────────────────────────────────────────────
# One consolidated status: "Rendered HH:MM:SS" when live (no more "Live" pill).
check("status-rendered", ev("document.getElementById('live').textContent"),
      lambda v: "render" in str(v).lower())
check("render-btn-enabled", ev("!document.getElementById('render').disabled"))
check("studio-badge", ev("document.querySelector('header .studio').textContent"),
      lambda v: "studio" in str(v).lower())
check("export-trio", ev("[...document.querySelectorAll('.exportctl button')].map(b=>b.textContent).join('|')"),
      lambda v: "SVG" in v and "PNG" in v and "Source" in v)
check("no-share-or-copy-toolbar",
      ev("!document.getElementById('share') && !document.getElementById('copybtn')"))

# Workspace navigation must not obscure the canvas or strand hidden keyboard controls.
check("workspace-docked-inspector", ev("""(()=>{setPanel(true,false);const rail=sideEl.getBoundingClientRect(),canvas=document.getElementById('stage').getBoundingClientRect();return rail.left>=canvas.right&&getComputedStyle(selectionEditor).position==='static';})()"""))
check("workspace-source-tab-keyboard", ev("""(()=>{showWorkspacePane('properties');const tab=document.getElementById('properties-tab');tab.focus();tab.dispatchEvent(new KeyboardEvent('keydown',{key:'ArrowRight',bubbles:true}));return !document.getElementById('source-content').hidden&&document.getElementById('source-tab')===document.activeElement&&document.getElementById('properties-tab').tabIndex===-1;})()"""))
check("workspace-collapse-inert", ev("""(()=>{setPanel(false,false);const ok=sideEl.inert&&document.getElementById('viewtoggle').getBoundingClientRect().width>0;showWorkspacePane('properties');return ok&&!sideEl.inert;})()"""))
check("workspace-diagnostics-disclosure", ev("""(()=>{const p=document.getElementById('issues-panel');p.open=false;showIssues([{severity:'warning',path:'parts[0]',message:'review fixture'}]);const quiet=!p.hidden&&!p.open;setPanel(false,false);showIssues([{severity:'error',path:'parts[0]',message:'error fixture'}]);const surfaced=p.open&&panelOpen;document.querySelector('#issues button').click();const sourceVisible=!document.getElementById('source-content').hidden;showIssues([]);showWorkspacePane('properties');return quiet&&surfaced&&sourceVisible&&p.hidden;})()"""))
check("workspace-language-keeps-source", ev("""(()=>{const before=srcEl.value;showIssues([{severity:'warning',path:'parts[0]',message:'fixture'}]);const lang=UILANG;toggleLang();const translated=document.getElementById('issues-summary').textContent.includes(UILANG==='zh'?'检查结果':'Review');toggleLang();showIssues([]);return translated&&UILANG===lang&&srcEl.value===before;})()"""))
check("workspace-export-dismiss", ev("""(()=>{const menu=document.getElementById('export-menu');menu.open=true;document.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true}));return !menu.open&&document.activeElement===menu.querySelector('summary');})()"""))
check("workspace-add-select-undo", ev("""(async()=>{const before=srcEl.value;await addWorkspaceNode();const id=pinId;const added=id&&window.interactionModel.some(p=>p.id===id)&&!document.getElementById('undo').disabled;document.getElementById('undo').click();for(let i=0;i<100&&window.interactionModel.some(p=>p.id===id);i++)await new Promise(r=>setTimeout(r,25));return !!added&&srcEl.value===before&&!window.interactionModel.some(p=>p.id===id)&&pinId===null&&!document.getElementById('redo').disabled;})()"""))

check("view-choice-visible-and-source-preserving", ev("""(async()=>{
 const source=srcEl.value,iso=document.getElementById('viewtoggle'),top=document.getElementById('view-top');
 const visible=iso.closest('.commandbar')&&top.closest('.commandbar')&&iso.getBoundingClientRect().width>0&&top.getBoundingClientRect().width>0;
 await setView('top');const plan=isTopView()&&VIEWMODE==='top'&&top.getAttribute('aria-pressed')==='true'&&iso.getAttribute('aria-pressed')==='false';
 const version=renderVersion;await setView('top');const noOp=renderVersion===version;
 await setView('iso');return !!visible&&plan&&noOp&&!isTopView()&&getComputedStyle(iso).backgroundColor!==getComputedStyle(top).backgroundColor&&iso.getAttribute('aria-pressed')==='true'&&srcEl.value===source;
})()"""))

check("view-choice-latest-intent-during-field-commit", ev("""(async()=>{
 await setView('iso');const original=selectionSession,version=renderVersion;let release;
 const waiting=new Promise(r=>release=r);selectionSession={flush:()=>waiting};
 try{const earlier=setView('top');await setView('iso');release(true);await earlier;return VIEWMODE==='iso'&&renderVersion===version&&document.getElementById('viewtoggle').getAttribute('aria-pressed')==='true';}
 finally{selectionSession=original;}
})()"""))

# ── source ↔ canvas mapping ────────────────────────────────────────────────
check("syntax-tokens", ev("""
(()=>JSON.stringify({
  keys: document.querySelectorAll('#hl .tk-k').length>10,
  strings: document.querySelectorAll('#hl .tk-s').length>0,
  taTransparent: getComputedStyle(document.getElementById('src')).color==='rgba(0, 0, 0, 0)'}))()
"""), lambda v: J(v) == {"keys": True, "strings": True, "taTransparent": True})

check("hover-highlight", ev("""
(()=>{const g=document.querySelector('g[data-part-id="gpu_pool"]');
g.dispatchEvent(new Event('mouseenter'));
const hits=[...document.querySelectorAll('#hl .hit')].map(d=>d.textContent).join('\\n');
const glow=g.classList.contains('hi');
g.dispatchEvent(new Event('mouseleave'));
return JSON.stringify({hasHits:hits.length>0, mentionsId:hits.includes('gpu_pool'), glow,
  cleared:document.querySelectorAll('#hl .hit').length===0});})()
"""), lambda v: J(v) == {"hasHits": True, "mentionsId": True, "glow": True, "cleared": True})

check("pin-select", ev("""
(()=>{const g=document.querySelector('g[data-part-id="gpu_pool"]');
g.dispatchEvent(new MouseEvent('click',{bubbles:true})); g.dispatchEvent(new Event('mouseleave'));
const pinned=document.querySelectorAll('#hl .hit').length>0 && g.classList.contains('hi');
document.getElementById('viewport').dispatchEvent(new MouseEvent('click',{bubbles:true}));
return JSON.stringify({pinned, cleared:document.querySelectorAll('#hl .hit').length===0});})()
"""), lambda v: J(v) == {"pinned": True, "cleared": True})

# edge hover highlights the connector's source lines
check("edge-hover-source", ev("""
(()=>{const p=document.querySelector('path[data-connector]'); if(!p) return "noedge";
p.dispatchEvent(new Event('mouseenter'));
const hit=document.querySelectorAll('#hl .hit').length>0;
p.dispatchEvent(new Event('mouseleave'));
return hit;})()
"""))

# ── zoom / pan ─────────────────────────────────────────────────────────────
check("wheel-zoom", ev("""
(()=>{const vp=document.getElementById('viewport');
const b=document.getElementById('zoomer').style.transform;
vp.dispatchEvent(new WheelEvent('wheel',{deltaY:-120,clientX:300,clientY:300,bubbles:true,cancelable:true}));
return document.getElementById('zoomer').style.transform!==b;})()
"""))
check("zoom-ui", ev("""
(()=>{const t0=document.getElementById('zoomer').style.transform;
document.getElementById('zfit').click();
return JSON.stringify({pct:/%$/.test(document.getElementById('zpct').textContent),
  changed:document.getElementById('zoomer').style.transform!==t0});})()
"""), lambda v: J(v) == {"pct": True, "changed": True})

# Native press/release is essential: a synthetic click alone missed the SVG
# replacement that swallowed selection at the end of a no-move edge gesture.
ev("(async()=>{setPanel(false,false);sideEl.getBoundingClientRect();await Promise.all(sideEl.getAnimations().map(a=>a.finished));fitView();window._selectionBaseline=srcEl.value;})()")
point = ev("""(()=>{const g=document.querySelector('g[data-part-id="gpu_pool"]'),r=g.getBoundingClientRect();return {x:r.x+r.width/2,y:r.y+r.height/2};})()""")
for kind in ['mouseMoved','mousePressed','mouseReleased']:
    cdp('Input.dispatchMouseEvent', {'type':kind, **point, 'button':'left' if kind!='mouseMoved' else 'none', 'clickCount':1})
check("selected-node-properties", ev("""(async()=>{
 for(let i=0;i<80&&!document.querySelector('#selection-editor input[name="geom.w"]');i++)await new Promise(r=>setTimeout(r,25));
 const input=document.querySelector('#selection-editor input[name="geom.w"]');if(!input)return false;
 window._selectionWidth=window.interactionModel.find(p=>p.id==='gpu_pool').w;
 input.value=String(window._selectionWidth+20.25);
 document.querySelector('#selection-editor input[name="offset.wz"]').value='24.5';
 document.querySelector('#selection-editor form').requestSubmit();
 for(let i=0;i<100&&window.interactionModel.find(p=>p.id==='gpu_pool').w!==window._selectionWidth+20.25;i++)await new Promise(r=>setTimeout(r,25));
 const p=window.interactionModel.find(p=>p.id==='gpu_pool');return p.w===window._selectionWidth+20.25&&p.z===24.5;
})()"""))
check("selected-node-undo", ev("""(async()=>{undo();for(let i=0;i<100&&window.interactionModel.find(p=>p.id==='gpu_pool').w!==window._selectionWidth;i++)await new Promise(r=>setTimeout(r,25));return srcEl.value===window._selectionBaseline&&window.interactionModel.find(p=>p.id==='gpu_pool').w===window._selectionWidth;})()"""))
check("selection-edit-preserves-new-input", ev("""(async()=>{
 while(syncing)await new Promise(r=>setTimeout(r,20));
 for(let i=0;i<80&&!document.querySelector('#selection-editor input[name="geom.w"]');i++)await new Promise(r=>setTimeout(r,25));
 const form=document.querySelector('#selection-editor form');if(!form)return false;
 const before=srcEl.value,originalFetch=window.fetch;let release,start;const started=new Promise(r=>start=r);
 window.fetch=async(...args)=>{if(String(args[0]).startsWith('/api/edit?')){start();await new Promise(r=>release=r);}return originalFetch(...args);};
 try{form.querySelector('[name="geom.w"]').value=String(window._selectionWidth+40);
 const applying=form.onsubmit({preventDefault(){}});await started;
 const newer=before+'\\n# typed during selected property edit';srcEl.value=newer;setDirty(true);lastTypeTime=Date.now();
 release();await applying;return srcEl.value===newer&&window.interactionModel.find(p=>p.id==='gpu_pool').w===window._selectionWidth;
 }finally{window.fetch=originalFetch;srcEl.value=before;setDirty(true);await rerender();}
})()"""))
check("workspace-export-cleans-selection", ev("""(()=>{const svg=zoomer.querySelector('svg'),g=zoomer.querySelector('g[data-part-id]');g.classList.add('selected-node','sel');const layer=handleLayer(),handle=document.createElementNS('http://www.w3.org/2000/svg','circle');handle.setAttribute('class','conn-handle');layer.append(handle);const clean=new DOMParser().parseFromString(currentSVG(),'image/svg+xml');return !clean.querySelector('#conn-handles,.conn-handle,.selected-node,.sel,.seg-handle,[data-edge-hit],.pinned')&&!!svg.querySelector('.conn-handle');})()"""))
check("workspace-field-undo-is-native", ev("""(async()=>{for(let i=0;i<80&&!document.querySelector('#selection-editor input[name="geom.w"]');i++)await new Promise(r=>setTimeout(r,25));const input=document.querySelector('#selection-editor input[name="geom.w"]');if(!input)return false;const history=undoStack.length;input.focus();const event=new KeyboardEvent('keydown',{key:'z',ctrlKey:true,bubbles:true,cancelable:true});input.dispatchEvent(event);document.getElementById('properties-tab').focus();return !event.defaultPrevented&&undoStack.length===history;})()"""))
point = ev("""(()=>{fitView();const p=document.querySelector('path[data-connector="0"]');window._edgeClickSVG=p.ownerSVGElement;window._edgeClickSource=srcEl.value;for(let f=.2;f<.9;f+=.07){const q=p.getPointAtLength(p.getTotalLength()*f).matrixTransform(p.getScreenCTM()),h=document.elementFromPoint(q.x,q.y);if(h?.dataset.edgeHit==='0'||h===p)return {x:q.x,y:q.y};}return null;})()""")
if point:
    for kind in ['mouseMoved','mousePressed','mouseReleased']:
        cdp('Input.dispatchMouseEvent', {'type':kind, **point, 'button':'left' if kind!='mouseMoved' else 'none', 'clickCount':1})
check("native-edge-click-selects-without-render", ev("""(async()=>{for(let i=0;i<80&&!document.querySelector('#selection-editor input[name="stroke.width"]');i++)await new Promise(r=>setTimeout(r,25));return JSON.stringify({fields:!!document.querySelector('#selection-editor input[name="stroke.width"]'),selected:pinCi===0,sameSVG:document.querySelector('#zoomer svg')===window._edgeClickSVG,sameSource:srcEl.value===window._edgeClickSource,pinId,pinCi,drag:!!edgeDrag,html:selectionEditor.innerText});})()"""),lambda v: all(J(v)[k] is True for k in ["fields","selected","sameSVG","sameSource"]))
cdp('Input.dispatchMouseEvent', {'type':'mouseMoved','x':30,'y':180})
check("selected-edge-handles-persist", ev("document.querySelectorAll('.seg-handle[data-seg-handle=\"0\"]').length>0"))
check("selected-edge-handle-screen-size", ev("""
(()=>{const before=srcEl.value,oldScale=scale;let ok=true;
for(const factor of [.8,1.25]){zoomBy(factor);const h=document.querySelector('.seg-handle[data-seg-handle="0"]');
 if(!h){ok=false;continue;}const r=h.getBoundingClientRect();ok=ok&&Math.abs(r.width-10)<.2&&Math.abs(r.height-10)<.2;}
return ok&&srcEl.value===before&&Math.abs(scale-oldScale)<1e-6;})()
"""))
handle = ev("""(()=>{const h=document.querySelector('.seg-handle[data-seg-handle="0"]');if(!h)return null;const r=h.getBoundingClientRect();return {x:r.x+r.width/2,y:r.y+r.height/2};})()""")
if handle:
    for kind in ['mouseMoved','mousePressed','mouseReleased']:
        cdp('Input.dispatchMouseEvent', {'type':kind, **handle, 'button':'left' if kind!='mouseMoved' else 'none', 'clickCount':1})
check("native-handle-click-retains-selection", ev("pinCi===0&&!selectionEditor.hidden&&srcEl.value===window._edgeClickSource"))
check("selected-edge-width", ev("""(async()=>{const input=document.querySelector('#selection-editor input[name="stroke.width"]');if(!input)return false;input.value='4';document.querySelector('#selection-editor form').requestSubmit();for(let i=0;i<100&&Number(document.querySelector('path[data-connector="0"]').getAttribute('stroke-width'))!==4;i++)await new Promise(r=>setTimeout(r,25));return Number(document.querySelector('path[data-connector="0"]').getAttribute('stroke-width'))===4;})()"""))
ev("window._panSource=srcEl.value;window._panBefore=[panX,panY];window._panPin=pinCi")
for kind,x,y in [('mouseMoved',30,180),('mousePressed',30,180),('mouseMoved',82,213),('mouseReleased',82,213)]:
    cdp('Input.dispatchMouseEvent', {'type':kind,'x':x,'y':y,'button':'left' if kind!='mouseMoved' else 'none','buttons':1 if kind=='mouseMoved' and x==82 else 0,'clickCount':1})
check("plain-canvas-drag-pans-retains-selection", ev("panX===window._panBefore[0]+52&&panY===window._panBefore[1]+33&&pinCi===window._panPin&&srcEl.value===window._panSource"))
ev("window._panBefore=[panX,panY]")
for kind,x,y in [('mousePressed',30,180),('mouseMoved',180,240),('mouseReleased',180,240)]:
    cdp('Input.dispatchMouseEvent', {'type':kind,'x':x,'y':y,'button':'left','buttons':1 if kind=='mouseMoved' else 0,'modifiers':8,'clickCount':1})
check("shift-canvas-drag-selects-without-pan", ev("panX===window._panBefore[0]&&panY===window._panBefore[1]&&srcEl.value===window._panSource"))
ev("""(async()=>{undo();for(let i=0;i<100&&srcEl.value!==window._selectionBaseline;i++)await new Promise(r=>setTimeout(r,25));clearSelection();pinId=null;pinCi=null;refreshSelectionEditor();setPanel(true,false);fitView();})()""")

# Direct property edits must preserve focus, newer keystrokes and atomic history.
check("property-auto-update-and-focus", ev("""(async()=>{
 await focusObject({kind:'node',key:'gpu_pool'});
 const input=document.querySelector('[name="geom.w"]'),before=window.interactionModel.find(p=>p.id==='gpu_pool').w;
 input.focus();input.value=String(before+7);input.dispatchEvent(new Event('input',{bubbles:true}));
 for(let i=0;i<100&&window.interactionModel.find(p=>p.id==='gpu_pool').w!==before+7;i++)await new Promise(r=>setTimeout(r,25));
 const result={before,width:window.interactionModel.find(p=>p.id==='gpu_pool').w,focus:document.activeElement===input,connected:input.isConnected,apply:!!document.querySelector('.selection-apply'),status:document.querySelector('.edit-feedback')?.innerText};
 undo();await rerender();return JSON.stringify(result);
})()"""),lambda v: J(v)["width"]==J(v)["before"]+7 and J(v)["focus"] and not J(v)["apply"])
check("property-input-during-render-is-serialized", ev("""(async()=>{
 await focusObject({kind:'node',key:'gpu_pool'});
 const input=document.querySelector('[name="geom.w"]'),before=srcEl.value,original=window.fetch;let release,start,count=0;
 const started=new Promise(r=>start=r);
 window.fetch=async(...args)=>{if(String(args[0]).startsWith('/api/edit?')&&++count===1){start();await new Promise(r=>release=r);}return original(...args);};
 try{
  input.value='141';input.dispatchEvent(new Event('input',{bubbles:true}));await started;
  input.value='153';input.dispatchEvent(new Event('input',{bubbles:true}));release();await selectionSession.flush();
  return input.value==='153'&&input.dataset.original==='153'&&window.interactionModel.find(p=>p.id==='gpu_pool').w===153&&count===2;
 }finally{window.fetch=original;selectionSession.cancel();srcEl.value=before;await rerender();}
})()"""))
check("property-proportions-one-undo", ev("""(async()=>{
 await focusObject({kind:'node',key:'gpu_pool'});
 const before=srcEl.value,p=window.interactionModel.find(p=>p.id==='gpu_pool'),dims=[p.w,p.d,p.h];
 document.querySelector('.ratio-lock').click();
 const input=document.querySelector('[name="geom.w"]');input.value=String(dims[0]*2);input.dispatchEvent(new Event('input',{bubbles:true}));await selectionSession.flush();
 const after=window.interactionModel.find(p=>p.id==='gpu_pool'),ok=after.w===dims[0]*2&&after.d===dims[1]*2&&after.h===dims[2]*2;
 undo();await rerender();return ok&&srcEl.value===before;
})()"""))
check("property-invalid-keeps-draft-blocks-export", ev("""(async()=>{
 await focusObject({kind:'node',key:'gpu_pool'});
 const before=srcEl.value,input=document.querySelector('[name="geom.w"]'),original=downloadBlob;let downloaded=false;
 input.value='-1';input.dispatchEvent(new Event('input',{bubbles:true}));await selectionSession.flush();
 showWorkspacePane('nodes');downloadBlob=()=>downloaded=true;try{await exportSVG();}finally{downloadBlob=original;}
 await focusObject({kind:'node',key:'core'});
 const ok=workspacePane==='properties'&&!downloaded&&srcEl.value===before&&pinId==='gpu_pool'&&input.value==='-1'&&document.querySelector('.edit-feedback').dataset.state==='error';
 document.querySelector('.edit-feedback button:last-child').click();await focusObject({kind:'node',key:'core'});return ok&&pinId==='core';
})()"""))
check("node-finder-and-issue-focus", ev("""(async()=>{
 showWorkspacePane('nodes');const filter=document.getElementById('node-filter');filter.value='gpu';refreshNodeList();
 const only=document.querySelectorAll('.node-row').length===1;document.querySelector('.node-row').click();
 for(let i=0;i<80&&pinId!=='gpu_pool';i++)await new Promise(r=>setTimeout(r,25));
 const located=pinId==='gpu_pool';
 showIssues([{severity:'warning',path:'nodes.core',message:'node fixture'}]);showWorkspacePane('issues');
 document.querySelector('#issues button').click();for(let i=0;i<80&&pinId!=='core';i++)await new Promise(r=>setTimeout(r,25));
 const ok=only&&located&&pinId==='core';filter.value='';showIssues([]);return ok;
})()"""))
check("save-retry-only-on-failure", ev("""(()=>{saveState='saved';updateSavePolicy();const normal=document.getElementById('save-retry').hidden;saveState='error';updateSavePolicy();const retry=!document.getElementById('save-retry').hidden;setDirty(srcEl.value!==fileBinding.baseline.source);return normal&&retry;})()"""))

check("preserved-secondary-controls", ev("""(()=>{
 const file=document.getElementById('file-menu');file.open=true;
 const save=document.getElementById('overwrite').getBoundingClientRect().width>0&&!document.getElementById('overwrite').disabled;file.open=false;
 const menu=document.getElementById('export-menu');menu.open=true;
 const svg=!!menu.querySelector('a[href="./topology.svg"]');menu.open=false;
 showWorkspacePane('nodes');const pages=!!document.querySelector('#nodes-content a[href="./nodes/_index.html"]');showWorkspacePane('properties');
 return save&&svg&&pages&&!!document.querySelector('#help [data-i18n="guide_connect_detail"]');
})()"""))

# ── edit → auto re-render (copy semantics) ─────────────────────────────────
check("auto-rerender", ev("""
(async()=>{const src=document.getElementById('src');
src.value=src.value.replace('label: "GPU Pool"','label: "GPU FARM 42"');
src.dispatchEvent(new Event('input',{bubbles:true}));
await new Promise(r=>setTimeout(r,1600));
return document.getElementById('zoomer').innerHTML.includes('GPU FARM 42');})()
"""))
check("status-timestamp-after-render", ev("document.getElementById('live').textContent"),
      lambda v: any(c.isdigit() for c in str(v)))

check("adaptive-stage", ev("""
(async()=>{const src=document.getElementById('src');
src.value=src.value.replace('background: "#F6F5FA"','background: "#0B0F14"');
src.dispatchEvent(new Event('input',{bubbles:true}));
await new Promise(r=>setTimeout(r,1600));
return document.getElementById('stage').style.getPropertyValue('--stage-bg').indexOf('rgb(')===0;})()
"""))

check("issues-panel", ev("""
(async()=>{const src=document.getElementById('src');
src.value=src.value.replace('shape: rectangle','shape: rectangel');
src.dispatchEvent(new Event('input',{bubbles:true}));
await new Promise(r=>setTimeout(r,1600));
const issues=document.getElementById('issues');
return JSON.stringify({shown:issues.classList.contains('show')&&issues.textContent.includes('rectangle'),
  svgKept:document.getElementById('zoomer').innerHTML.includes('GPU FARM 42')});})()
"""), lambda v: J(v) == {"shown": True, "svgKept": True})
check("stale-badge", ev("!document.getElementById('stale').hidden"))
check("issue-jump", ev("""
(()=>{const f=document.querySelector('#issues [data-path]'); if(!f) return JSON.stringify({clicked:false});
f.click(); return JSON.stringify({clicked:true, flashed:document.querySelectorAll('#hl .flash').length>0});})()
"""), lambda v: J(v) == {"clicked": True, "flashed": True})

# fix the broken edit back so later structural tests render cleanly
ev("""(async()=>{const src=document.getElementById('src');
src.value=src.value.replace('shape: rectangel','shape: rectangle');
src.dispatchEvent(new Event('input',{bubbles:true}));
await new Promise(r=>setTimeout(r,1500));})()""")

# ── dirty / export ─────────────────────────────────────────────────────────
ev("(async()=>{await syncTick();})()")
check("autosave-clears-dirty", ev("JSON.stringify({cleared:document.getElementById('discard').hidden,dirty,syncing,status:document.getElementById('live').textContent})"), lambda v: J(v)["cleared"] is True)
with open(fixture_path) as f:
    check("autosave-persists-edited-source", "GPU FARM 42" in f.read())
check("export-edited", ev("""
(()=>JSON.stringify({capturesEdit:currentSVG().includes('GPU FARM 42'),
  savedName:exportName('svg')==='input.svg'}))()
"""), lambda v: J(v) == {"capturesEdit": True, "savedName": True})

# ── direct manipulation: node drag commit ──────────────────────────────────
check("node-drag-commits", ev("""
(async()=>{const g=document.querySelector('g[data-part-id]');
const id=g.getAttribute('data-part-id'); const before=document.getElementById('src').value;
await commitMove('node', id, 80, 30, 0, 0);
await new Promise(r=>setTimeout(r,500));
const after=document.getElementById('src').value;
return JSON.stringify({wrote:(after.match(/offset:/g)||[]).length>=1, changed:after!==before,
  rendered:!!document.querySelector('g[data-part-id]')});})()
"""), lambda v: J(v) == {"wrote": True, "changed": True, "rendered": True})

# edge waypoint drag commit (per-segment): writes waypoints, endpoints stay
check("edge-waypoint-commits", ev("""
(async()=>{const p=document.querySelector('path[data-connector]'); if(!p) return JSON.stringify({skip:true});
const ci=p.getAttribute('data-connector'); const before=document.getElementById('src').value;
await commitMove('edge', ci, 30, -20, 0, 0, [[40,-20]]);
await new Promise(r=>setTimeout(r,500));
const after=document.getElementById('src').value;
return JSON.stringify({wrote:after.includes('waypoints'), changed:after!==before});})()
"""), lambda v: J(v) in ({"skip": True}, {"wrote": True, "changed": True}))

# undo restores the pre-drag YAML
check("undo-restores", ev("""
(async()=>{const before=document.getElementById('src').value;
await commitMove('node', document.querySelector('g[data-part-id]').getAttribute('data-part-id'), 25, 25, 0, 0);
await new Promise(r=>setTimeout(r,400));
const moved=document.getElementById('src').value;
undo();
await new Promise(r=>setTimeout(r,400));
return JSON.stringify({changed:moved!==before, undone:document.getElementById('src').value===before});})()
"""), lambda v: J(v) == {"changed": True, "undone": True})

# ── right-click "Edit details" modal ───────────────────────────────────────
check("context-menu", ev("""
(()=>{const g=document.querySelector('g[data-part-id]');
g.dispatchEvent(new MouseEvent('contextmenu',{bubbles:true,clientX:300,clientY:300}));
const shown=!document.getElementById('ctxmenu').hidden;
const items=[!document.getElementById('ctxedit').hidden,!document.getElementById('ctxdup').hidden,!document.getElementById('ctxdel').hidden];
hideCtx();
return JSON.stringify({shown, items});})()
"""), lambda v: J(v) == {"shown": True, "items": [True, True, True]})

check("detail-edit-node", ev("""
(async()=>{const id=document.querySelector('g[data-part-id]').getAttribute('data-part-id');
openDetail({kind:'node',key:id});
await new Promise(r=>setTimeout(r,500));
const fields=document.querySelectorAll('#detailFields [data-key]').length;
const e=[...document.querySelectorAll('#detailFields [data-key]')].find(x=>x.getAttribute('data-key')==='label');
if(e) e.value='RENAMED_NODE';
applyDetail();
await new Promise(r=>setTimeout(r,700));
return JSON.stringify({fields:fields>0, wrote:document.getElementById('src').value.includes('RENAMED_NODE')});})()
"""), lambda v: J(v) == {"fields": True, "wrote": True})

check("detail-edit-canvas", ev("""
(async()=>{openDetail({kind:'canvas',key:''});
await new Promise(r=>setTimeout(r,500));
const e=[...document.querySelectorAll('#detailFields [data-key]')].find(x=>x.getAttribute('data-key')==='background');
if(e) e.value='#123456';
applyDetail();
await new Promise(r=>setTimeout(r,700));
return document.getElementById('src').value.includes('#123456');})()
"""))

check("cloud-icon-replace-undo", ev("""
(async()=>{
 const before=srcEl.value, by=id=>document.getElementById(id);
 by('services-toggle').click();
 const q=by('services-query');
 q.value='sqs'; q.dispatchEvent(new Event('input'));
 const wait=async f=>{for(let i=0;i<80&&!f();i++)await new Promise(r=>setTimeout(r,40));};
 await wait(()=>by('service-list').textContent.includes('Amazon SQS'));
 const btn=by('service-list').querySelector('button'),dest=by('services-target');
 if(!btn||!dest.options[1])return 'missing services';
 dest.selectedIndex=1; const id=dest.value;
 btn.click();
 await wait(()=>srcEl.value!==before);
 const image=()=>zoomer.querySelector('g[data-part-id="'+id+'"] image');
 const face=()=>image()?.closest('[data-face="top-content"]')?.transform.baseVal.consolidate()?.matrix;
 const original=image()?.href.baseVal,source=srcEl.value;
 const matrix=face();
 const projected=matrix&&Math.abs(matrix.a-0.866)<0.0001&&matrix.b===0.5&&matrix.c===-matrix.a&&matrix.d===0.5;
 await setView('top');
 const plan=isTopView()&&image()?.href.baseVal===original&&!face()&&srcEl.value===source;
 await setView('iso');
 const restored=!isTopView()&&image()?.href.baseVal===original&&face()?.a===matrix?.a&&srcEl.value===source;
 const changed=srcEl.value.includes('cloud://aws@1/sqs')&&srcEl.value.includes('serviceAssets');
 by('services-close').click();
 if(srcEl.value!==before)undo();
 await wait(()=>srcEl.value===before);
 return changed&&projected&&plan&&restored&&srcEl.value===before||JSON.stringify([changed,projected,plan,restored,id,by('services-status').textContent]);
})()
"""))

check("cloud-component-preview-insert-undo", ev("""
(async()=>{
 const source=srcEl.value, file=document.getElementById('component-file');
 const wait=async f=>{for(let i=0;i<80&&!f();i++)await new Promise(r=>setTimeout(r,40));};
 const group={id:'west',shape:'group',parts:[{id:'primary',shape:'rectangle'},{id:'standby',shape:'rectangle',offset:{wx:260}}]};
 const component={version:1,group,connections:[{from:'primary',to:'standby'}]};
 const data=new DataTransfer();
 data.items.add(new File([JSON.stringify(component)],'west.component.json',{type:'application/json'}));
 file.files=data.files;
 file.dispatchEvent(new Event('change'));
 const preview=()=>document.querySelector('dialog[open] img[src^="blob:"]');
 await wait(preview);
 if(!preview()||srcEl.value!==source)return 'missing or premature preview';
 preview().parentNode.querySelector('button').click();
 await wait(()=>srcEl.value!==source);
 const first=srcEl.value;
 const ok=first.includes('standby-1')&&!!zoomer.querySelector('g[data-part-id="primary-1"]');
 const by=id=>document.getElementById(id);
 if(!ok||by('group-clipboard').hidden)return 'no component';
 by('component-label').value='East coast';
 const insert=by('reuse-component').onclick();
 await wait(preview);
 if(!preview()||srcEl.value!==first)return 'missing second preview';
 preview().parentNode.querySelector('[data-action=confirm]').click();
 await insert;
 if(!srcEl.value.includes('East coast')||!srcEl.value.includes('standby-2'))return 'missing named copy';
 by('clear-component').click();
 if(!by('group-clipboard').hidden)return 'clear group failed';
 undo();await new Promise(r=>setTimeout(r,650));
 if(srcEl.value!==first)return 'first copy changed';
 if(srcEl.value!==source)undo();
 await new Promise(r=>setTimeout(r,650));
 return ok&&srcEl.value===source;
})()
"""))

check("clone-cancel-confirm-undo", ev("""
(async()=>{
 const id=baseId(zoomer.querySelector('g[data-part-id]')),original=srcEl.value;
 for(const action of ['cancel','confirm']){
   const pending=opCommit('clone',{kind:'node',key:id});
   const dialog=()=>document.querySelector('.group-preview[open]');
   for(let i=0;i<100&&!dialog();i++)await new Promise(r=>setTimeout(r,30));
   if(!dialog()||!dialog().textContent.includes(id+'-copy')||srcEl.value!==original)return 'missing or premature clone preview';
   dialog().querySelector('[data-action="'+action+'"]').click();
   await pending;
   if(action==='cancel'&&srcEl.value!==original)return 'cancelled edit changed source';
 }
 const changed=srcEl.value;
 undo();await new Promise(r=>setTimeout(r,600));
 const undid=srcEl.value===original;
 redo();await new Promise(r=>setTimeout(r,600));
 const redid=srcEl.value===changed;
 undo();await new Promise(r=>setTimeout(r,600));
 return changed.includes(id+'-copy')&&undid&&redid&&srcEl.value===original;
})()
"""))

# ── delete / duplicate ops ─────────────────────────────────────────────────
check("duplicate-node", ev("""
(async()=>{const id=document.querySelector('g[data-part-id]').getAttribute('data-part-id');
await opCommit('duplicate',{kind:'node',key:id});
await new Promise(r=>setTimeout(r,700));
return document.getElementById('src').value.includes(id+'_copy');})()
"""))
check("delete-node", ev("""
(async()=>{discardDraft(); await new Promise(r=>setTimeout(r,1200));
const id=document.querySelector('g[data-part-id]').getAttribute('data-part-id');
const before=document.getElementById('src').value;
await opCommit('delete',{kind:'node',key:id});
await new Promise(r=>setTimeout(r,800));
const after=document.getElementById('src').value;
return JSON.stringify({shorter:after.length<before.length, gone:!document.querySelector('g[data-part-id="'+id+'"]')});})()
"""), lambda v: J(v) == {"shorter": True, "gone": True})

# ── editor niceties ────────────────────────────────────────────────────────
check("tab-indent", ev("""
(()=>{const src=document.getElementById('src');
src.focus(); src.selectionStart=src.selectionEnd=0; const b=src.value;
src.dispatchEvent(new KeyboardEvent('keydown',{key:'Tab',bubbles:true,cancelable:true}));
return src.value==='  '+b && src.selectionStart===2;})()
"""))

# ── keyboard dialogs, save state, and input during requests ────────────────
check("help-focus-and-return", ev("""
(()=>{const trigger=document.querySelector('footer button');trigger.focus();toggleHelp();
const h=document.getElementById('help'),button=h.querySelector('button');
const inside=document.activeElement===button;
button.dispatchEvent(new KeyboardEvent('keydown',{key:'Tab',bubbles:true,cancelable:true}));
const trapped=document.activeElement===button;
button.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true,cancelable:true}));
return inside&&trapped&&h.hidden&&document.activeElement===trigger;})()
"""))
check("detail-focus-and-return", ev("""
(async()=>{const trigger=document.getElementById('paneltoggle');trigger.focus();
await openDetail({kind:'canvas',key:''});
const close=detailModal.querySelector('.dialog-close');
const inside=document.activeElement===close;
close.dispatchEvent(new KeyboardEvent('keydown',{key:'Tab',shiftKey:true,bubbles:true,cancelable:true}));
const trapped=document.activeElement===document.getElementById('detailApply');
document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true,cancelable:true}));
return inside&&trapped&&detailModal.hidden&&document.activeElement===trigger;})()
"""))
check("source-accessible-name", ev("srcEl.getAttribute('aria-label')"), "Diagram source")
check("manual-save-reserves-writer-during-inspector-flush", ev("""
(async()=>{
 while(syncing)await new Promise(r=>setTimeout(r,20));
 const original=window.fetch,session=selectionSession;
 let release,writes=0;
 const waiting=new Promise(resolve=>release=resolve);
 selectionSession={flush:()=>waiting,pending:()=>false};
 window.fetch=(url,options)=>{
   if(url.startsWith('/api/save'))writes++;
   return original(url,options);
 };
 try{
   const save=overwriteFile();
   const exclusive=syncing;
   const other=overwriteFile(),tick=syncTick();
   release(true);
   await Promise.all([save,other,tick]);
   return exclusive&&writes===1&&!syncing&&saveState==='saved';
 }finally{
   window.fetch=original;
   selectionSession=session;
 }
})()
"""))
check("save-rejection-is-visible", ev("""
(async()=>{while(syncing) await new Promise(r=>setTimeout(r,20));
const baseline=fileBinding.baseline.source; document.getElementById('auto').checked=false;clearTimeout(timer);
srcEl.value='nodes: [';setDirty(true);await overwriteFile();
const rejected=saveState==='error'&&document.querySelector('.save-policy').textContent.includes('Not saved');
const disk=await (await fetch('/api/source')).text();
srcEl.value=baseline;setDirty(false);return rejected&&disk===baseline;})()
"""))
check("save-indicator-recovers", ev("""
(async()=>{while(syncing) await new Promise(r=>setTimeout(r,20));
srcEl.value=fileBinding.baseline.source;saveState='error';saveMessage='temporary connection failure';updateSavePolicy();
await syncTick();return saveState==='saved'&&document.querySelector('.save-policy').textContent==='Auto-saved to file';})()
"""))
for action in ["overwriteFile", "syncTick"]:
    check("pending-edit-survives-"+action, ev("""
(async()=>{while(syncing) await new Promise(r=>setTimeout(r,20));
const baseline=fileBinding.baseline.source,first=baseline+'\\n# first edit',second=baseline+'\\n# newer edit';
const originalFetch=window.fetch;let release,started;
const waiting=new Promise(r=>started=r);
window.fetch=async(...args)=>{if(String(args[0]).startsWith('/api/save')){started();await new Promise(r=>release=r);}return originalFetch(...args);};
srcEl.value=first;setDirty(true);lastTypeTime=0;
const request=ACTION();await waiting;
srcEl.value=second;setDirty(true);localStorage.setItem(DRAFTKEY,second);lastTypeTime=Date.now();
release();await request;window.fetch=originalFetch;
const pending=dirty&&saveState==='pending'&&fileBinding.baseline.source===first&&fileBinding.dirty&&srcEl.value===second&&localStorage.getItem(DRAFTKEY)===second;
srcEl.value=baseline;setDirty(true);await overwriteFile();return pending;})()
""".replace("ACTION", action)))
check("file-poll-preserves-new-input", ev("""
(async()=>{while(syncing) await new Promise(r=>setTimeout(r,20));
const baseline=fileBinding.baseline.source;srcEl.value=baseline;setDirty(false);
const originalFetch=window.fetch;let release,started;const waiting=new Promise(r=>started=r);
window.fetch=async(...args)=>{if(args[0]==='/api/source'){started();await new Promise(r=>release=r);return new Response(baseline+'\\n# external edit');}return originalFetch(...args);};
const request=syncTick();await waiting;
const typed=baseline+'\\n# local typing';srcEl.value=typed;setDirty(true);lastTypeTime=Date.now();
release();await request;window.fetch=originalFetch;
const kept=srcEl.value===typed&&dirty&&fileBinding.baseline.source===baseline;
srcEl.value=baseline;setDirty(false);return kept;})()
"""))
cdp("Emulation.setDeviceMetricsOverride", {"width":390,"height":844,"deviceScaleFactor":1,"mobile":False})
ev("setPanel(true,false)")
time.sleep(.3)
check("mobile-editor-below-canvas", ev("""
(()=>{const stage=document.getElementById('stage').getBoundingClientRect(),side=document.querySelector('.side').getBoundingClientRect();
return stage.width>=380&&side.width>=380&&side.top>=stage.bottom-1&&document.documentElement.scrollWidth<=390;})()
"""))

# ── browse-nodes route ─────────────────────────────────────────────────────
try:
    nodes_code = urllib.request.urlopen(f"http://localhost:{serve_port}/nodes/_index.html").status
except Exception:
    nodes_code = 0
check("nodes-gallery-route", nodes_code, 200)

# The repository fixture must stay untouched; the served copy is disposable.
with open("samples/topology/ai-platform/input.yaml") as f:
    check("original-untouched", "RENAMED_NODE" not in f.read())

# ── portable design projects: explicit state, history and disk replay ───────
project_source = os.path.join(workspace.name, "architecture.yaml")
with open(project_source, "w") as f:
    f.write("# architecture only\nnodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: api, shape: rectangle, label: API}\n      - {id: db, shape: cylinder, label: Database}\n    connectors: [{from: api, to: db, routing: orthogonal}]\n")
project_out = os.path.join(workspace.name, "design")
subprocess.run([BIN, "design", project_source, project_out], capture_output=True, check=True)
project_path = os.path.join(project_out, "project.isotopo.json")
project_port = unused_port()
project_server = launch([BIN, "serve", project_path], env={**os.environ, "ISOTOPO_PORT":str(project_port)},
    stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
for attempt in range(100):
    try:
        urllib.request.urlopen(f"http://localhost:{project_port}/api/ping", timeout=1).close()
        break
    except OSError:
        time.sleep(.1)
else:
    raise RuntimeError("project Studio did not start")
cdp("Page.navigate", {"url":f"http://localhost:{project_port}/"})
for attempt in range(100):
    if ev("typeof DESIGN_MODE!=='undefined'&&DESIGN_MODE&&window.interactionModel?.length===2") is True:
        break
    time.sleep(.1)
check("project-bootstrap", ev("DESIGN_MODE&&document.getElementById('projectexport').hidden===false"))
check("project-move-source-state", ev("""
(async()=>{window.projectSource=srcEl.value;window.projectInitial=stateKey();
window.projectBefore=window.interactionModel.map(p=>({...p}));
const ok=await commitMove('node','api',-80,-40);
window.projectMoved=stateKey();
return ok&&srcEl.value===window.projectSource&&layoutState.positions.api.locked&&
layoutState.positions.api.x===JSON.parse(window.projectInitial).positions.api.x-80&&
layoutState.positions.db.x===JSON.parse(window.projectInitial).positions.db.x;})()
"""))
check("project-state-undo-redo", ev("""
(async()=>{undo();for(let i=0;i<100&&!designIsCurrent();i++)await new Promise(r=>setTimeout(r,20));
const restored=stateKey()===window.projectInitial;redo();
for(let i=0;i<100&&!designIsCurrent();i++)await new Promise(r=>setTimeout(r,20));
return restored&&stateKey()===window.projectMoved&&srcEl.value===window.projectSource;})()
"""))
check("project-save-pair", ev("""
(async()=>{while(syncing)await new Promise(r=>setTimeout(r,20));await overwriteFile();
const p=await(await fetch('/api/source')).json();return p.source===srcEl.value&&JSON.stringify(p.layout_state)===stateKey()&&!dirty;})()
"""))
with open(project_path) as f:
    project_saved = json.load(f)
check("project-disk-is-not-frozen", "offset:" not in project_saved["source"] and project_saved["layout_state"]["positions"]["api"]["locked"])
check("project-error-blocks-stale-export", ev("""
(async()=>{const source=srcEl.value;srcEl.value='nodes: [';srcEl.dispatchEvent(new Event('input'));
clearTimeout(timer);await rerender();const blocked=document.getElementById('projectexport').disabled&&!designIsCurrent();
srcEl.value=source;srcEl.dispatchEvent(new Event('input'));clearTimeout(timer);await rerender();return blocked&&designIsCurrent();})()
"""))
check("project-layout-poll-preserves-drag", ev("""
(async()=>{while(syncing)await new Promise(r=>setTimeout(r,20));await overwriteFile();
const originalFetch=window.fetch;let release,start;const waiting=new Promise(r=>start=r);
window.fetch=async(...args)=>{if(args[0]==='/api/source'){start();await new Promise(r=>release=r);}return originalFetch(...args);};
const reading=syncTick();await waiting;layoutState=JSON.parse(stateKey());layoutState.positions.api.x+=40;designRevision++;
const kept=stateKey();setDirty(true);release();await reading;window.fetch=originalFetch;
const safe=stateKey()===kept&&dirty;await rerender();return safe;})()
"""))
# A reload acknowledgement can precede the old execution context's teardown.
ev("window.__beforeProjectReload=true")
cdp("Page.reload")
for attempt in range(100):
    if ev("!window.__beforeProjectReload&&typeof layoutState!=='undefined'&&typeof DESIGN_MODE!=='undefined'&&DESIGN_MODE&&window.interactionModel?.length===2") is True:
        break
    time.sleep(.1)
check("project-reopens-saved-lock", ev("layoutState.positions.api.locked&&srcEl.value.indexOf('offset:')<0"))
check("project-mobile-no-overflow", ev("document.documentElement.scrollWidth<=390"))
check("project-poll-preserves-undo-revision", ev("""
(async()=>{while(syncing)await new Promise(r=>setTimeout(r,20));await overwriteFile();
 const before=snapshot(),originalFetch=window.fetch;let release,start;const waiting=new Promise(r=>start=r);
 const history=JSON.stringify([undoStack,redoStack]);
 window.fetch=async(...args)=>{if(args[0]==='/api/source'){start();await new Promise(r=>release=r);return new Response(JSON.stringify({version:1,format:LANG,source:before.source+'\\n# delayed file revision',layout_state:before.layout_state}),{status:200});}return originalFetch(...args);};
 try{const reading=syncTick();await waiting;restoreSnapshot(before);release();await reading;
 return srcEl.value===before.source&&stateKey()===JSON.stringify(before.layout_state)&&JSON.stringify([undoStack,redoStack])===history;
 }finally{window.fetch=originalFetch;}})()
"""))
# Appearance changes follow the same source/state transaction as ordinary edits.
check("appearance-preset-undo-reopen", ev("""
(async()=>{while(syncing)await new Promise(r=>setTimeout(r,20));
const before=srcEl.value;await openDetail({kind:'node',key:'api'});
for(let i=0;i<100&&!detailFields.querySelector('[data-preset=gateway]');i++)await new Promise(r=>setTimeout(r,20));
const pick=detailFields.querySelector('[data-preset=gateway]');if(!pick)return false;
pick.click();await applyDetail();const applied=srcEl.value;
const drawn=applied.includes('appearance:')&&!!zoomer.querySelector('g[data-part-id=api] image');
undo();for(let i=0;i<100&&!designIsCurrent();i++)await new Promise(r=>setTimeout(r,20));
const restored=srcEl.value===before;redo();
for(let i=0;i<100&&!designIsCurrent();i++)await new Promise(r=>setTimeout(r,20));
while(syncing)await new Promise(r=>setTimeout(r,20));await overwriteFile();const saved=await(await fetch('/api/source')).json();
return JSON.stringify({drawn,restored,current:srcEl.value===applied,saved:saved.source===applied,ready:designIsCurrent(),status:document.getElementById('live').textContent});})()
"""), lambda v: all(J(v)[key] is True for key in ["drawn", "restored", "current", "saved"]))
check("appearance-invalid-is-atomic", ev("""
(async()=>{const before=srcEl.value;await openDetail({kind:'node',key:'api'});
detailAppearance={glb:btoa('invalid model'),name:'invalid.glb'};await applyDetail();
const kept=!detailModal.hidden&&srcEl.value===before&&!document.getElementById('detailApply').disabled&&detailFields.querySelector('.appearance-status').textContent.includes('invalid');
closeDetail();return kept;})()
"""))
check("appearance-response-preserves-new-input", ev("""
(async()=>{while(syncing)await new Promise(r=>setTimeout(r,20));
const before=srcEl.value;await openDetail({kind:'node',key:'api'});detailAppearance={preset:'service'};
const originalFetch=window.fetch;let release,start;const started=new Promise(r=>start=r);
window.fetch=async(...args)=>{if(String(args[0]).startsWith('/api/appearance')){start();await new Promise(r=>release=r);}return originalFetch(...args);};
try{const request=applyDetail();await started;const newer=before+'\\n# typed during appearance request';srcEl.value=newer;setDirty(true);lastTypeTime=Date.now();
release();await request;return srcEl.value===newer&&!document.getElementById('detailApply').disabled;}
finally{window.fetch=originalFetch;closeDetail();srcEl.value=before;setDirty(true);await rerender();}})()
"""))

# D2 appearance operations use the same dialog without unsupported YAML fields.
d2_path = os.path.join(workspace.name, "appearance.d2")
d2_source = "# preserve D2 architecture\napi: API\ndb: {shape: cylinder}\napi -> db: query\n"
with open(d2_path, "w") as f:
    f.write(d2_source)
d2_port = unused_port()
d2_server = launch([BIN, "serve", d2_path], env={**os.environ, "ISOTOPO_PORT":str(d2_port)}, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
for attempt in range(100):
    try:
        urllib.request.urlopen(f"http://localhost:{d2_port}/api/ping", timeout=1).close()
        break
    except OSError:
        time.sleep(.1)
cdp("Page.navigate", {"url":f"http://localhost:{d2_port}/"})
for attempt in range(100):
    if ev("typeof LANG!=='undefined'&&LANG==='d2'&&serverOK&&window.interactionModel?.length===2") is True:
        break
    time.sleep(.1)
check("d2-appearance-apply-undo-save", ev("""
(async()=>{while(syncing)await new Promise(r=>setTimeout(r,20));
const before=srcEl.value;await openDetail({kind:'node',key:'api'});
for(let i=0;i<100&&!detailFields.querySelector('[data-preset=gateway]');i++)await new Promise(r=>setTimeout(r,20));
const pick=detailFields.querySelector('[data-preset=gateway]');if(!pick)return false;
const onlySupported=detailFields.querySelectorAll('[data-key]').length===0&&!detailFields.querySelector('.appearance-pane').hidden;
pick.click();await applyDetail();const applied=srcEl.value;
const drawn=applied.endsWith(before)&&!!zoomer.querySelector('g[data-part-id=api] image');
undo();for(let i=0;i<100&&srcEl.value!==before;i++)await new Promise(r=>setTimeout(r,20));
const restored=srcEl.value===before;redo();
for(let i=0;i<100&&srcEl.value!==applied;i++)await new Promise(r=>setTimeout(r,20));
await overwriteFile();return onlySupported&&drawn&&restored&&srcEl.value===applied;})()
"""))
cdp("Page.reload")
for attempt in range(100):
    if ev("typeof LANG!=='undefined'&&LANG==='d2'&&!!document.querySelector('g[data-part-id=api] image')") is True:
        break
    time.sleep(.1)
check("d2-appearance-reopen", ev("srcEl.value.startsWith('# isotopo-node-appearances: ')&&!!document.querySelector('g[data-part-id=api] image')"))
d2_server.terminate()

project_server.terminate()

# A real project handoff. Use a disposable project because Studio autosaves.
from pathlib import Path
import cloud_replay
cloud_root = Path(workspace.name) / "cloud"
cloud_root.mkdir()
cloud_project = cloud_root / "studio.isotopo.json"
shutil.copyfile("docs/assets/aws-agent/before.isotopo.json", cloud_project)
cloud_port = unused_port()
cloud_server = launch([BIN, "serve", cloud_project],
    env={**os.environ, "ISOTOPO_PORT":str(cloud_port)},
    stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
for attempt in range(100):
    try:
        urllib.request.urlopen(f"http://localhost:{cloud_port}/api/ping", timeout=1).close()
        break
    except OSError:
        time.sleep(.1)
else:
    raise RuntimeError("AWS Studio did not start")
cdp("Page.navigate", {"url":f"http://localhost:{cloud_port}/"})
for attempt in range(100):
    if ev("typeof DESIGN_MODE!=='undefined'&&DESIGN_MODE&&window.interactionModel?.length===6") is True:
        break
    time.sleep(.1)
check("cloud-ports-preserve-and-adjust", ev("""
(async()=>{
 const source=srcEl.value, pause=()=>new Promise(r=>setTimeout(r,600));
 await openDetail({kind:'edge',key:0});
 const select=()=>detailFields.querySelector('[data-end="from"] select');
 if(select()?.value!=='port-right')return 'missing custom port controls';
 const color=detailFields.querySelector('input[data-key="stroke.color"]');
 if(!color)return 'no color field';
 color.value='#123456';
 await applyDetail();
 const unchanged=srcEl.value.includes('client.port-right')&&srcEl.value.includes('alb.port-left')&&srcEl.value.includes('#123456');
 await openDetail({kind:'edge',key:0});
 detailFields.querySelector('[data-end="from"] input').value='24';
 await applyDetail();
 const changed=srcEl.value.includes('client.port-right-24');
 await setView('top');
 await openDetail({kind:'edge',key:0});
 const readBack=detailFields.querySelector('[data-end="from"] input').value==='24';
 select().value='';select().dispatchEvent(new Event('change'));
 await applyDetail();
 const automatic=!srcEl.value.includes('client.port-right')&&srcEl.value.includes('alb.port-left');
 await setView('iso');
 for(let i=0;i<3&&srcEl.value!==source;i++){undo();await pause();}
 return unchanged&&changed&&automatic&&readBack&&srcEl.value===source||JSON.stringify({unchanged,changed,readBack,automatic,restored:srcEl.value===source});
})()
"""))

check("cloud-scope-preset-hide-undo", ev("""
(async()=>{
 const by=id=>document.getElementById(id),source=srcEl.value,count=zoomer.querySelectorAll('path[data-connector]').length;
 const wait=async f=>{for(let i=0;i<80&&!f();i++)await new Promise(r=>setTimeout(r,40));};
 by('services-toggle').click();by('service-groups').open=true;
 const preset=by('group-preset');
 await wait(()=>[...preset.options].some(o=>o.value==='aws@1/VPC'));
 preset.value='aws@1/VPC';preset.dispatchEvent(new Event('change'));
 const offered=by('group-label').value==='VPC';
 by('group-label').value='Payment perimeter';by('group-id').value='pay';
 setSelection(['api','worker']);
 by('scope-add').click();
 const hide=()=>by('scope-layers').querySelector('[data-scope-id="pay"] [data-action="hide"]');
 await wait(hide);
 const marked=zoomer.querySelectorAll('[data-scope-member]').length===2&&zoomer.querySelectorAll('path[data-connector]').length===count;
 if(hide())hide().click();
 await wait(()=>!!by('scope-layers').querySelector('[data-action="show"]'));
 const hidden=!zoomer.querySelector('[data-scope-member]')&&srcEl.value.includes('Payment perimeter');
 by('services-close').click();setSelection([]);
 for(let i=0;i<2&&srcEl.value!==source;i++){undo();await new Promise(r=>setTimeout(r,600));}
 return offered&&marked&&hidden&&srcEl.value===source||JSON.stringify({offered,marked,hidden,restored:srcEl.value===source,status:by('services-status').textContent});
})()
"""))

check("cloud-studio-save", ev("""
(async()=>{
 srcEl.value=srcEl.value.replace('label: "API / ECS"','label: Orders');
 srcEl.dispatchEvent(new Event('input'));
 clearTimeout(timer);await rerender();
 while(syncing)await new Promise(r=>setTimeout(r,20));
 await overwriteFile();return designIsCurrent()&&!dirty;
})()
"""))
cloud_server.terminate()
cloud_replay.replay(BIN, cloud_project)
check("cloud-mcp-queue-rename-reopen", True)

def open_cloud_project(name, expected, *, reopen=False, blank=False):
    path = cloud_root / (name + ".isotopo.json")
    if blank or expected is None:
        path = cloud_root / (name + ".yaml")
    elif not reopen:
        shutil.copyfile(Path("docs/assets/cloud") / path.name, path)
    port = unused_port()
    args = [BIN, "studio", "--blank", path] if blank else [BIN, "serve", path]
    server = launch(args, env={**os.environ, "ISOTOPO_PORT":str(port), "ISOTOPO_PACKS":str(cloud_root / "packs")},
                    stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    base = f"http://localhost:{port}"
    for _ in range(100):
        try:
            urllib.request.urlopen(base + "/api/ping", timeout=1).close()
            break
        except OSError:
            time.sleep(.1)
    else:
        raise RuntimeError(name + " did not start")
    cdp("Page.navigate", {"url":base + "/"})
    ready = "serverOK&&!!document.querySelector('[data-empty-scene]')" if blank else f"DESIGN_MODE&&!!document.querySelector('[data-part-id={expected}]')"
    if not blank and expected is None:
        ready = "!DESIGN_MODE"
    for _ in range(100):
        if ev(f"location.origin==='{base}'&&typeof DESIGN_MODE!=='undefined'&&typeof serverOK!=='undefined'&&serverOK&&{ready}") is True:
            return server, path
        time.sleep(.1)
    raise RuntimeError(name + " did not open")

azure, azure_file = open_cloud_project("azure-recovery", "backup")
check("cloud-azure-resize-order", ev("""
(async()=>{
 const by=id=>document.getElementById(id), original=srcEl.value;
 const arrange=async action=>{
   setSelection(['recovery']);
   const sel=by('arrangement');
   sel.value=action;sel.dispatchEvent(new Event('change'));
   by('group-scale').value=125;
   await by('arrange-apply').onclick();
 };
 const restore=async()=>{if(srcEl.value!==original){undo();await new Promise(r=>setTimeout(r,650));}};
 by('services-toggle').click();by('service-groups').open=true;
 // Let an unchanged preview finish before the scale response.
 // It must not supersede an edit submitted for the same revision.
 const fetchBefore=window.fetch;
 let signal,release;
 const started=new Promise(resolve=>signal=resolve);
 const resume=new Promise(resolve=>release=resolve);
 window.fetch=async(...args)=>{
   if(String(args[0]).startsWith('/api/op?op=arrange')){signal();await resume;}
   return fetchBefore(...args);
 };
 const scaling=arrange('scale');
 try{
   await Promise.race([started,scaling]);
   await rerender();
 }finally{release();window.fetch=fetchBefore;}
 await scaling;
 const scaled=srcEl.value.includes('206.25')&&srcEl.value.includes('replica.port-back');
 await restore();
 await arrange('lower');
 const moved=srcEl.value.indexOf('id: recovery')<srcEl.value.indexOf('id: primary');
 await restore();
 by('services-close').click();setSelection([]);
 return scaled&&moved&&original===srcEl.value||JSON.stringify({scaled,moved,restored:original===srcEl.value});
})()
"""))
check("cloud-azure-clone-save", ev("""
(async()=>{
 const original=srcEl.value, delay=ms=>new Promise(r=>setTimeout(r,ms));
 const pending=opCommit('clone',{kind:'node',key:'recovery'});
 const preview=()=>document.querySelector('.group-preview[open]');
 for(let i=0;i<100&&!preview();i++)await delay(40);
 if(!preview())return 'no preview';
 const text=preview().textContent;
 const listed=['tm.port-right-76','backup.port-left','db.port-front','replica.port-back','recovery-copy',' x ',' y '].every(v=>text.includes(v));
 const boxes=preview().querySelectorAll('input[type=checkbox]');
 if(boxes.length!==2||Array.from(boxes).some(x=>x.checked))return 'external defaults';
 const choose=preview().querySelector('input[value="4"]');
 const accept=preview().querySelector('[data-action=confirm]');
 choose.click();
 if(!accept.disabled)return 'can commit pending preview';
 choose.click();choose.click(); // Only the newest response may enable confirmation.
 for(let i=0;i<120&&accept.disabled;i++)await delay(40);
 if(accept.disabled||!preview().querySelector('pre').textContent.includes('db.port-front → replica-copy.port-back'))return preview().textContent;
 const unchanged=original===srcEl.value;
 await preview().querySelector('img').decode();
 preview().querySelector('[data-action=confirm]').click();
 await pending;
 const changed=srcEl.value;
 // History changes the source synchronously. The matching render and
 // autosave can still be in flight when the next action starts.
 const settled=async copied=>{
   for(let i=0;i<150;i++){
     const visible=!!zoomer.querySelector('[data-part-id="backup-copy"]');
     if(visible===copied&&designIsCurrent()&&!syncing)return true;
     await delay(40);
   }
   return false;
 };
 undo();
 const restored=await settled(false)&&srcEl.value===original;
 redo();
 if(!await settled(true))return 'redo never restored the copied region';
 await overwriteFile();
 for(let i=0;i<150&&syncing;i++)await delay(40);
 return unchanged&&listed&&fileBinding.baseline.source===changed&&changed.includes('backup-copy')&&changed.includes('replica-copy.port-back')&&restored&&changed===srcEl.value&&!dirty||JSON.stringify({text,unchanged,restored,dirty});
})()
"""))
azure.terminate()
check("cloud-azure-clone-disk", "backup-copy" in json.loads(azure_file.read_text())["source"])
# Start a new process to avoid reusing either the server session or a local draft.

azure, _ = open_cloud_project("azure-recovery", "backup-copy", reopen=True)
check("cloud-azure-clone-reopen", ev("""
(async()=>{
 const mark=id=>zoomer.querySelector('[data-part-id="'+id+'"] image');
 const same=()=>['backup','replica'].every(id=>mark(id)&&mark(id).href.baseVal===mark(id+'-copy')?.href.baseVal);
 const linked=()=>zoomer.querySelectorAll('path[data-connector]').length===7&&
    !!zoomer.querySelector('path[data-from="db"][data-to="replica-copy"]')&&
    !zoomer.querySelector('path[data-from="tm"][data-to="backup-copy"]');
 const ok=same()&&linked();
 await setView('top');
 return ok&&linked()&&same()&&zoomer.querySelectorAll('image[data-service-icon=plan]').length===7;
})()
"""))
azure.terminate()
gcp, _ = open_cloud_project("gcp-pipeline", "topic")
check("cloud-gcp-offline-projection", ev("""
(async()=>{
 const marks=()=>['run','topic','pipe','bq','raw'].map(id=>zoomer.querySelector('[data-part-id="'+id+'"] image'));
 const face=()=>marks().every(m=>m?.closest('[data-face=top-content]')?.transform.baseVal.consolidate()?.matrix.b===0.5);
 const icons=marks().map(m=>m?.href.baseVal);
 const start=face()&&icons.every(h=>h?.startsWith('data:image/'));
 await setView('top');
 const same=marks().every((m,i)=>m?.href.baseVal===icons[i]&&!m.closest('[data-face=top-content]'));
 await setView('iso');
 return start&&same&&face();
})()
"""))
check("cloud-template-project-merge", ev("""
(async()=>{
 const by=id=>document.getElementById(id),delay=ms=>new Promise(r=>setTimeout(r,ms));
 await setView('top');
 const src=srcEl.value,positions=JSON.parse(stateKey()).positions;
 by('services-toggle').click();by('browse-templates').click();
 const btn=()=>document.querySelector('[data-template="azure-recovery"]');
 for(let i=0;i<80&&!btn();i++)await delay(40);
 if(!btn())return 'no templates';
 btn().click();
 for(let i=0;i<120&&by('template-apply').disabled;i++)await delay(40);
 if(by('template-apply').disabled)return by('template-status').textContent;
 if(srcEl.value!==src)return 'preview mutated source';
 by('template-apply').click();await delay(80);
 const ok=designIsCurrent()&&zoomer.querySelectorAll('[data-service-icon=plan]').length===10&&
   Object.entries(positions).every(([k,v])=>JSON.stringify(layoutState.positions[k])===JSON.stringify(v));
 undo();
 for(let i=0;i<100&&!designIsCurrent();i++)await delay(40);
 return (ok&&designIsCurrent()&&srcEl.value===src&&zoomer.querySelectorAll('[data-service-icon=plan]').length===5)||'project history drift';
})()
"""))
gcp.terminate()

blank, blank_file = open_cloud_project("blank", None, blank=True)
check("cloud-template-search-preview-undo", ev("""
(async()=>{
 const by=id=>document.getElementById(id),delay=ms=>new Promise(r=>setTimeout(r,ms));
 const wait=async f=>{for(let i=0;i<90&&!f();i++)await delay(40);};
 const initial=srcEl.value,dialog=by('template-library'),apply=by('template-apply'),query=by('template-query');
 const find=term=>{query.value=term;query.dispatchEvent(new Event('input'));};
 const open=async()=>{by('browse-templates').click();await wait(()=>by('template-list').children.length>=15);};
 const cancel=async()=>{
   const closed=new Promise(resolve=>dialog.addEventListener('close',resolve,{once:true}));
   by('template-cancel').click();
   await closed;
 };
 const originalLang=UILANG;
 if(UILANG!=='zh')toggleLang();
 await open();
 const chineseUI=by('template-title').textContent==='云架构模板';
 const englishTitles=Array.from(by('template-list').children).every(b=>/^[A-Za-z]/.test(b.textContent)&&!/[一-鿿]/.test(b.textContent));
 find('阿里云');await wait(()=>!apply.disabled);
 const preview=by('template-image');
 const correct=chineseUI&&englishTitles&&preview.alt==='Alibaba Cloud · Two zones'&&!apply.disabled;
 await cancel();
 if(UILANG!==originalLang)toggleLang();
 if(!correct||srcEl.value!==initial)return 'template language or search changed';
 await open();
 if(!dialog.open||by('template-list').children.length<15)return 'no gallery';
 find('no-unrelated-match');
 if(!apply.disabled||by('template-list').children.length)return 'stale choice';
 find('Azure');find('AWS dual');
 await wait(()=>!apply.disabled);
 if(apply.disabled||!by('template-info').textContent.includes('aws-dual-az'))return 'wrong selection '+by('template-status').textContent;
 by('template-zoom').click();
 if(!by('template-image').naturalWidth||by('template-zoom').getAttribute('aria-pressed')!=='true')return 'preview zoom';
 await cancel();
 if(srcEl.value!==initial||currentSVG())return 'cancel changed canvas';
 await open();find('双可用区 aws');await wait(()=>!apply.disabled);
 const changed=initial+'# later';
 srcEl.value=changed;apply.click();
 if(!apply.disabled||srcEl.value!==changed)return 'overwrote newer source';
 srcEl.value=initial;find('aws dual');await wait(()=>!apply.disabled);
 apply.click();await delay(120);
 const placed=srcEl.value;
 if(!placed.includes('web_a')||!placed.includes('web_b')||!placed.includes('serviceAssets')||zoomer.querySelectorAll('image').length!==7)return 'incomplete insertion';
 undo();await wait(()=>!!zoomer.querySelector('[data-empty-scene]'));
 if(srcEl.value!==initial||currentSVG())return 'undo';
 redo();await wait(()=>!!zoomer.querySelector('[data-part-id=web_a]'));
 if(srcEl.value!==placed)return 'redo';
 undo();await wait(()=>!!zoomer.querySelector('[data-empty-scene]'));
 if(by('services').hidden)by('services-toggle').click();
 return srcEl.value===initial;
})()
"""))
check("cloud-blank-drag-place-undo", ev("""
(async()=>{
 const by=id=>document.getElementById(id), delay=ms=>new Promise(r=>setTimeout(r,ms));
 const wait=async f=>{for(let i=0;i<60&&!f();i++)await delay(40);};
 const list=by('service-list'),provider=by('services-provider'),q=by('services-query'),status=by('services-status');
 await wait(()=>provider.options.length>1);
 const initial=srcEl.value;
 if(currentSVG()||by('services').hidden||provider.options.length<8)return 'empty canvas or filters missing '+status.textContent;
 provider.value='aws@1';provider.dispatchEvent(new Event('input'));
 q.value='sqs';q.dispatchEvent(new Event('input'));
 await wait(()=>list.textContent.includes('Amazon SQS'));
 const target=by('viewport'),rect=target.getBoundingClientRect();
 const x=Math.round(rect.left+.69*rect.width),y=Math.round(rect.top+.5*rect.height);
 const drop=btn=>{
   const dataTransfer=new DataTransfer();
   btn.dispatchEvent(new DragEvent('dragstart',{dataTransfer,bubbles:true}));
   target.dispatchEvent(new DragEvent('drop',{dataTransfer,clientX:x,clientY:y,bubbles:true,cancelable:true}));
 };
 drop(list.querySelector('button'));
 await wait(()=>srcEl.value!==initial);
 const tile=window.interactionModel?.find(t=>t.id==='sqs');
 if(!tile)return 'missing tile '+status.textContent;
 const pos=worldToSvgUser(tile.x+82.5,tile.y+68,26);
 const p=new DOMPoint(...pos).matrixTransform(zoomer.querySelector('svg').getScreenCTM());
 const distance=Math.hypot(p.x-x,p.y-y);
 if(distance>1||!Number.isFinite(distance))return JSON.stringify({distance,tile,pos,x,y,px:p.x,py:p.y});
 const placed=srcEl.value;
 undo();await wait(()=>!!zoomer.querySelector('[data-empty-scene]'));
 if(srcEl.value!==initial||window.interactionModel?.length||currentSVG())return 'undo left stale geometry';
 redo();await wait(()=>!!zoomer.querySelector('[data-part-id=sqs]'));
 if(srcEl.value!==placed)return 'redo changed source';
 await setView('top');
 if(!zoomer.querySelector('[data-service-icon=plan]'))return 'missing top icon';
 by('recent-services').querySelector('button').click();
 await wait(()=>srcEl.value!==placed);
 if(!srcEl.value.includes('id: sqs-2'))return 'recent '+status.textContent;
 await setView('iso');
 if(!await commitConnection('sqs','','sqs-2',''))return 'failed to connect services';
 await openDetail({kind:'edge',key:0});
 const arrow=by('detailFields').querySelector('[data-key=arrow] [data-val=triangle]');
 if(!arrow)return 'no arrow control';
 arrow.click();await applyDetail();
 await wait(()=>srcEl.value.includes('arrow: triangle'));
 if(!srcEl.value.includes('arrow: triangle'))return 'missing arrow';
 await setView('top');
 await overwriteFile();
 return !dirty&&zoomer.querySelectorAll('[data-service-icon=plan]').length===2&&zoomer.querySelectorAll('path[data-connector]').length===1;
})()
"""))
check("plan-arrow-only-on-visible-path", ev("""
(()=>{
 const path=zoomer.querySelector('path[data-connector][marker-end]');
 const hit=zoomer.querySelector('path[data-edge-hit]');
 return !!path && !!hit && hit.dataset.edgeHit===path.dataset.connector &&
   getComputedStyle(path).markerEnd!=='none' && getComputedStyle(hit).markerEnd==='none' &&
   hit.getAttribute('pointer-events')==='stroke' && hit.getAttribute('d')===path.getAttribute('d');
})()
"""))
blank.terminate()
check("cloud-blank-disk", "id: sqs-2" in blank_file.read_text())

# Raw YAML can arrive without a provider pack. Test the local ZIP
# preview, version match and re-render without ever touching the user's packs.
import base64
import io
import zipfile
missing_source = """canvas:
  iconMode: face
nodes:
  scene:
    shape: composite
    parts:
      - {id: relay, shape: rectangle, icon: 'cloud://orbit@1/relay'}
"""
missing_file = cloud_root / "missing.yaml"
missing_file.write_text(missing_source)
buf = io.BytesIO()
with zipfile.ZipFile(buf, "w") as z:
    z.writestr("manifest.yaml", """namespace: orbit
version: "1"
source: test
license: test
portable: true
services:
  - {id: relay, name: Relay, category: networking, icon: mark.svg}
""")
    z.writestr("mark.svg", '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="9" fill="#103353"/></svg>')
missing, _ = open_cloud_project("missing", None, reopen=True)
check("cloud-repair-missing-pack", ev("""
(async()=>{
 const by=id=>document.getElementById(id),audit=by('service-audit-result');
 const wait=async f=>{for(let i=0;i<70&&!f();i++)await new Promise(r=>setTimeout(r,40));};
 await wait(()=>audit.textContent.includes('orbit@1'));
 if(!by('service-audit').open||by('save-audit').hidden||!audit.textContent.includes('orbit@1'))return 'no audit '+audit.textContent;
 const blob=Uint8Array.from(atob('PACK'),c=>c.charCodeAt(0));
 const data=new DataTransfer(),file=by('pack-file'),source=srcEl.value;
 data.items.add(new File([blob],'orbit.zip',{type:'application/zip'}));
 const old=window.confirm;
 let preview='';
 window.confirm=message=>{preview=message;return message.includes('orbit@1');};
 try{
   file.files=data.files;
   file.dispatchEvent(new Event('change'));
   await wait(()=>zoomer.querySelector('[data-part-id=relay] image')&&!audit.textContent.includes('orbit@1')&&by('services-provider').value==='orbit@1');
   return preview.includes('orbit@1')&&!!zoomer.querySelector('[data-part-id=relay] image')&&!audit.textContent.includes('orbit@1')&&srcEl.value===source&&by('services-provider').value==='orbit@1'||JSON.stringify({preview,audit:audit.textContent,status:by('services-status').textContent});
 }finally{window.confirm=old;}
})()
""".replace("PACK", base64.b64encode(buf.getvalue()).decode("ascii"))))
missing.terminate()
check("cloud-pack-recovery-no-rewrite", missing_file.read_text() == missing_source)

ws.close(); proc.terminate()

# ── static-file degradation: no /api → Offline + Render disabled ───────────
import http.server, threading, functools
static_out = os.path.join(workspace.name, "static-out")
subprocess.run([BIN, "render", "samples/topology/ai-platform/input.yaml", static_out],
    cwd=REPO, capture_output=True, check=True)
httpd = http.server.HTTPServer(('127.0.0.1', 0),
    functools.partial(http.server.SimpleHTTPRequestHandler, directory=static_out))
threading.Thread(target=httpd.serve_forever, daemon=True).start()
atexit.register(httpd.server_close)
atexit.register(httpd.shutdown)
proc2 = launch([CHROME, *chrome_flags, "--headless=new", f"--remote-debugging-port={static_chrome_port}", "--remote-allow-origins=*",
    f"--user-data-dir={tmp}2", "--no-first-run", "--disable-gpu", f"http://127.0.0.1:{httpd.server_port}/topology.html"],
    stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
time.sleep(3)
targets = json.load(urllib.request.urlopen(f"http://127.0.0.1:{static_chrome_port}/json"))
page = [t for t in targets if t["type"] == "page"][0]
ws = websocket.create_connection(page["webSocketDebuggerUrl"], timeout=20)
time.sleep(1.6)
check("degraded-status", ev("document.getElementById('live').textContent"),
      lambda v: "offline" in str(v).lower())
check("degraded-btn-disabled", ev("document.getElementById('render').disabled"))
ws.close(); proc2.terminate(); httpd.shutdown(); serve.terminate()
try: os.remove(BIN)
except OSError: pass

print()
fails = 0
for name, ok, val in results:
    print(("PASS " if ok else "FAIL ") + name, "" if ok else f"→ {val}")
    fails += 0 if ok else 1
print(f"\n{len(results)-fails}/{len(results)} passed")
sys.exit(1 if fails else 0)
