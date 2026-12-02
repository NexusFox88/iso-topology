"""Matched client/model/task/time-limit evaluation using existing ChatGPT login."""
import concurrent.futures,hashlib,json,os,pathlib,subprocess,time
ROOT=pathlib.Path(__file__).resolve().parent
TASKS=json.loads((ROOT/'tasks.json').read_text())
ENV=os.environ.copy();ENV.pop('GIT_CONFIG_COUNT',None)
BINS={'baseline':ROOT.parent/'W1-installation/isotopo-mcp','retest':ROOT/'isotopo-mcp-retest'}
RUNROOT=pathlib.Path('/evaluation/regression');RUNROOT.mkdir(exist_ok=True)
def run(job):
 phase,task,repeat=job;run=RUNROOT/phase/f"{task['id']}-r{repeat}";evidence=ROOT/'codex'/phase/run.name;evidence.mkdir(parents=True,exist_ok=True)
 if (evidence/'result.json').exists():return 'Already recorded '+str(evidence)
 run.mkdir(parents=True,exist_ok=True)
 if task['id']!='T1':(run/'scene.yaml').write_bytes((ROOT/'seeds'/f"{task['id']}.yaml").read_bytes())
 prompt=task['prompt']+'\nProduct integration test. Work only in this directory. Discover isotopo MCP capabilities before authoring. Use MCP for validation/rendering. No delegation, websites, installs, configuration changes or credential access. Report exact output paths and unresolved issues honestly.'
 (evidence/'prompt.txt').write_text(prompt)
 cmd=['codex','exec','--ignore-user-config','--ephemeral','--skip-git-repo-check','--approve-for-me','-C',str(run),'-m','gpt-6-astra','-c','model_reasoning_effort="medium"','-c','mcp_servers.isotopo.command='+json.dumps(str(BINS[phase])),'--json',prompt]
 start=time.monotonic()
 with (evidence/'events.jsonl').open('w') as out,(evidence/'stderr.txt').open('w') as err:
  try:
   p=subprocess.run(cmd,env=ENV,stdin=subprocess.DEVNULL,stdout=out,stderr=err,timeout=240);status=p.returncode
  except subprocess.TimeoutExpired:status='timeout'
 record={'client':'codex-cli 0.162.1','requested_model':'gpt-6-astra','reasoning_effort':'medium','phase':phase,'task':task['id'],'repeat':repeat,'status':status,'timeout_seconds':240,'seconds':round(time.monotonic()-start,2),'binary_sha256':hashlib.sha256(BINS[phase].read_bytes()).hexdigest(),'workdir':str(run),'auth':'existing ChatGPT login; no MiniMax API usage','scene_exists':(run/'scene.yaml').exists(),'svg_exists':(run/'out/topology.svg').exists()}
 for name in ['scene.yaml','out/topology.svg','out/topology.yaml']:
  f=run/name
  if f.exists():
   d=evidence/name;d.parent.mkdir(exist_ok=True);d.write_bytes(f.read_bytes())
 (evidence/'result.json').write_text(json.dumps(record,indent=2));return record
jobs=[(phase,task,repeat) for repeat in [1,2,3] for task in TASKS for phase in ['baseline','retest']]
with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:
 for result in pool.map(run,jobs):print(json.dumps(result),flush=True)
