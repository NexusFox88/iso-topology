from pathlib import Path
import json,xml.etree.ElementTree as E,hashlib
r=Path(__file__).parent
out=[]
def rgb(h):return 'rgb('+', '.join(str(int(h[i:i+2],16)) for i in (1,3,5))+')'
for c in json.loads((r/'cases.json').read_text()):
 d=r/c['id'];doc=json.loads((d/'source.json').read_text());nodes={};groups={}
 def walk(n):
  if 'parts' in n:
   groups[n['id']]=set(x['id'] for x in n['parts'])
   for child in n['parts']:walk(child)
  else:nodes[n['id']]=n
 for n in doc['nodes']['scene']['parts']:walk(n)
 expected=set(map(tuple,c['edges']));assert len(nodes)==len(c['nodes'])
 svg=E.parse(d/'iso/topology.svg').getroot();mer=E.parse(d/'mermaid.svg').getroot()
 native={(x.get('data-from').split('.')[0],x.get('data-to').split('.')[0]) for x in svg.iter() if x.get('data-connector') is not None and x.get('data-from')}
 assert native==expected,(c['id'],native)
 m_nodes=[x for x in mer.iter() if x.get('id','').startswith('diagram-flowchart-')]
 assert len(m_nodes)==len(nodes)
 for id,n in nodes.items():
  mn=next(x for x in m_nodes if x.get('id','').startswith('diagram-flowchart-'+id+'-'))
  assert ''.join(mn.itertext()).replace('\n','').strip()==n['label']
  assert n['label'] in ''.join(svg.itertext())
 for id,members in groups.items():
  cluster=next(x for x in mer.iter() if x.get('id')=='diagram-'+id)
  import re
  block=(d/'source.mmd').read_text().split(' subgraph '+id+'[',1)[1].split(' end',1)[0]
  authored_members=set(re.findall(r'^ ([a-z][a-z0-9_]*)@',block,re.M))
  assert authored_members==members
 medges=[x for x in mer.iter() if 'flowchart-link' in x.get('class','').split()]
 assert len(medges)==len(expected)
 for a,b in expected:assert any(x.get('id','').startswith('diagram-L_'+a+'_'+b+'_') for x in medges)
 styles=json.loads((d/'mermaid-styles.json').read_text())
 for id,n in nodes.items():
  actual=next(x for x in styles['nodes'] if x['id'].startswith('diagram-flowchart-'+id+'-'))
  assert rgb(n['style']['palette']['top']) in actual['fills'],(id,'fill')
  assert all(x['fill']==rgb(n['style']['text']['color']) for x in actual['text']),(id,'ink')
  assert all('Source Sans Pro' in x['font'] for x in actual['text'])
 for e in styles['edges']:
  assert e['color']==rgb(doc['nodes']['scene']['connectors'][0]['stroke']['color'])
  assert e['width']=='3.2px'
 axis_segments=0
 for e in svg.iter():
  if not e.get('data-route'):continue
  points=[list(map(float,v.split(','))) for v in e.get('data-route').split()]
  for a,b in zip(points,points[1:]):
   dx,dy=b[2]-a[2],b[3]-a[3]
   assert min(abs(dx),abs(dy))<=.002,(c['id'],'non-axis route',a,b)
   axis_segments+=1
 report=json.loads((d/'iso/report.json').read_text());metrics=report['readability']
 for k in ['occlusions','body_occlusions','crossings','tunnels','overlaps']:assert metrics[k]==0,(c['id'],k)
 out.append({'case':c['id'],'node_count':len(nodes),'edge_count':len(expected),'group_membership':{k:sorted(v) for k,v in groups.items()},'graph_labels_palette_font_edge_width':'passed','isometric_axis_segments_verified':axis_segments,'native_readability':metrics,'retained_warnings':report['defects'],'hashes':{str(p.relative_to(r)):hashlib.sha256(p.read_bytes()).hexdigest() for p in [d/'source.json',d/'source.mmd',d/'mermaid.svg',d/'iso/topology.svg']}})
(r/'verification.json').write_text(json.dumps(out,indent=2)+'\n');print('PASS: graph, labels, groups, palettes, fonts, edge widths and recorded route metrics for all 3 cases.')
