#!/usr/bin/env python3
"""Run installed CLI, Studio and MCP without an LLM or paid API."""
import argparse,json,os,pathlib,socket,subprocess,tempfile,time,urllib.request
p=argparse.ArgumentParser();p.add_argument('--cli',nargs='+',required=True);p.add_argument('--mcp',nargs='+',required=True);p.add_argument('--version',required=True);a=p.parse_args()
with tempfile.TemporaryDirectory(prefix='isotopo-install-smoke-') as wd:
 root=pathlib.Path(wd)
 def cli(*args):return subprocess.check_output([*a.cli,*args],cwd=wd,text=True,timeout=40)
 assert a.version in cli('version')
 assert 'MCP handshake' in cli('doctor')
 with socket.socket() as sock:sock.bind(('127.0.0.1',0));port=sock.getsockname()[1]
 log=open(root/'server.log','w+')
 proc=subprocess.Popen([*a.cli,'studio'],cwd=wd,env={**os.environ,'ISOTOPO_PORT':str(port)},stdout=log,stderr=log)
 try:
  for _ in range(100):
   try:
    with urllib.request.urlopen(f'http://localhost:{port}',timeout=1) as r:html=r.read().decode()
    assert 'viewtoggle' in html and 'view-top' in html;break
   except OSError:
    if proc.poll() is not None:log.seek(0);raise RuntimeError(log.read())
    time.sleep(.1)
  else:raise RuntimeError('Studio did not start')
  source=(root/'architecture.yaml').read_text(encoding='utf-8')
 finally:proc.terminate();proc.wait(timeout=15);log.close()
 cli('render','architecture.yaml','out')
 assert 'Database' in (root/'out/topology.svg').read_text(encoding='utf-8')
 requests=[{'jsonrpc':'2.0','id':1,'method':'initialize','params':{'protocolVersion':'2024-11-05','capabilities':{},'clientInfo':{'name':'distribution-smoke','version':'1'}}},
 {'jsonrpc':'2.0','method':'notifications/initialized'},
 {'jsonrpc':'2.0','id':2,'method':'tools/list','params':{}},
 {'jsonrpc':'2.0','id':3,'method':'tools/call','params':{'name':'iso_render','arguments':{'dsl':source,'output_dir':str(root/'mcp-out')}}}]
 result=subprocess.run(a.mcp,input=''.join(json.dumps(x)+'\n' for x in requests),text=True,capture_output=True,timeout=40,cwd=wd)
 assert result.returncode==0,result.stderr
 responses=[json.loads(line) for line in result.stdout.splitlines()]
 assert [x['id'] for x in responses]==[1,2,3],responses
 assert all('error' not in x and not x['result'].get('isError') for x in responses),responses
 assert {'iso_design','iso_render','iso_validate'}<={x['name'] for x in responses[1]['result']['tools']}
 assert 'Database' in (root/'mcp-out/topology.svg').read_text(encoding='utf-8')
 assert (root/'architecture.yaml').read_text(encoding='utf-8')==source
 print('PASS: version, doctor, fresh Studio starter/HTTP, CLI SVG, MCP initialize/tools/render, protocol-only stdout, source preserved')
