"""Exercise a local server via the Python MCP SDK and its stdio transport."""
import argparse
import asyncio
from importlib.metadata import version
import json
from pathlib import Path
import subprocess
from zipfile import ZipFile

from mcp import ClientSession, StdioServerParameters
from mcp.client.stdio import stdio_client

from pack import DEST


def inputs(name):
    with ZipFile(DEST / (name + '.zip')) as z:
        return dict(project=json.loads(z.read('project.isotopo.json')),
                    score=z.read('story.motion.yaml').decode())


def cancel(server):
    # Keep the pipe open through a following ping. The pending request ID
    # must never surface as an ordinary completed render after cancellation.
    rows = [
        dict(method='initialize', id=1, params=dict(protocolVersion='2025-06-18')),
        dict(method='notifications/initialized'),
        dict(method='tools/call', id='lift', params=dict(
            name='iso_motion', arguments=dict(action='validate', **inputs('layers')))),
        dict(method='notifications/cancelled', params=dict(requestId='lift')),
        dict(method='ping', id=3),
    ]
    data = ''.join(json.dumps(dict(jsonrpc='2.0', **r)) + '\n' for r in rows)
    result = subprocess.check_output([server], input=data, text=True, timeout=60)
    assert [json.loads(s)['id'] for s in result.splitlines()] == [1, 3]
    print('PASS cancelled render and following ping')


def hashes(report):
    return {k: report[k] for k in ('project_sha256', 'motion_sha256')}


async def run(server):
    print('MCP SDK', version('mcp'))
    params = StdioServerParameters(command=str(server.resolve()))
    args = inputs('sql')
    for first in (True, False):
        async with stdio_client(params) as streams, ClientSession(*streams) as client:
            hello = await client.initialize()
            print(hello.serverInfo.name, hello.protocolVersion)
            tools = await client.list_tools()
            assert {'iso_motion', 'iso_review'} <= {t.name for t in tools.tools}
            caps = await client.call_tool('iso_capabilities', dict(section='motion'))
            assert 'trace' in json.loads(caps.content[0].text)['effects']

            async def call(**kwargs):
                result = await client.call_tool('iso_motion', dict(**args, **kwargs))
                assert not result.isError, result.content[0].text[:256]
                return json.loads(result.content[0].text)

            report = (await call(action='validate'))['report']
            if first:
                reply = await call(action='edit', change=dict(track='query-path', step=3,
                                                               hold_ms=1500), **hashes(report))
                args['score'] = reply['score']
                assert '# Let the reviewer read the SQL.' in args['score']
                stale = await client.call_tool('iso_motion', dict(action='export', **args,
                                                                  **hashes(report)))
                assert stale.isError and 'stale' in stale.content[0].text
                print('PASS edit and stale revision rejection')
            else:
                assert report['timeline']['events'][4]['start_ms'] == 5350
                still = await call(action='preview', at_ms=5150)
                assert '<svg' in still['svg'] and '<animate' not in still['svg']
                export = await call(action='export', **hashes(report))
                assert '<animate' in export['artifact']['data']
                print('PASS reconnect, preview and export')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('server', type=Path)
    opts = parser.parse_args()
    cancel(opts.server)
    asyncio.run(run(opts.server))
