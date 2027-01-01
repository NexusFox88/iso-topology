#!/usr/bin/env python3
"""Check the distributable skill's links and full-folder copy installation."""
from pathlib import Path
import re
import subprocess
import tempfile
import hashlib
import json
import sys

ROOT = Path(__file__).resolve().parents[1]
SOURCE = ROOT / 'skills' / 'draw-iso-diagram'


def inventory(root):
    return {p.relative_to(root).as_posix(): p.read_bytes()
            for p in root.rglob('*') if p.is_file()}


def main():
    content = (SOURCE / 'SKILL.md').read_text()
    assert content.startswith('---\n'), 'missing frontmatter'
    # Keep the whole entry readable in small skill previews. References ship
    # separately, so both the CLI workflow and the permission boundary belong here.
    assert len(content) <= 3500, 'move long examples into references/'
    for required in ('--seal-requirements', '--repair-missing', '--state', 'iso_design',
                     'without permission', 'checked requirements-to-source-to-scene'):
        assert required in content, f'missing entry instruction: {required}'
    frontmatter = content.split('---', 2)[1]
    assert re.search(r'^name: draw-iso-diagram$', frontmatter, re.M)
    assert re.search(r'^description: .+', frontmatter, re.M)
    for page in SOURCE.rglob('*.md'):
        for target in re.findall(r'\]\(([^\s)]+)\)', page.read_text()):
            if '://' in target or target.startswith('#'):
                continue
            dest = (page.parent / target.split('#')[0]).resolve()
            assert SOURCE.resolve() in dest.parents, f'non-portable reference: {page}: {target}'
            assert dest.is_file(), f'missing reference: {page}: {target}'
    with tempfile.TemporaryDirectory(prefix='isotopo-skill-') as scratch:
        subprocess.run(['bash', str(ROOT / 'scripts/install-skill.sh'), '--dest', scratch],
                       cwd=ROOT, check=True, capture_output=True)
        installed = Path(scratch) / SOURCE.name
        assert inventory(installed) == inventory(SOURCE), 'copy installation lost or changed files'
    with tempfile.TemporaryDirectory(prefix='isotopo-skill-export-') as scratch:
        subprocess.run([sys.executable, str(ROOT / 'tools/export_skill_repo.py'),
                        '--output', scratch], cwd=ROOT, check=True)
        exported = Path(scratch)
        assert inventory(exported / 'skills/draw-iso-diagram') == inventory(SOURCE)
        manifest = json.loads((exported / 'provenance.json').read_text())
        for relative, digest in manifest['files_sha256'].items():
            assert hashlib.sha256((exported / relative).read_bytes()).hexdigest() == digest
        market = json.loads((exported / '.claude-plugin/marketplace.json').read_text())
        plugin = json.loads((exported / '.claude-plugin/plugin.json').read_text())
        assert market['plugins'][0]['source'] == './'
        assert market['name'] == market['plugins'][0]['name'] == plugin['name'] == 'iso-topology'
        server = json.loads((exported / '.mcp.json').read_text())['isotopo']
        assert server['command'] == 'npx' and server['args'][-1] == 'isotopo-mcp'
        assert any(a.startswith('--package=@nexusfox88/iso-topology@') and a[-1].isdigit() for a in server['args'])
        assert len(manifest['files_sha256']) == len(inventory(SOURCE))
    print('Skill links, copy installation and lightweight export match the canonical source.')


if __name__ == '__main__':
    main()
