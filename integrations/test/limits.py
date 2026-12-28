"""Run the browser boundary matrix and force runtime failures on loopback."""

import json
import threading
import time
from functools import partial
from http.server import ThreadingHTTPServer

from browser import Quiet, assets
from playwright.sync_api import sync_playwright


class Fixture(Quiet):
    def do_GET(self):
        name = self.path.rsplit("/", 1)[-1]
        if self.path == "/":
            payload = b"<!doctype html><title>Local rendering</title>"
        elif self.path == "/upgrade/worker-runtime.js":
            # Force the lite-to-full signal while keeping the actual full engine.
            payload = b"""
            self.onmessage=({data})=>{
              if (data.init.engine.includes('/lite.')) {
                self.onmessage=({data})=>self.postMessage({id:data.id,reply:{needsFullEngine:true}})
                self.postMessage({ready:true})
              } else {
                importScripts('/worker-runtime.js')
                self.onmessage({data})
              }
            }"""
        elif self.path == "/interrupt/worker-runtime.js" and self.server.interrupt:
            self.server.interrupt = False
            payload = b"self.onmessage=()=>postMessage({stage:'downloading'})"
        elif self.path == "/silent/worker-runtime.js":
            payload = b"self.onmessage=()=>{}"
        elif self.path.startswith("/corrupt/lite.wasm") and not self.server.failed:
            self.server.failed = True
            payload = b"broken"
        else:
            self.path = "/" + name
            return super().do_GET()
        self.send_response(200)
        self.send_header(
            "Content-Type",
            "text/javascript"
            if name.endswith(".js")
            else "application/octet-stream"
            if name
            else "text/html",
        )
        self.send_header("Cache-Control", "no-store")
        self.send_header("Content-Length", str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)


def check_startup_cancellation(page):
    # Keep the client alive. Disposing it in this test would hide an orphan
    # worker left behind by a host that cancelled its last pending request.
    result = page.evaluate("""async () => {
      const {createWorkerEngine} = await import('./worker.js')
      const controller = new AbortController()
      window.client = createWorkerEngine({
        assets: './interrupt/',
        onStage(stage) { if (stage === 'downloading') controller.abort() }
      })
      try { await client.capabilities({signal: controller.signal}) }
      catch (error) { return error.code }
    }""")
    assert result == "cancelled"
    deadline = time.monotonic() + 2
    while page.workers and time.monotonic() < deadline:
        page.wait_for_timeout(20)
    assert not page.workers, "Cancelled startup retained a worker"
    assert page.evaluate("""async () => {
      try { return (await client.capabilities()).maxNodes }
      finally { client.dispose() }
    }""") == 40


probe = r"""
async () => {
 const {createWorkerEngine}=await import('./worker.js')
 const {createSession}=await import('./session.js')
 const results={}
 const run=async (path,fn,timeout=8000)=>{
   const stages=[]
   const api=createWorkerEngine({assets:'./'+path,timeout,onStage:s=>stages.push(s)})
   try { await fn(api,stages) } finally {api.dispose()}
 }
 const doc=(api,n)=>api.open('nodes:\n  scene:\n    shape: composite\n    parts:\n'+Array.from({length:n},(_,i)=>
    '      - {id: n'+i+', shape: rectangle, offset: {wx: '+(i%8)*180+', wy: '+Math.floor(i/8)*150+'}, geom: {w: 120, d: 100, h: 25}}').join('\n'),{format:'yaml'})
 async function rejects(fn,code){
   try{await fn()}catch(e){if(e.code===code)return e;throw e}
   throw Error('Expected '+code)
 }
 await run('',async api=>{
   const caps=await api.capabilities()
   for(const count of [3,9,40,41,200]){
     const source=doc(api,count)
     const start=performance.now()
     if(count<=40){
       const result=await api.render(source)
       if(result.nodes.length!==count)throw Error('Incomplete diagram')
     }else{
       const e=await rejects(()=>api.render(source),'limitExceeded')
       if(!e.message.includes('CLI'))throw Error('No recovery hint')
     }
     results[count]=Math.round(performance.now()-start)
   }
   const raw=doc(api,3).source+'\n#'
   const exact=raw.padEnd(caps.maxSourceBytes,'a')
   api.open(exact,{format:'yaml'})
   await rejects(()=>api.open(exact+'中',{format:'yaml'}),'limitExceeded')
   const changes=[]
   const session=createSession({engine:api,document:doc(api,3),version:'1',documentId:'probe',notify:e=>{if(e.type==='change')changes.push(e.revision)}})
   const tasks=Array.from({length:10},(_,i)=>session.edit([{kind:'set-field',target:'node',id:'n0',fields:{label:'revision'+i}}]))
   const attempts=await Promise.allSettled(tasks)
   if(attempts.slice(0,9).some(x=>x.reason?.code!=='cancelled') || !session.snapshot().document.source.includes('revision9') || changes.join(',')!=='1')throw Error('Stale response')
   session.dispose()
   results.latest='revision9'
 })
 await run('silent',async api=>{
   const error=await rejects(()=>api.capabilities(),'runtimeFailed')
   results.silent=error.message
 },300)
 await run('corrupt',async api=>{
   await rejects(()=>api.capabilities(),'runtimeFailed')
   const retry=await api.capabilities()
   results.recovery=retry.maxNodes===40
 })
 await run('upgrade',async (api,stages)=>{
   const next=await api.edit(doc(api,3),[{kind:'move',target:'node',id:'n0',dwx:25,dwy:0}])
   const after=await api.render(next)
   if(after.model.find(n=>n.id==='n0').x!==25 || stages.filter(v=>v==='loading-full').length!==1)
     throw Error('Repeated or missing edit on engine upgrade')
   results.upgrade=stages
 })
 return results
}
"""

with (
    ThreadingHTTPServer(("127.0.0.1", 0), partial(Fixture, directory=assets)) as server,
    sync_playwright() as p,
):
    threading.Thread(target=server.serve_forever, daemon=True).start()
    for name in ("chromium", "webkit", "firefox"):
        server.failed = False
        server.interrupt = True
        browser = getattr(p, name).launch()
        page = browser.new_page()
        page.goto(f"http://127.0.0.1:{server.server_port}/")
        check_startup_cancellation(page)
        result = page.evaluate(probe)
        result["cancelAndRestart"] = True
        print(name, browser.version, json.dumps(result), flush=True)
        assert result["recovery"] and "timed out" in result["silent"]
        browser.close()
    server.shutdown()
