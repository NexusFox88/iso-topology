"""Reopen the public ZIP in MCP and Studio, then regenerate it with the native CLI."""
import argparse
from contextlib import contextmanager
import json
import os
from pathlib import Path
import socket
import subprocess
import time
from urllib.request import urlopen
from zipfile import ZipFile

from playwright.sync_api import expect, sync_playwright
from pack import DEST


@contextmanager
def serve(cli, src):
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        port = s.getsockname()[1]
    server = subprocess.Popen([cli, 'serve', src], env=dict(os.environ, ISOTOPO_PORT=str(port)),
                              stdout=subprocess.DEVNULL)
    try:
        url = f'http://localhost:{port}'
        for _ in range(120):
            try:
                with urlopen(url+'/api/ping', timeout=1):
                    break
            except OSError:
                time.sleep(.1)
        yield url
    finally:
        server.terminate()
        server.wait(timeout=10)


def rpc(mcp, method, **args):
    data = dict(jsonrpc='2.0',method="tools/call",id=1,params=dict(name=method,arguments=args))
    res = json.loads(subprocess.check_output([mcp], input=json.dumps(data)+'\n',
                                            text=True, timeout=90))["result"]
    assert not res["isError"], res["content"][0]["text"][:256]
    return json.loads(res["content"][0]["text"])


def replay(opts, browser, name, track, index, hold, ms):
    folder = opts.output / name
    folder.mkdir(parents=True)
    with ZipFile(DEST / (name+'.zip')) as z:
        z.extractall(folder)
    original = folder / 'project.isotopo.json'
    old_bytes = original.read_bytes()
    original_score = (folder / 'story.motion.yaml').read_text()
    inputs = dict(project=json.loads(old_bytes), score=original_score)
    snap = rpc(opts.mcp, 'iso_motion', action='validate', **inputs)['report']
    assert snap['timeline'] == json.loads((folder/'manifest.json').read_bytes())['timeline']
    hashes = {k:snap[k] for k in ['project_sha256','motion_sha256']}
    update = rpc(opts.mcp, 'iso_motion', action='edit', change=dict(track=track,step=index,hold_ms=hold),
                 **inputs, **hashes)
    assert update['patch']['after_ms'] == hold
    proposal = folder / 'edited.motion.yaml'
    proposal.write_text(update['score'])
    with serve(opts.cli,original) as url:
        page = browser.new_page(viewport=dict(width=1360,height=850),record_video_dir=folder,
                                record_video_size=dict(width=1360,height=850),
                                color_scheme='dark' if name=='aws' else 'light')
        errors=[]
        page.on('pageerror',lambda e:errors.append(str(e)))
        page.on('request',lambda r:errors.append(r.url) if '/api/save' in r.url or
                not r.url.startswith((url,'blob:','data:')) else None)
        page.goto(url)
        page.wait_for_function('serverOK && designIsCurrent()')
        page.locator('#export-menu summary').click()
        page.locator('#motion-open').click()
        d=page.locator('#motion-editor')
        d.locator('input[type=file]').set_input_files(proposal)
        download=d.locator('.motion-primary')
        expect(download).to_be_enabled(timeout=15000)
        if name == 'aws':
            rows = d.locator('.motion-row button')
            expect(rows).to_have_count(8)
            segments = [text.split('\n')[0] for text in rows.all_inner_texts()]
            assert len(set(segments[:4])) == len(set(segments[4:])) == 4, segments
            assert 'Proxy B' in segments[-1] and 'Internal ELB' in segments[-1], segments
        d.locator('input[type=range]').evaluate(" (e,t)=>{e.value=t;e.dispatchEvent(new Event('input'))}",ms)
        page.wait_for_timeout(650)
        page.screenshot(path=folder/'preview.png')
        if name == 'aws':
            rows = d.locator('.motion-row button')
            expect(rows).to_have_count(8)
            segments = [text.split('\n')[0] for text in rows.all_inner_texts()]
            assert len(set(segments[:4])) == len(set(segments[4:])) == 4, segments
            assert 'Proxy B' in segments[-1] and 'Internal ELB' in segments[-1], segments
        d.locator('input[type=range]').evaluate("e=>{e.value=0;e.dispatchEvent(new Event('input'))}")
        d.locator('.motion-transport button').first.click()
        page.wait_for_timeout(snap['timeline']['duration_ms']+350)
        with page.expect_download() as done:
            download.click()
        done.value.save_as(folder/'studio.zip')
        recording=page.video
        page.close()
        recording.save_as(folder/'reopen.webm')
        recording.delete()
        assert not errors,errors
    assert old_bytes == original.read_bytes()
    with ZipFile(folder/'studio.zip') as z:
        z.extractall(folder/'studio')
    project=folder/'studio/project.isotopo.json'
    score=folder/'studio/story.motion.yaml'
    assert score.read_bytes()==proposal.read_bytes()
    assert project.read_bytes() == old_bytes, 'a score edit must not reserialize the project'
    original_hash = json.loads((folder / 'manifest.json').read_bytes())['project_sha256']
    assert json.loads((folder / 'studio/manifest.json').read_bytes())['project_sha256'] == original_hash
    rendered=folder/'cli'
    out = json.loads(subprocess.check_output([opts.cli,'motion','export',project,score,rendered,'--json']))
    assert out['timeline']==update['report']['timeline']
    assert (rendered/'diagram.motion.svg').read_bytes()==(folder/'studio/diagram.motion.svg').read_bytes()
    report=json.loads(subprocess.check_output([opts.cli,'review',original,project,'--json']))
    assert not report['nodes'] and not report['connections'].get('added') and not report['connections'].get('removed')
    assert not report['routes'].get('changed') and not report.get('project_fields'),report
    assert report==rpc(opts.mcp,'iso_review',before=json.loads(old_bytes),after=json.loads(project.read_bytes()))
    (folder/'review.json').write_text(json.dumps(report,indent=2))
    print('PASS',name,'MCP → Studio → CLI → MCP',flush=True)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    for arg in ['cli','mcp','output']:
        p.add_argument(arg,type=Path)
    opts = p.parse_args()
    assert 'build' in rpc(opts.mcp,'iso_capabilities',section='motion')['effects']
    with sync_playwright() as pw:
        browser = pw.chromium.launch()
        for case in [('sql','query-path',3,1500,4400),('aws','b-0',0,150,5300),('gcp','archive',0,850,4350)]:
            replay(opts,browser,*case)
        browser.close()


if __name__=='__main__':
    main()
