"""Compare five cable revisions with the native CLI, including rejected edits."""

import json
import os
import subprocess
import threading
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

from playwright.sync_api import sync_playwright

script = Path(__file__)
assets = Path(os.getenv("OUT_DIR", script.resolve().parents[2] / "dist/sdk"))
print("engine case endpoints verify policy edited_sha256")
cases = json.loads(subprocess.check_output(["node", script.with_suffix(".mjs")]))
probe = """async cases=>{
const {createWorkerEngine}=await import('./worker.js')
const engine=createWorkerEngine({assets:'./'})
const hash=async s=>Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',new TextEncoder().encode(s)))).map(n=>n.toString(16).padStart(2,'0')).join('')
try{
 const ops=(await engine.capabilities()).operations
 const result=[]
 for(const {source,rename} of cases){
  const doc=engine.open(source)
  for(const op of ['review','verify','animateChanges']){
    if(ops.includes(op))throw Error('Unexpected capability '+op)
    const code=await engine[op](doc,doc).then(()=>null,e=>e.code)
    if(code!=='unsupported')throw Error('Missing explicit fallback for '+op)
  }
  const views=[]
  for(const projection of ['top','iso'])views.push(await hash((await engine.render(doc,{projection})).svg))
  const edit=await engine.edit(doc,[rename])
  const invalid=await engine.edit(doc,[rename,{...rename,id:'unknown'}]).then(()=>true,e=>!!e.source)
  if(invalid||doc.source!==source)throw Error('Invalid batch leaked a candidate')
  result.push({views,edited:await hash(edit.source)})
 }
 return result
}finally{engine.dispose()}
}"""
with (
    ThreadingHTTPServer(
        ("127.0.0.1", 0), partial(SimpleHTTPRequestHandler, directory=assets)
    ) as server,
    sync_playwright() as pw,
):
    threading.Thread(target=server.serve_forever, daemon=True).start()
    for name in ["chromium", "webkit", "firefox"]:
        browser = getattr(pw, name).launch()
        page = browser.new_page()
        page.goto(f"http://127.0.0.1:{server.server_port}/")
        results = page.evaluate(probe, cases)
        for case, actual in zip(cases, results, strict=True):
            assert actual == case["expected"], (
                name,
                case["name"],
                actual,
                case["expected"],
            )
            print(
                name,
                case["name"],
                case["endpoint"],
                case["verification"],
                case["policy"],
                actual["edited"],
            )
        browser.close()
    server.shutdown()
