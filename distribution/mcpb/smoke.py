#!/usr/bin/env python3
"""Exercise an unpacked MCPB via its manifest command, without model/API calls."""
import argparse
import json
from pathlib import Path
import select
import subprocess
import tempfile

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('bundle', type=Path)
args = parser.parse_args()
bundle = args.bundle.resolve()
manifest = json.loads((bundle / 'manifest.json').read_text())
config = manifest['server']['mcp_config']
command = [config['command'], *[a.replace('${__dirname}', str(bundle)) for a in config['args']]]
dsl = '''nodes:
  scene:
    shape: composite
    layout: {mode: auto, gap: 2.5}
    parts:
      - {id: user, shape: rectangle, label: User, geom: {w: 120, d: 90, h: 28}}
      - {id: api, shape: rectangle, label: API, geom: {w: 120, d: 90, h: 28}}
      - {id: db, shape: cylinder, label: Database, geom: {w: 90, d: 90, h: 50}}
    connectors:
      - {from: user, to: api, label: HTTPS, routing: orthogonal, arrow: triangle}
      - {from: api, to: db, label: query, routing: orthogonal, arrow: triangle}
'''
with tempfile.TemporaryDirectory(prefix='isotopo-bundle-smoke-') as output:
    process = subprocess.Popen(command, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                               stderr=subprocess.PIPE, text=True)
    def rpc(request_id, method, params):
        process.stdin.write(json.dumps({'jsonrpc': '2.0', 'id': request_id,
                                        'method': method, 'params': params}) + '\n')
        process.stdin.flush()
        if not select.select([process.stdout], [], [], 20)[0]:
            raise RuntimeError('MCP response timed out')
        response = json.loads(process.stdout.readline())
        assert response.get('id') == request_id and 'error' not in response, response
        assert not response['result'].get('isError'), response
        return response['result']
    try:
        rpc(1, 'initialize', {'protocolVersion': '2024-11-05', 'capabilities': {},
                              'clientInfo': {'name': 'bundle-smoke', 'version': '1.0'}})
        process.stdin.write(json.dumps({'jsonrpc': '2.0', 'method': 'notifications/initialized'}) + '\n')
        process.stdin.flush()
        tools = rpc(2, 'tools/list', {})['tools']
        assert {'iso_validate', 'iso_render'} <= {tool['name'] for tool in tools}
        rpc(3, 'tools/call', {'name': 'iso_validate', 'arguments': {'dsl': dsl}})
        rpc(4, 'tools/call', {'name': 'iso_render', 'arguments': {'dsl': dsl, 'output_dir': output}})
        svg = (Path(output) / 'topology.svg').read_text()
        assert all(label in svg for label in ['User', 'API', 'Database', 'HTTPS', 'query'])
        if tuple(map(int, manifest['version'].split('.'))) >= (0, 18, 0):
            assert 'iso_design' in {tool['name'] for tool in tools}
            assert 'Luke Deasy' in (bundle / 'LICENSES/open-diagram.txt').read_text()
            result = rpc(5, 'tools/call', {'name': 'iso_design', 'arguments': {'dsl': dsl, 'output_dir': output}})
            design = json.loads(result['content'][0]['text'])
            assert design['layout_state']['version'] == 1
            project = json.loads((Path(output) / 'project.isotopo.json').read_text())
            assert project['source'] == dsl and project['layout_state'] == design['layout_state']
            before = (Path(output) / 'topology.svg').read_text()
            replay = rpc(6, 'tools/call', {'name': 'iso_design', 'arguments': {'dsl': dsl, 'output_dir': output, 'previous': design['layout_state']}})
            assert json.loads(replay['content'][0]['text'])['movement'] == 0
            assert (Path(output) / 'topology.svg').read_text() == before
        if tuple(map(int, manifest['version'].split('.'))) >= (0, 19, 0):
            content = """nodes:
  scene:
    shape: composite
    parts:
      - id: orders
        shape: rectangle
        content:
          header: Order service
          rows: [Accepts orders, Publishes events]
"""
            result = rpc(7, 'tools/call', {'name': 'iso_design', 'arguments': {'dsl': content, 'purpose': 'explanation', 'output_dir': output}})
            design = json.loads(result['content'][0]['text'])
            assert design['layout_state']['purpose'] == 'explanation'
            assert design['layout_state']['display_width'] == 1280
            assert design['content_fits'][0]['composition']['layout'] == 'panel'
            before = (Path(output) / 'topology.svg').read_text()
            assert all(text in before for text in ['Order service', 'Accepts orders', 'Publishes events'])
            rpc(8, 'tools/call', {'name': 'iso_design', 'arguments': {'dsl': content, 'previous': design['layout_state'], 'output_dir': output}})
            assert (Path(output) / 'topology.svg').read_text() == before
        process.stdin.close()
        process.wait(timeout=10)
        assert process.returncode == 0, process.stderr.read()
        assert not process.stdout.read().strip(), 'Unexpected non-protocol stdout'
        print(f'Manifest launch, initialization, {len(tools)} tools, validation, SVG render, version-appropriate project replay and clean EOF passed.')
    finally:
        if process.poll() is None:
            process.terminate()
            process.wait(timeout=10)
