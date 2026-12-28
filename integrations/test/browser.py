"""Smoke-test the packaged browser engine against the published C17 project."""
import hashlib
import json
import os
import threading
from functools import partial
from pathlib import Path
from http.server import ThreadingHTTPServer, SimpleHTTPRequestHandler
from playwright.sync_api import sync_playwright

root = Path(__file__).resolve().parents[2]
assets = Path(os.getenv("OUT_DIR", root / "dist/sdk"))
fixture = root / "docs/assets/office-network"
text = (fixture / "office-network.isotopo.json").read_text()
expected = [hashlib.sha256((fixture / name).read_bytes()).hexdigest() for name in ("office-network.svg", "office-network-flat.svg")]


class Quiet(SimpleHTTPRequestHandler):
    def log_message(self, *args):
        pass


probe = """
async source => {
 const {createWorkerEngine} = await import('./worker.js')
 const stages = []
 const start = performance.now()
 const api = createWorkerEngine({assets:'./', onStage:stage=>stages.push([stage,Math.round(performance.now()-start)])})
 const project = api.open(source)
 const hashes = []
 try {
   const caps=await api.capabilities()
   for(const projection of ['iso','top']){
     const result=await api.render(project,{projection})
     const digest=await crypto.subtle.digest('SHA-256',new TextEncoder().encode(result.svg))
     hashes.push([...new Uint8Array(digest)].map(b=>b.toString(16).padStart(2,'0')).join(''))
     stages.push([projection,Math.round(performance.now()-start)])
   }
   let invalid
   try{await api.render(project,{projection:'flat'})}catch(e){invalid=[e.code,e.path]}
   const edit=await api.edit(project,[{kind:'set-field',target:'node',id:'build',fields:{label:'Runner 02'}}])
   return {caps, stages, hashes, invalid, edited:edit.source.includes('Runner 02') && source===project.source}
 } catch(e) {return {error:e.message, stages}} finally {api.dispose()}
}
"""
if __name__ == "__main__":
    failed = []
    with ThreadingHTTPServer(("127.0.0.1", 0), partial(Quiet, directory=assets)) as server, sync_playwright() as p:
        threading.Thread(target=server.serve_forever,daemon=True).start()
        for name in ("chromium", "firefox", "webkit"):
            engine = getattr(p,name).launch()
            try:
                page = engine.new_page()
                page.goto(f"http://127.0.0.1:{server.server_port}/")
                result = page.evaluate(probe,text)
                print(name,engine.version,json.dumps(result),flush=True)
                if not (result.get("hashes")==expected and result.get("edited") and result.get("invalid")==["invalidInput","projection"]):
                    failed.append(name)
            finally:
                engine.close()
        server.shutdown()
    if failed:
        raise SystemExit("Bridge smoke failed for "+", ".join(failed))
