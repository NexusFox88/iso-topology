"""Predeclared 3 tools x 3 tasks x 3 repeats; C has two independent turns.
No scoring based on model claims. Evaluation is in verify.py.
"""
import concurrent.futures, hashlib, json, os, pathlib, shutil, subprocess, sys, time
ROOT = pathlib.Path(__file__).resolve().parent
TOOLCHAIN = ROOT.parent / 'toolchain'
ENV = os.environ.copy(); ENV.pop('GIT_CONFIG_COUNT', None)
CONFIG = {'executablePath': '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', 'args': ['--no-sandbox']}
(ROOT/'puppeteer.json').write_text(json.dumps(CONFIG))
BIN = {'iso': str(ROOT/'isotopo'), 'd2': '/opt/homebrew/bin/d2', 'mermaid': str(ROOT/'mmdc')}
EXT = {'iso':'yaml','d2':'d2','mermaid':'mmd'}
SEED = {
 'iso': '''# Keep this maintainer comment.
nodes:
  scene:
    shape: composite
    layout: {mode: auto, gap: 2.5}
    parts:
      - {id: user, shape: person, label: User, geom: {w: 60, d: 60, h: 70}}
      - {id: api, shape: rectangle, label: API, geom: {w: 120, d: 90, h: 28}}
      - {id: db, shape: cylinder, label: Database, geom: {w: 90, d: 90, h: 50}}
    connectors:
      - {from: user, to: api, label: HTTPS, routing: orthogonal, arrow: triangle}
      - {from: api, to: db, label: query, routing: orthogonal, arrow: triangle}
''',
 'd2': '# Keep this maintainer comment.\ndirection: right\nuser: User\napi: API\ndb: Database\nuser -> api: HTTPS\napi -> db: query\n',
 'mermaid': '%% Keep this maintainer comment.\nflowchart LR\n  user["User"]\n  api["API"]\n  db["Database"]\n  user -->|HTTPS| api\n  api -->|query| db\n'
}
TASK = {
 'A': 'Create User (id user) -> API (api) -> Database (db). Label the directed edges HTTPS and query respectively. Exactly these 3 nodes and 2 edges.',
 'B': 'Create a logical RAG diagram, not a deployment diagram. Nodes: Docs (docs), ETL (etl), Embedder (embedder), Vector DB (vector), App (app), Retriever (retriever), LLM (llm). Directed edges exactly: docs -> etl, etl -> embedder, embedder -> vector, app -> retriever, retriever -> llm, retriever -> vector. No extra nodes or edges.',
 'C1': 'Edit the existing diagram. Add Cache (cache), directed API -> Cache and Cache -> Database. Preserve all existing IDs, labels, directed edges and the maintainer comment. Do not remove the original API -> Database query edge.',
 'C2': 'A maintainer has changed the API label to Public API. Keep that label, all existing IDs, labels, edges and the maintainer comment. Add Monitor (monitor) and the directed API -> Monitor edge. Do not add anything else.'
}
def command(tool, src):
 if tool == 'iso': return f'{BIN[tool]} validate {src}\n{BIN[tool]} render --readable {src} out'
 if tool == 'd2': return f'{BIN[tool]} validate {src}\n{BIN[tool]} {src} out.svg'
 return f'{BIN[tool]} -p {ROOT}/puppeteer.json -i {src} -o out.svg'
def run_turn(tool, task, repeat, stage, work, evidence):
 src = 'scene.'+EXT[tool]
 prompt = f'''Product evaluation. Work only in this directory. Do not delegate, browse websites, install anything, access credentials, or change configuration. Use the existing CLI below. Use the tool's normal representation; native isometric output is NOT a requirement.\nTask: {TASK[stage]}\nWrite/edit {src}, render SVG, and report exact paths and unresolved issues honestly.\nCommands:\n{command(tool,src)}\nMinimal valid syntax example (reference only):\n{SEED[tool]}\nKeep every declared node label as one plain text string. Do not add titles, explanatory notes, new containers or external images. Correct errors within this turn's 240-second budget. Do not claim success without invoking the renderer.'''
 (evidence/f'{stage}-prompt.txt').write_text(prompt)
 cmd = ['codex','exec','--ignore-user-config','--ephemeral','--skip-git-repo-check','--approve-for-me','-C',str(work),'-m','gpt-6-astra','-c','model_reasoning_effort="medium"','--json',prompt]
 start=time.monotonic()
 with (evidence/f'{stage}-events.jsonl').open('w') as out, (evidence/f'{stage}-stderr.txt').open('w') as err:
  try: p=subprocess.run(cmd,env=ENV,stdin=subprocess.DEVNULL,stdout=out,stderr=err,timeout=240,start_new_session=True); status=p.returncode
  except subprocess.TimeoutExpired: status='timeout'
 record={'stage':stage,'status':status,'seconds':round(time.monotonic()-start,2)}
 dest=evidence/stage; dest.mkdir(exist_ok=True)
 for name in [src,'out.svg','out/topology.svg','out/topology.yaml']:
  f=work/name
  if f.exists():
   d=dest/name;d.parent.mkdir(exist_ok=True);shutil.copyfile(f,d)
 return record
def run(job):
 tool,task,repeat=job; evidence=ROOT/'runs'/tool/f'{task}-r{repeat}'; evidence.mkdir(parents=True,exist_ok=True)
 if (evidence/'result.json').exists(): return {'skip':str(evidence)}
 work=pathlib.Path('/evaluation/comparison')/tool/f'{task}-r{repeat}';work.mkdir(parents=True,exist_ok=True)
 src=work/('scene.'+EXT[tool]);records=[];edit=None
 if task=='C':
  src.write_text(SEED[tool]);records.append(run_turn(tool,task,repeat,'C1',work,evidence))
  if src.exists():
   before=src.read_text()
   # Exact label-only controller edit, reported as simulated maintainer handoff.
   import re
   if tool=='iso': after,n=re.subn(r'(label:\s*)([\"\']?)API\2(?=\s*[,\n}])',r'\1Public API',before)
   elif tool=='d2': after,n=re.subn(r'(?m)^(\s*api:\s*)([\"\']?)API\2\s*$',r'\1Public API',before)
   else: after,n=re.subn(r'api\[\s*[\"\']?API[\"\']?\s*\]', 'api["Public API"]', before)
   edit={'kind':'controller label edit, not human participant','matched_labels':n,'changed':n==1}
   if n==1: src.write_text(after)
   (evidence/'handoff-before.txt').write_text(before);(evidence/'handoff-after.txt').write_text(src.read_text())
  records.append(run_turn(tool,task,repeat,'C2',work,evidence))
 else: records.append(run_turn(tool,task,repeat,task,work,evidence))
 record={'tool':tool,'task':task,'repeat':repeat,'client':'codex-cli 0.162.1','model':'gpt-6-astra','reasoning_effort':'medium','time_limit_per_turn':240,'turns':records,'handoff':edit,'seconds':round(sum(x['seconds'] for x in records),2),'auth':'existing ChatGPT login; no MiniMax calls'}
 (evidence/'result.json').write_text(json.dumps(record,indent=2));return record
if __name__=='__main__':
 selected=sys.argv[1:] or ['iso','d2','mermaid']
 jobs=[(tool,task,repeat) for repeat in [1,2,3] for task in ['A','B','C'] for tool in selected]
 with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:
  for record in pool.map(run,jobs): print(json.dumps(record),flush=True)
