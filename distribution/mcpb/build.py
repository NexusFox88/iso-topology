#!/usr/bin/env python3
"""Build a local MCPB staging directory from an exact, clean release checkout.

Does not publish anything. Run the official MCPB CLI validate/pack afterwards.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--source', type=Path, required=True)
parser.add_argument('--tag', required=True)
parser.add_argument('--output', type=Path, required=True)
args = parser.parse_args()
source = args.source.resolve()
output = args.output.resolve()
if not re.fullmatch(r'v\d+\.\d+\.\d+', args.tag):
    parser.error('--tag must be an existing stable vMAJOR.MINOR.PATCH tag')
env = os.environ.copy()
env.pop('GIT_CONFIG_COUNT', None)
def git(*argv):
    return subprocess.check_output(['git', '-C', str(source), *argv], env=env, text=True).strip()
commit = git('rev-parse', 'HEAD')
if commit != git('rev-parse', args.tag + '^{commit}'):
    parser.error('source HEAD must match the requested existing release tag')
if git('status', '--porcelain', '--untracked-files=normal'):
    parser.error('source checkout must be clean')
if output.exists():
    parser.error('output must not exist; use a fresh staging directory')
if source == output or source in output.parents:
    parser.error('output must be outside the source checkout')
version = args.tag[1:]
license_text = (source / 'LICENSE').read_text()
if 'Apache License' not in license_text or 'Version 2.0, January 2004' not in license_text:
    parser.error('review the source license before assigning bundle license metadata')
output.mkdir(parents=True)
shutil.copyfile(Path(__file__).with_name('launcher.cjs'), output / 'launcher.cjs')
shutil.copyfile(source / 'LICENSE', output / 'LICENSE')
if (source / 'LICENSES').is_dir():
    shutil.copytree(source / 'LICENSES', output / 'LICENSES')
manifest = {
    'manifest_version': '0.3', 'name': 'iso-topology',
    'display_name': 'iso-topology', 'version': version,
    'description': 'Local architecture diagrams from editable source via a native stdio MCP server.',
    'author': {'name': 'iso-topology contributors', 'url': 'https://github.com/NexusFox88/iso-topology'},
    'repository': {'type': 'git', 'url': 'https://github.com/NexusFox88/iso-topology'},
    'homepage': 'https://iso-topology.mintlify.site/agent/MCP',
    'license': 'Apache-2.0',
    'server': {'type': 'node', 'entry_point': 'launcher.cjs', 'mcp_config': {
        'command': 'node', 'args': ['${__dirname}/launcher.cjs']}},
    'compatibility': {'platforms': ['darwin', 'linux', 'win32'], 'runtimes': {'node': '>=18'}},
    'keywords': ['architecture', 'diagrams', 'isometric', 'svg', 'local'],
}
(output / 'manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')
provenance = {'tag': args.tag, 'commit': commit,
              'go': subprocess.check_output(['go', 'version'], text=True).strip(), 'binaries': {}}
for system in ['darwin', 'linux', 'windows']:
    for arch in ['amd64', 'arm64']:
        binary = output / 'bin' / f'{system}-{arch}' / ('isotopo-mcp.exe' if system == 'windows' else 'isotopo-mcp')
        binary.parent.mkdir(parents=True)
        build_env = dict(env, CGO_ENABLED='0', GOOS=system, GOARCH=arch)
        subprocess.run(['go', 'build', '-trimpath', '-ldflags=-s -w', '-o', str(binary), './cmd/isotopo-mcp'],
                       cwd=source, env=build_env, check=True)
        binary.chmod(0o755)
        provenance['binaries'][str(binary.relative_to(output))] = hashlib.sha256(binary.read_bytes()).hexdigest()
        print(f'Built {system}/{arch}', flush=True)
(output / 'provenance.json').write_text(json.dumps(provenance, indent=2) + '\n')
print(f'Validate and pack {output} with the official MCPB CLI. No upload performed.')
