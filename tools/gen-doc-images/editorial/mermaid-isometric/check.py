#!/usr/bin/env python3
"""Verify controlled comparison provenance, graph parity and runnable YAML exports."""
import hashlib,json,struct,subprocess,sys,tempfile,xml.etree.ElementTree as ET
from pathlib import Path
ROOT=Path(__file__).resolve().parents[4]
sys.path.insert(0,str(ROOT/'tools'))
from site_assets import URL, object_key
HERE=Path(__file__).resolve().parent
ASSETS=ROOT/'docs/assets/articles/mermaid-isometric'

def main():
 manifest=json.loads((HERE/'manifest.json').read_text())
 actual={str(p.relative_to(ROOT)) for base in [HERE,ASSETS] for p in base.rglob('*') if p.is_file() and p.name not in {'manifest.json','verification.json'}}
 assert actual==set(manifest['files']), 'Comparison asset inventory changed'
 for name,digest in manifest['files'].items():
  p=ROOT/name; data=p.read_bytes()
  assert hashlib.sha256(data).hexdigest()==digest, f'Stale comparison source/export: {name}'
  if p.suffix=='.svg':
   svg=ET.fromstring(data)
   assert all(e.tag.rsplit('}',1)[-1] not in {'script','pattern'} for e in svg.iter()),name
  if p.suffix=='.png':
   expected=(2200,1240) if 'comparison' in p.stem else (2000,1280)
   assert struct.unpack('>II',data[16:24])==expected,name
 subprocess.run(['python3',str(HERE/'verify.py')],check=True)
 articles=[(ROOT/'docs'/lang/'articles/mermaid-to-isometric-architecture-diagrams.md').read_text() for lang in ('', 'zh')]
 article=articles[0]
 with tempfile.TemporaryDirectory() as temp:
  binary=str(Path(temp)/'isotopo')
  subprocess.run(['go','build','-o',binary,'./cmd/isotopo'],cwd=ROOT,check=True)
  for case in json.loads((HERE/'cases.json').read_text()):
   ident=case['id'];out=Path(temp)/ident
   subprocess.run([binary,'render','--report',str(ASSETS/f'{ident}.yaml'),str(out)],cwd=ROOT,check=True,stdout=subprocess.DEVNULL)
   assert (out/'topology.svg').read_bytes()==(ASSETS/f'{ident}.svg').read_bytes(),f'YAML export differs from reviewed SVG: {ident}'
   assert (ASSETS/f'{ident}.json').read_bytes()==(HERE/ident/'source.json').read_bytes()
   source=URL+object_key(ASSETS/f'{ident}.mmd')
   assert all(f']({source})' in page for page in articles), f'Direct Mermaid source missing: {ident}'
   for ext in ['yaml','svg']:
    assert f'/assets/articles/mermaid-isometric/{ident}.{ext}' in article
   for kind in ['comparison','hero']:
    assert f'/assets/articles/mermaid-isometric/{ident}-{kind}.png' in article
 print('Comparison article: provenance, graph controls and three YAML-to-SVG round trips passed')
if __name__=='__main__':main()
