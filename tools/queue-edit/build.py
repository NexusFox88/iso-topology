#!/usr/bin/env python3
"""Reproduce an additive queue edit using the current CLI; --write refreshes artifacts."""
import argparse, base64, difflib, json, re, subprocess, tempfile
from pathlib import Path
import xml.etree.ElementTree as ET
ROOT = Path(__file__).resolve().parents[2]
HERE = Path(__file__).resolve().parent
OUT = ROOT / 'docs/assets/articles/queue-edit'

def revise(source):
    assert source.count('    - id: worker\n') == 1
    assert '    - id: queue\n' not in source
    start = source.index('    - from: api.port-front\n')
    end = source.index('    - from: worker.port-back\n', start)
    assert 'to: worker.port-left' in source[start:end]
    source = source[:start] + (HERE/'queue-edges.yaml').read_text() + source[end:]
    return source.replace('    - id: worker\n', (HERE/'queue-node.yaml').read_text()+'    - id: worker\n', 1)

def main():
    parser=argparse.ArgumentParser(description=__doc__);parser.add_argument('--write',action='store_true');args=parser.parse_args()
    def artifact(name, data):
        if isinstance(data,str): data=data.encode()
        if args.write: OUT.mkdir(parents=True,exist_ok=True); (OUT/name).write_bytes(data)
        assert (OUT/name).read_bytes()==data, f'Regenerate {name}'
    with tempfile.TemporaryDirectory() as td:
        tmp=Path(td); binary=tmp/'isotopo'
        subprocess.run(['go','build','-o',str(binary),'./cmd/isotopo'],cwd=ROOT,check=True)
        def design(inp,name):
            dest=tmp/name
            subprocess.run([str(binary),'design',str(inp),str(dest)],check=True)
            return dest,json.loads((dest/'project.isotopo.json').read_text())
        before,bp=design(HERE/'before.yaml','before')
        def check_approach(path):
            report = json.loads((path/'report.json').read_text())
            assert not any(d['kind']=='connector-space' for d in report.get('defects', [])), 'Short arrow approach'
        check_approach(before)
        old=bp['source']; new=revise(old)
        # Preserve the original comments and every unrelated node/connector byte-for-byte.
        without_queue=new.replace((HERE/'queue-node.yaml').read_text(),'')
        assert without_queue[:without_queue.index('    connectors:')]==old[:old.index('    connectors:')]
        assert old.count('    - from: ')==5 and new.count('    - from: ')==6
        old_start=old.index('    - from: api.port-front\n');old_end=old.index('    - from: worker.port-back\n')
        new_start=new.index('    - from: api.port-front\n');new_end=new.index('    - from: worker.port-back\n')
        assert new[new_start:new_end]==(HERE/'queue-edges.yaml').read_text()
        assert new[new_end:]==old[old_end:]
        assert new[new.index('    connectors:'):new_start]==old[old.index('    connectors:'):old_start]
        edited=dict(bp,source=new); inp=tmp/'edited.isotopo.json';inp.write_text(json.dumps(edited))
        after,ap=design(inp,'after')
        check_approach(after)
        assert ap['source']==new
        for key,value in bp['layout_state']['positions'].items():
            assert ap['layout_state']['positions'][key]==value, f'Existing position changed: {key}'
        for name,folder,project in [('before',before,bp),('after',after,ap)]:
            artifact(name+'.yaml',project['source'])
            artifact(name+'.isotopo.json',(folder/'project.isotopo.json').read_bytes())
            artifact(name+'.svg',(folder/'topology.svg').read_bytes())
            replay,_=design(folder/'project.isotopo.json',name+'-reopened')
            assert (replay/'topology.svg').read_bytes()==(folder/'topology.svg').read_bytes()
        # Studio's file picker inserts a data URI into the authored source.
        # The same embedded bytes must survive a queue insertion and a reopen.
        mark = (ROOT / 'docs/assets/favicon.svg').read_bytes()
        uri = 'data:image/svg+xml;base64,' + base64.b64encode(mark).decode()
        label = '      label: API\n'
        assert old.count(label) == 1
        branded = old.replace(label, f'      icon: "{uri}"\n' + label)
        for name, source, reference in [('logo', branded, bp), ('logo-queued', revise(branded), ap)]:
            inp.write_text(json.dumps(dict(bp, source=source)))
            folder, project = design(inp, name)
            assert project['source'] == source
            assert project['layout_state']['positions'] == reference['layout_state']['positions']
            svg = (folder/'topology.svg').read_bytes()
            assert uri.encode() in svg
            replay, _ = design(folder/'project.isotopo.json', name+'-reopened')
            assert (replay/'topology.svg').read_bytes() == svg
            artifact(name+'.isotopo.json', (folder/'project.isotopo.json').read_bytes())
        artifact('logo-queued.yaml', revise(branded))
        # A later label edit must survive the same handoff, not reuse an old SVG.
        follow=dict(ap,source=ap['source'].replace('label: Worker\n','label: Jobs\n'))
        inp.write_text(json.dumps(follow)); third,tp=design(inp,'followup')
        assert tp['source']==follow['source'] and tp['layout_state']['positions']==ap['layout_state']['positions']
        assert (third/'topology.svg').read_bytes()!=(after/'topology.svg').read_bytes()
        replay,_=design(third/'project.isotopo.json','followup-reopened')
        assert (replay/'topology.svg').read_bytes()==(third/'topology.svg').read_bytes()
        report=json.loads((after/'report.json').read_text())
        # ARM64 can fuse the final multiply-add in the derived route cost.
        # Normalize that scalar only, before freezing both JSON artifacts.
        scores = report['readability']
        scores['cost'] = float(format(scores['cost'], '.15g'))
        artifact('report.json', json.dumps(report, indent=2))
        excerpts={}
        for node_id in ['api','queue','worker']:
            block=new.split('    - id: '+node_id+'\n',1)[1].split('      style:',1)[0]
            excerpts[node_id]='- id: '+node_id+'\n'+'\n'.join(line[4:] for line in block.rstrip().splitlines())
        artifact('verification.json',json.dumps({
            'existing_positions_preserved':len(bp['layout_state']['positions']),
            'reopened_svg_identical':True,
            'readability':report['readability'],
            'defects':report.get('defects',[]),
            'excerpts':excerpts,
        },indent=2)+'\n')
        artifact('change.diff',''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='before.yaml',tofile='after.yaml')))
        # Editorial frame embeds complete native SVGs at identical units-to-pixels scale.
        svgs=[(folder/'topology.svg').read_text() for folder in [before,after]]
        sizes=[list(map(float,ET.fromstring(s).get('viewBox').split()))[2:] for s in svgs]
        scale=min(950/max(w for w,h in sizes),700/max(h for w,h in sizes))
        font=base64.b64encode((ROOT/'tools/gen-doc-images/editorial/mermaid-isometric/font-0.ttf').read_bytes()).decode()
        s=f'<svg xmlns="http://www.w3.org/2000/svg" width="2200" height="1100" viewBox="0 0 2200 1100"><style>@font-face{{font-family:Source Sans Pro;src:url(data:font/ttf;base64,{font})}}text{{font-family:Source Sans Pro;fill:#DCEBF2}}</style><rect width="2200" height="1100" fill="#0B1422"/><text x="64" y="74" font-size="24" fill="#7DD6CE">ISOTOPOLOGY / THE SECOND EDIT</text><text x="64" y="152" font-size="58">Add a queue. Keep the rest of the drawing.</text><text x="64" y="208" font-size="27">Same positions, colors and camera. One new component. One connection replaced by two.</text>'
        for x,title,svg,(w,h) in zip([64,1150],['BEFORE / API calls Worker','AFTER / API → Queue → Worker'],svgs,sizes):
            root=ET.fromstring(svg); vx,vy,_,_=map(float,root.get('viewBox').split())
            ix=x+480-(float(root.get('data-scene-tx'))-vx)*scale
            iy=600-(float(root.get('data-scene-ty'))-vy)*scale
            s+=f'<text x="{x}" y="283" font-size="29">{title}</text><image x="{ix}" y="{iy}" width="{w*scale}" height="{h*scale}" href="data:image/svg+xml;base64,{base64.b64encode(svg.encode()).decode()}"/>'
        s+='<text x="64" y="1050" font-size="26">Real renderer output · Source diff + editable projects included · Space reserved in the starting layout</text></svg>'
        artifact('comparison.svg',s)
        plate=tmp/'comparison.svg';plate.write_text(s)
        png=tmp/'comparison.png'
        subprocess.run(['resvg','--skip-system-fonts','--use-font-file',str(ROOT/'tools/gen-doc-images/editorial/mermaid-isometric/font-0.ttf'),str(plate),str(png)],check=True)
        artifact('comparison.png',png.read_bytes())
        # Mintlify serves JS/media but not arbitrary YAML/JSON/VTT assets.
        # Bundle exact downloadable bytes so the homepage works without a second host.
        files={name:(OUT/name).read_text() for name in ['before.yaml','after.yaml','before.isotopo.json','after.isotopo.json','change.diff','report.json','verification.json']}
        studio=ROOT/'docs/assets/home-workflow'
        files['studio-project.isotopo.json']=(studio/'studio-project.isotopo.json').read_text()
        payload={'checks':json.loads(files['verification.json']), 'files':files,
                 'captions':{lang:(studio/f'studio-{lang}.vtt').read_text() for lang in ['en','zh']}}
        script='// Generated by tools/queue-edit/build.py; do not edit.\nwindow.isoWorkflowEvidence = '+json.dumps(payload,ensure_ascii=False)+';\nwindow.dispatchEvent(new Event("iso-workflow-evidence-ready"));\n'
        target=ROOT/'docs/home-workflow-data.js'
        if args.write: target.write_text(script)
        assert target.read_text()==script, 'Regenerate home-workflow-data.js'
        print('PASS: additive edit, existing positions, both reopen cycles and follow-up label edit.')
if __name__=='__main__': main()
