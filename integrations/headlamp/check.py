"""Exercise the locally built example without a cluster or an HTTP server."""
from pathlib import Path
from playwright.sync_api import sync_playwright
import sys

root=Path(sys.argv[1])
with sync_playwright() as p:
    b=p.chromium.launch(channel=sys.argv[2] if len(sys.argv)>2 else None)
    page=b.new_page()
    errors=[]
    page.on("pageerror",lambda e:errors.append(str(e)))
    def serve(route):
        f=route.request.url.split("/")[-1]
        if f not in ["index.html","demo.mjs","viewer.mjs"]:
            errors.append("Unexpected request")
            route.abort()
            return
        route.fulfill(path=root/f,content_type="text/html" if f=="index.html" else "text/javascript")
    page.route("**/*",serve)
    page.goto("http://localhost:34343/index.html")
    page.set_default_timeout(3000)
    a,beta=page.locator("iso-kro-viewer").all()
    first=beta.evaluate("v=>[v.selected,v.viewport,v.view]")
    a.locator('button[data-view="top"]').click()
    a.evaluate('v=>v.zoom(1)')
    page.locator('summary').first.click()
    page.locator('details button').first.click()
    assert a.evaluate('v=>v.selected==="north-deployment"&&v.view==="top"')
    assert beta.evaluate("v=>[v.selected,v.viewport,v.view]")==first
    assert page.url=="http://localhost:34343/index.html"
    assert page.evaluate("""async()=>{
      const {mount}=await import('./viewer.mjs')
      const {snapshots}=await import('./demo.mjs')
      const el=document.createElement('div')
      document.body.append(el)
      const subscribed=new Set()
      const add=URL.createObjectURL,drop=URL.revokeObjectURL
      URL.createObjectURL=blob=>{const u=add(blob);subscribed.add(u);return u}
      URL.revokeObjectURL=u=>{subscribed.delete(u);drop(u)}
      for(let i=0;i<20;i++){
        const close=mount(el,snapshots[i%2])
        close()
        if(el.childElementCount||subscribed.size)return false
      }
      mount(el,{allowed:false})
      return !el.querySelector('iso-kro-viewer')&&!subscribed.size
    }""")
    assert not errors,errors
    for w in [320,576,1600]:
        page.set_viewport_size(dict(width=w,height=820))
        assert page.evaluate("document.documentElement.scrollWidth<=innerWidth")
    print("Two isolated views, stable URL, 20 mount and dispose cycles and denied access checked.")
    b.close()
