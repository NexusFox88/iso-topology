#!/usr/bin/env python3
"""Export a small, provenance-tracked Skill repository from the product source."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

ROOT = Path(__file__).resolve().parents[1]

def export(output, revision):
    source = ROOT / 'skills/draw-iso-diagram'
    target = output / 'skills/draw-iso-diagram'
    if target.exists():
        shutil.rmtree(target)
    shutil.copytree(source, target)
    shutil.copyfile(ROOT / 'LICENSE', output / 'LICENSE')
    files = {str(p.relative_to(output)): hashlib.sha256(p.read_bytes()).hexdigest()
             for p in sorted(target.rglob('*')) if p.is_file()}
    manifest = {'source_repository': 'https://github.com/NexusFox88/iso-topology',
                'source_commit': revision, 'files_sha256': files}
    (output / 'provenance.json').write_text(json.dumps(manifest, indent=2) + '\n')
    shutil.copyfile(ROOT / 'tools/skill-distribution/README.md', output / 'README.md')
    distribution = ROOT / 'tools/skill-distribution'
    plugin = output / '.claude-plugin'
    plugin.mkdir(exist_ok=True)
    for name in ['plugin.json', 'marketplace.json']:
        shutil.copyfile(distribution / name, plugin / name)
    shutil.copyfile(distribution / '.mcp.json', output / '.mcp.json')
    workflow = output / '.github/workflows/sync.yml'
    workflow.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(ROOT / 'tools/skill-distribution/sync.yml', workflow)
    print(f'Exported {len(files)} Skill files from {revision}')

if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--revision', default=None)
    args = parser.parse_args()
    revision = args.revision or subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, text=True).strip()
    if not revision or len(revision) != 40 or any(c not in '0123456789abcdef' for c in revision):
        parser.error('revision must be a full source commit SHA')
    args.output.mkdir(parents=True, exist_ok=True)
    export(args.output, revision)
