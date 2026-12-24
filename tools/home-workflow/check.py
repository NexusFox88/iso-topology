#!/usr/bin/env python3
"""Check the real Studio handoff used by the queue-edit tutorial."""
import json,re,subprocess,tempfile
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2]
old=json.loads((ROOT/'docs/assets/articles/queue-edit/after.isotopo.json').read_text())
new=json.loads((ROOT/'docs/assets/home-workflow/studio-project.isotopo.json').read_text())
for key,value in old['layout_state']['positions'].items():
 if key!='queue': assert new['layout_state']['positions'][key]==value,key
assert 'label: "Job queue"' in new['source']
assert new['layout_state']['positions']['queue']!=old['layout_state']['positions']['queue']
def omit(source): return re.sub(r'    - id: queue\n.*?(?=    - id: worker\n)','',source,flags=re.S)
assert omit(old['source'])==omit(new['source'])
with tempfile.TemporaryDirectory() as directory:
 out=Path(directory);binary=out/'isotopo'
 subprocess.run(['go','build','-o',str(binary),'./cmd/isotopo'],cwd=ROOT,check=True)
 for src,dest in [(ROOT/'docs/assets/home-workflow/studio-project.isotopo.json',out/'first'),(out/'first/project.isotopo.json',out/'reopened')]:
  subprocess.run([str(binary),'design',str(src),str(dest)],cwd=ROOT,check=True)
 assert (out/'first/topology.svg').read_bytes()==(out/'reopened/topology.svg').read_bytes()
print('PASS: Studio changes only Queue; saved project reopens to the identical SVG.')
