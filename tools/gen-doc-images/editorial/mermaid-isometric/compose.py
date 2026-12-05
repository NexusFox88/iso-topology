from pathlib import Path
import json,base64,html,xml.etree.ElementTree as E
r=Path(__file__).parent
font=base64.b64encode((r/'font-0.ttf').read_bytes()).decode()
def enc(s):return 'data:image/svg+xml;base64,'+base64.b64encode(s.encode()).decode()
def box(s):return list(map(float,E.fromstring(s).get('viewBox').split()))[2:]
def base(w,h,bg):return f'''<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}"><defs><style>@font-face{{font-family:'Source Sans Pro';src:url(data:font/ttf;base64,{font}) format('truetype');font-weight:600}}text{{font-family:'Source Sans Pro';font-weight:600}}</style></defs><rect width="{w}" height="{h}" fill="{bg}"/>'''
def text(x,y,s,size,color,extra=''):return f'<text x="{x}" y="{y}" font-size="{size}" fill="{color}" {extra}>{html.escape(s)}</text>'
titles={'01-service':('The request is only the beginning.','Client → API → cache, storage and background work.'),'02-rag':('Two paths. One knowledge system.','Document ingestion and live retrieval, connected by a vector store.'),'03-duckdb':('A small engine. A complete workflow.','Files in. Exploration, dashboards and exports out.')}
features={'01-service':'A raised API hub · Isometric-axis routing · A compact background-write loop','02-rag':'Two clear flow lanes · Horizontal labels · Separate isometric routing channels','03-duckdb':'A central engine · Thin group platforms · Isometric fan-in + fan-out'}
for c in json.loads((r/'cases.json').read_text()):
 d=r/c['id'];doc=json.loads((d/'source.json').read_text());bg=doc['canvas']['background'];dark=c['id']=='01-service';ink='#DCEBF2' if dark else '#3F372D';muted='#8EADBE' if dark else '#7D7467';line='#294354' if dark else '#D7CDBD';accent=doc['nodes']['scene']['connectors'][0]['stroke']['color'];m=(d/'mermaid.svg').read_text();i=(d/'iso/topology.svg').read_text();title,subtitle=titles[c['id']]
 # Same units-to-pixels scale: node labels and authored stroke width remain comparable.
 mw,mh=box(m);iw,ih=box(i);scale=min(1000/max(mw,iw),760/max(mh,ih))
 s=base(2200,1240,bg)+text(64,58,'ARCHITECTURE STUDIES / '+c['id'][:2],20,muted,'letter-spacing="3"')+text(2136,58,'iso-topology',24,ink,'text-anchor="end"')+text(64,137,title,58,ink)+text(64,185,subtitle,27,muted)
 s+=f'<line x1="64" y1="222" x2="2136" y2="222" stroke="{line}"/><line x1="1100" y1="250" x2="1100" y2="1090" stroke="{line}"/>'
 for x,head,caption,svg,w,h in [(64,'Mermaid','2D · AUTHORED THEME + AUTOMATIC LAYOUT',m,mw,mh),(1150,'iso-topology','2.5D · AUTHORED SPATIAL LAYOUT',i,iw,ih)]:
  s+=text(x,274,head,32,ink)+text(x,310,caption,17,muted,'letter-spacing="1"')
  dw,dh=w*scale,h*scale;s+=f'<image x="{x+(986-dw)/2}" y="{348+(730-dh)/2}" width="{dw}" height="{dh}" href="{enc(svg)}"/>'
 s+=f'<line x1="64" y1="1112" x2="2136" y2="1112" stroke="{line}"/>'+text(64,1163,f'{len(c["nodes"])} components / {len(c["edges"])} directed connections. Same graph, colors, icons and font.',25,ink)+text(64,1202,'Native renderer outputs. Same diagram scale. Editable source included.',21,muted)+text(2136,1202,'github.com/NexusFox88/iso-topology',21,muted,'text-anchor="end"')+'</svg>'
 (r/(c['id']+'-comparison.svg')).write_text(s)
 s=base(2000,1280,bg)+text(64,58,'ISOTOPOLOGY / '+c['id'][:2],20,muted,'letter-spacing="3"')+text(64,140,title,65,ink)+text(64,190,subtitle,28,muted)
 s+=f'<image x="40" y="235" width="1920" height="925" href="{enc(i)}" preserveAspectRatio="xMidYMid meet"/>'
 s+=text(64,1212,features[c['id']],24,muted)+text(1936,1250,'Editable source. Native SVG.',20,muted,'text-anchor="end"')+'</svg>'
 (r/(c['id']+'-hero.svg')).write_text(s)
print('Composed six SVG plates; same scale in each comparison.')
(r/'preview.html').write_text('''<!doctype html><meta charset="utf-8"><style>html,body{margin:0;overflow:hidden}img{display:block}</style><img id="sheet"><script>document.getElementById('sheet').src=new URLSearchParams(location.search).get('file');</script>''')
