"""Print flat snapshots with a measured extent and a cross-page cable index."""
import json
import math
import sys
from pathlib import Path
from html import escape
from xml.etree import ElementTree as ET
from playwright.sync_api import sync_playwright
from passive import NS, svg, load


def serialize(data):
    root = ET.Element(f"{{{NS}}}svg")
    nodes = {n["id"] for n in data["nodes"]}
    seen = set()

    def element(parent, tag, **attrs):
        return ET.SubElement(parent, f"{{{NS}}}"+tag, {k.replace("_", "-"):str(v) for k,v in attrs.items()})

    def group(key, **attrs):
        if not isinstance(key, str) or not key or key in seen:
            raise ValueError("Expected unique IDs.")
        seen.add(key)
        return element(root, "g", **attrs)

    for e in data["edges"]:
        if not e["d"] or not {e["from"],e["to"]} <= nodes:
            raise ValueError("Missing route or endpoint.")
        g = group(e["id"], data_edge=e["id"], data_from=e["from"], data_to=e["to"])
        element(g, "path", d=e["d"], stroke="#546c8e", stroke_width=2, fill="none")
        if e.get("label"):
            element(g,"text",x=e["labelX"],y=e["labelY"],font_size=15).text=e["label"]
    for n in data["nodes"]:
        g = group(n["id"], data_node=n["id"])
        x,y,w,h = [float(n[key]) for key in ("x","y","width","height")]
        if not (w>0 and h>0 and all(map(math.isfinite,(x,y,w,h)))):
            raise ValueError("Invalid bounds.")
        element(g, "rect", x=x,y=y,width=w,height=h,fill="#e6f6f5",stroke="#135e63")
        element(g, "text", x=x+w/2,y=y+h/2+5,fill="#143342",font_family="sans-serif",
                text_anchor="middle",font_size=16).text=n["label"] or n["id"]
    return svg(root)


def export(source, out, channel=None):
    if source.stat().st_size>8_388_608:
        raise ValueError("Select a smaller snapshot.")
    if source.suffix == ".svg":
        root=load(source)
        raw=svg(root)
        label=root.get("aria-label")
    else:
        data=json.loads(source.read_text())
        raw=serialize(data)
        label=data.get("filter")
    if not label:
        raise ValueError("Record the current filters in filter or aria-label.")
    with sync_playwright() as p:
        b=p.chromium.launch(channel=channel)
        pg=b.new_page()
        pg.context.set_offline(True)
        pg.set_content('<meta http-equiv="Content-Security-Policy" content="default-src \'none\';style-src \'unsafe-inline\'">'+raw)
        extent=pg.evaluate("""async()=>{
          await document.fonts.ready
          const root=document.querySelector('svg')
          const items=Array.from(root.querySelectorAll('[data-node],[data-edge]')).map(el=>{
             const r=el.getBBox(),d=el.dataset
             if(el.parentElement!==root||(!r.width&&!r.height))throw Error('Use direct SVG children with graph coordinates.')
             if(el.hasAttribute('transform'))throw Error('Flatten camera transforms before export.')
             return {...d,x:r.x,y:r.y,w:r.width,h:r.height}
          })
          const size=Math.min(...Array.from(root.querySelectorAll('text'),el=>parseFloat(getComputedStyle(el).fontSize)))
          const stroke=Math.max(2,...Array.from(root.querySelectorAll('*'),el=>parseFloat(getComputedStyle(el).strokeWidth)))
          const {x,y,width,height}=root.getBBox(), pad=stroke*2+14
          return {items,size,view:[x-pad,y-pad,width+pad*2,height+pad*2]}
        }""")
        x,y,w,h=extent["view"]
        nodes={i["node"]:i for i in extent["items"] if "node" in i}
        edges={i["edge"]:i for i in extent["items"] if "edge" in i}
        if not nodes or len(nodes)+len(edges)!=len(extent["items"]) or set(nodes)&set(edges):
            raise ValueError("Use distinct node and edge groups.")
        if any(e.get("from") not in nodes or e.get("to") not in nodes for e in edges.values()):
            raise ValueError("Missing endpoint.")
        root=ET.fromstring(raw)
        root.set("aria-label",label)
        root.set("viewBox"," ".join(map(str,extent["view"])))
        root.set("width",str(w))
        root.set("height",str(h))
        whole=svg(root)
        scale=max(1,12/(extent["size"] or 16))
        tw,th=980/scale,605/scale
        # Repeat a seam on both sheets so a label at a cut remains legible.
        dx,dy=tw*.78,th*.80
        cols=1+math.ceil(max(0,w-tw)/dx)
        rows=1+math.ceil(max(0,h-th)/dy)
        if cols*rows>120:
            raise ValueError("Choose a smaller region.")
        def pages(item):
            return [1+r*cols+c for r in range(rows) for c in range(cols)
                    if x+c*dx+tw>=item["x"] and x+c*dx<=item["x"]+item["w"]
                    and y+r*dy+th>=item["y"] and y+r*dy<=item["y"]+item["h"]]
        ref={k:pages(v) for k,v in nodes.items()}
        if not all(ref.values()):
            raise ValueError("Object outside the measured drawing.")
        style="""<style>@page{size:A4 landscape;margin:12mm}body{margin:0;font:11pt/1.4 sans-serif;color:#17334d}
        section{break-before:page}section:first-child{break-before:auto}p{margin:6px 0}
        li{font-size:10pt;overflow-wrap:anywhere;break-inside:avoid}</style>"""
        doc=[style]
        index=[]
        for r in range(rows):
            for c in range(cols):
                num=1+r*cols+c
                root.set("viewBox",f"{x+c*dx} {y+r*dy} {tw} {th}")
                root.set("width","980")
                root.set("height","605")
                doc.append(f'<section><p>{escape(label)} · Sheet {num} of {cols*rows} · Row {r+1} / Column {c+1}</p>{svg(root)}</section>')
        for k,v in nodes.items():
            related=[]
            for key,e in edges.items():
                if k in (e["from"],e["to"]):
                    other=e["to"] if k==e["from"] else e["from"]
                    related.append(f'{key} ↔ {other} · sheets {ref[other]}')
            index.append(f'<li>{escape(k)} · {ref[k]} — {escape(", ".join(related))}</li>')
        doc.append('<section><h2>Endpoint index</h2><ol>'+''.join(index)+'</ol></section>')
        pg.set_content(''.join(doc))
        pdf=pg.pdf(prefer_css_page_size=True,print_background=True)
        b.close()
    out.mkdir()
    (out/"map.svg").write_text(whole)
    (out/"sheets.pdf").write_bytes(pdf)
    (out/"coverage.json").write_text(json.dumps(dict(filters=label,view=extent["view"],nodes=ref,
        edges={k:dict(source=e["from"],target=e["to"]) for k,e in edges.items()},sheets=rows*cols),indent=2))
    print(len(nodes),"nodes",len(edges),"edges",cols*rows,"sheets")


if __name__=="__main__":
    export(Path(sys.argv[1]),Path(sys.argv[2]),*sys.argv[3:])
