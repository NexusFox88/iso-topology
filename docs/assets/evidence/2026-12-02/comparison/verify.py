"""Artifact verification: exact graph/labels, native renderer, SVG and handoff.
The text parsers accept the flat task syntax, not arbitrary D2/Mermaid programs.
Unknown declarations are failures to verify, not inferred successes.
"""
import pathlib,json,re,subprocess,xml.etree.ElementTree as ET,yaml,statistics
ROOT=pathlib.Path(__file__).resolve().parent
EXT={'iso':'yaml','d2':'d2','mermaid':'mmd'}
NODES={'A':{'user':'User','api':'API','db':'Database'},'B':dict(docs='Docs',etl='ETL',embedder='Embedder',vector='Vector DB',app='App',retriever='Retriever',llm='LLM'),'C1':dict(user='User',api='API',db='Database',cache='Cache'),'C2':dict(user='User',api='Public API',db='Database',cache='Cache',monitor='Monitor')}
EDGES={'A':{('user','api'),('api','db')},'B':{('docs','etl'),('etl','embedder'),('embedder','vector'),('app','retriever'),('retriever','llm'),('retriever','vector')},'C1':{('user','api'),('api','db'),('api','cache'),('cache','db')},'C2':{('user','api'),('api','db'),('api','cache'),('cache','db'),('api','monitor')}}
def parse(tool,s):
 nodes={};edges=[];labels={};unknown=[]
 if tool=='iso':
  doc=yaml.safe_load(s)
  def walk(obj):
   if isinstance(obj,dict):
    if 'id' in obj and 'shape' in obj:nodes[obj['id']]=obj.get('label')
    for e in obj.get('connectors',[]):
     pair=(e.get('from'),e.get('to'));edges.append(pair);labels[pair]=e.get('label');
     if e.get('arrow') not in ['triangle','arrow']:unknown.append('undirected connector')
    for v in obj.values():walk(v)
   elif isinstance(obj,list):
    for x in obj:walk(x)
  walk(doc)
 else:
  for line in s.splitlines():
   line=line.strip().rstrip(';')
   if not line or line.startswith(('#','%%')) or re.fullmatch(r'(direction:\s*(right|down)|flowchart\s+(LR|TD|TB))',line):continue
   if tool=='d2':
    m=re.fullmatch(r'(\w+)\s*->\s*(\w+)(?:\s*:\s*(.+))?',line)
    if m:a,b,l=m.groups();edges.append((a,b));labels[a,b]=l.strip('"') if l else None;continue
    m=re.fullmatch(r'(\w+):\s*(.+)',line)
    if m:nodes[m[1]]=m[2].strip('"');continue
   else:
    m=re.fullmatch(r'(\w+)\s*-->\s*(?:\|([^|]+)\|\s*)?(\w+)',line)
    if m:a,l,b=m.groups();edges.append((a,b));labels[a,b]=l;continue
    m=re.fullmatch(r'(\w+)\[\s*["\']?([^\]"\']+)["\']?\s*\]',line)
    if m:nodes[m[1]]=m[2];continue
   unknown.append(line)
 return nodes,edges,labels,unknown
records=[]
for f in sorted((ROOT/'runs').glob('*/*/result.json')):
 result=json.loads(f.read_text());tool=result['tool'];stages=[]
 for turn in result['turns']:
  stage=turn['stage'];p=f.parent/stage;checks={};detail={}
  try:
   source=p/('scene.'+EXT[tool]);s=source.read_text();nodes,edges,labels,unknown=parse(tool,s)
   checks['client_completed']=turn['status']==0
   checks['exact_ids_labels']=nodes==NODES[stage]
   checks['exact_directed_edges']=set(edges)==EDGES[stage] and len(edges)==len(EDGES[stage])
   checks['syntax_understood']=not unknown
   checks['required_edge_labels']=stage=='B' or (labels.get(('user','api'))=='HTTPS' and labels.get(('api','db'))=='query')
   checks['comment_preserved']=stage not in ['C1','C2'] or 'Keep this maintainer comment.' in s
   svg=p/('out/topology.svg' if tool=='iso' else 'out.svg');root=ET.parse(svg).getroot();svgtext=' '.join(root.itertext())
   checks['svg_exists']=root.tag.endswith('svg') and svg.stat().st_size>100
   checks['svg_labels_present']=all(v in svgtext for v in NODES[stage].values())
   if tool=='iso':
    val=subprocess.run([str(ROOT/'isotopo'),'validate',str(source)],capture_output=True,text=True);checks['native_validation']=val.returncode in [0,2];detail['native_validation']=val.stdout
    checks['source_matches_export']=s==(p/'out/topology.yaml').read_text()
    seen={(e.attrib['data-from'],e.attrib['data-to']) for e in root.iter() if 'data-from' in e.attrib and 'data-to' in e.attrib};checks['svg_edges']=seen==EDGES[stage]
   elif tool=='d2':
    val=subprocess.run(['/opt/homebrew/bin/d2','validate',str(source)],capture_output=True,text=True);checks['native_validation']=val.returncode==0;detail['native_validation']=val.stdout+val.stderr
    seen=[e for e in root.iter() if e.tag.endswith('path') and 'connection' in e.attrib.get('class','') and 'marker-end' in e.attrib];checks['svg_edges']=len(seen)==len(EDGES[stage])
   else:
    seen=[e for e in root.iter() if e.tag.endswith('path') and 'flowchart-link' in e.attrib.get('class','') and 'marker-end' in e.attrib];checks['svg_edges']=len(seen)==len(EDGES[stage])
   events=[json.loads(l) for l in (f.parent/f'{stage}-events.jsonl').read_text().splitlines() if l.startswith('{')]
   calls=[e['item'] for e in events if e.get('type')=='item.completed' and e.get('item',{}).get('type')=='command_execution'];detail['command_invocations']=len(calls)
   signatures={'iso':'isotopo render','d2':'/opt/homebrew/bin/d2','mermaid':'mmdc'}
   checks['renderer_invoked']=any(signatures[tool] in c.get('command','') and c.get('exit_code')==0 for c in calls)
   detail.update(nodes=nodes,edges=edges,unparsed=unknown)
  except Exception as e:checks['verification_exception']=False;detail['error']=str(e)
  stages.append({'stage':stage,'seconds':turn['seconds'],'checks':checks,'pass':all(checks.values()),'details':detail})
 if result['task']=='C': result['handoff_verified']=bool(result.get('handoff',{}).get('changed'))
 result['stages']=stages;result['artifact_pass']=all(x['pass'] for x in stages) and result.get('handoff_verified',True);records.append(result)
(ROOT/'verification.json').write_text(json.dumps(records,indent=2))
summary={}
for tool in ['iso','d2','mermaid']:
 rows=[r for r in records if r['tool']==tool]
 summary[tool]={'runs':len(rows),'artifact_pass':sum(r['artifact_pass'] for r in rows),'median_task_seconds':round(statistics.median([r['seconds'] for r in rows]),2) if rows else None,'by_task':{task:{'runs':sum(r['task']==task for r in rows),'pass':sum(r['artifact_pass'] for r in rows if r['task']==task),'seconds':[r['seconds'] for r in rows if r['task']==task]} for task in ['A','B','C']}}
(ROOT/'summary.json').write_text(json.dumps(summary,indent=2));print(json.dumps(summary,indent=2))
for r in records:
 if not r['artifact_pass']:print(r['tool'],r['task'],r['repeat'],[(s['stage'],[k for k,v in s['checks'].items() if not v],s['details'].get('error'),s['details'].get('unparsed')) for s in r['stages'] if not s['pass']])
