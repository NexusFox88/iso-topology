"""Check artifacts independently of the client success message."""
import json,pathlib,subprocess,yaml
ROOT=pathlib.Path(__file__).resolve().parent
CLI=ROOT.parent/'W1-installation/isotopo'
def graph(doc):
 nodes={};edges=[]
 def walk(x):
  if isinstance(x,dict):
   if 'id' in x and 'shape' in x:nodes[x['id']]=x
   for e in x.get('connectors',[]):edges.append((e.get('from'),e.get('to'),e.get('label')))
   for v in x.values():walk(v)
  elif isinstance(x,list):
   for v in x:walk(v)
 walk(doc);return nodes,edges
records=[]
for result in sorted((ROOT/'codex').glob('*/*/result.json')):
 d=json.loads(result.read_text());p=result.parent;checks={};details={}
 try:
  source=(p/'scene.yaml').read_text();doc=yaml.safe_load(source);nodes,edges=graph(doc)
  checks['client_completed']=d['status']==0
  checks['source_matches_export']=source==(p/'out/topology.yaml').read_text()
  checks['svg_written']=(p/'out/topology.svg').stat().st_size>100
  validation=subprocess.run([str(CLI),'validate',str(p/'scene.yaml')],capture_output=True,text=True)
  checks['no_validation_errors']=validation.returncode in [0,2]
  details['validation']=validation.stdout+validation.stderr
  if d['task']=='T1':
   checks['required_nodes']=all(nodes.get(k,{}).get('label')==v for k,v in {'user':'User','api':'API Gateway','db':'Database'}.items())
   checks['required_edges']={('user','api','HTTPS'),('api','db','query')}<=set(edges)
   checks['automatic_layout']=doc['nodes']['scene'].get('layout',{}).get('mode')=='auto'
  else:
   seed=(ROOT/'seeds'/f"{d['task']}.yaml").read_text();original_nodes,original_edges=graph(yaml.safe_load(seed))
   checks['existing_ids_labels']=all(k in nodes and nodes[k].get('label')==v.get('label') for k,v in original_nodes.items())
   checks['existing_edges']=set(original_edges)<=set(edges)
   if d['task'] in ['T2','T3']:
    checks['existing_node_fields']=all(nodes.get(k)==v for k,v in original_nodes.items())
    checks['comment_preserved']='# Keep this maintainer comment.' in source
    k,label,extra=('cache','Cache',{('api','cache'),('cache','db')}) if d['task']=='T2' else ('monitor','Monitoring',{('api','monitor')})
    checks['new_node']=nodes.get(k,{}).get('label')==label
    checks['new_edges']=extra<={(a,b) for a,b,_ in edges}
  events=[json.loads(l) for l in (p/'events.jsonl').read_text().splitlines() if l.strip().startswith('{')]
  calls=[e['item'] for e in events if e.get('type')=='item.completed' and e.get('item',{}).get('type')=='mcp_tool_call']
  checks['mcp_validation_and_render']={'iso_validate','iso_render'}<={c['tool'] for c in calls}
  details['mcp_calls']=len(calls);details['capability_response_bytes']=sum(len(json.dumps(c.get('result'),ensure_ascii=False).encode()) for c in calls if c['tool']=='iso_capabilities')
  details['final_message']='\n'.join(e['item']['text'] for e in events if e.get('type')=='item.completed' and e.get('item',{}).get('type')=='agent_message')[-6000:]
 except Exception as exc:checks['verification_exception']=False;details['exception']=str(exc)
 records.append({**d,'checks':checks,'artifact_pass':bool(checks) and all(checks.values()),'details':details})
(ROOT/'codex-artifact-verification.json').write_text(json.dumps(records,ensure_ascii=False,indent=2))
for phase in ['baseline','retest']:
 rows=[x for x in records if x['phase']==phase];print(phase,len(rows),'pass',sum(x['artifact_pass'] for x in rows))
 for row in rows:
  if not row['artifact_pass']:print(row['task'],row['repeat'],[k for k,v in row['checks'].items() if not v])
